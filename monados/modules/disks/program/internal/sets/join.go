// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	arrays   = "sys/block"
	btrfs    = "btrfs"
	mapped   = "/dev/mapper/"
	mdadm    = "mdadm"
	mebibyte = 1 << 20
	patience = 30 * time.Second
	pause    = 100 * time.Millisecond
	sector   = 512
	sgdisk   = "sgdisk"
)

var (
	errNoPlace = errors.New("the new disk is still a spare")
	errStopped = errors.New("the balance was stopped before its end: run the join again")
)

// Asker runs a command that asks the person, and returns what the person types.
type Asker func(ctx context.Context, command ...string) (string, error)

// Runner gives an input to a command, and returns what the command prints.
type Runner func(ctx context.Context, input string, command ...string) (string, error)

// Host is the server whose sets a disk joins; Claim fails on a disk in use.
type Host struct {
	Files fs.FS
	Namer Namer
	Ask   Asker
	Claim func(device string) error
	Run   Runner
}

// RefusalError says why a disk cannot join, before anything is written on it.
type RefusalError string

type part struct {
	member

	array    string
	metadata string
	mount    string
	peers    []member
	slower   bool
	spare    bool
}

// Error gives the reason.
func (reason RefusalError) Error() string {
	return string(reason)
}

// Join adds a blank disk that the layout declares to each of its sets. When one
// of them holds the disk already, it goes on with the others.
func (host *Host) Join(ctx context.Context, layout *Layout, device string) error {
	place := slices.IndexFunc(layout.Disks, func(held disk) bool { return held.Device == device })
	if place < 0 {
		return refuse("%s is not a disk of this server: declare it, and deploy", device)
	}
	held := &layout.Disks[place]
	machine, parts := look(host.Files, host.Namer), layout.parts(held)
	if _, present := machine.target(device); !present {
		return refuse("%s is missing", device)
	}
	taken, refusal := machine.admits(parts)
	if refusal != nil {
		return refusal
	}

	if !taken {
		if formatErr := host.format(ctx, machine, layout, held); formatErr != nil {
			return formatErr
		}
		machine = look(host.Files, host.Namer)
	}
	for _, each := range parts {
		if enterErr := host.enter(ctx, machine, each); enterErr != nil {
			return enterErr
		}
	}

	return host.spread(ctx, machine, parts)
}

func (host *Host) ask(ctx context.Context, layout *Layout, held *disk) (string, error) {
	if held.Recovery == "" {
		return "", nil
	}
	typed, askErr := host.Ask(ctx, "systemd-ask-password", "-n", "--timeout=0",
		"Recovery passphrase of this server:")
	if askErr != nil {
		return "", refuse("no passphrase was given: %v", askErr)
	}
	_, openErr := host.Run(ctx, typed, "cryptsetup", "open", "--test-passphrase",
		"--key-file=-", "/dev/"+layout.Sets[system].Array)
	if openErr != nil {
		return "", refuse("the passphrase does not open the system of this server: %v", openErr)
	}

	return typed, nil
}

func (host *Host) balance(ctx context.Context, held *part) error {
	for _, chunks := range []string{"-d", "-mconvert=" + held.metadata + ",soft"} {
		printed, runErr := host.Run(ctx, "", btrfs, "balance", "start", chunks, held.mount)
		if runErr != nil {
			return runErr
		}
		if !strings.HasPrefix(printed, "Done") {
			return fmt.Errorf("%s: %w", held.mount, errStopped)
		}
	}

	return nil
}

func (host *Host) blank(ctx context.Context, machine *server, stick, device string) error {
	name, _ := machine.target(device)
	key, plugged := machine.target("/dev/disk/by-partuuid/" + stick)
	if plugged && machine.exists(path.Join(blocks, name, key)) {
		return refuse("%s is the stick that unlocks this server", device)
	}
	if claimErr := host.Claim(device); claimErr != nil {
		return refuse("%s is in use, see lsblk, or cannot be read: %v", device, claimErr)
	}
	found, readErr := host.Run(ctx, "", "wipefs", "--noheadings", "--output", "TYPE", device)
	if readErr != nil {
		return refuse("%s cannot be read: %v", device, readErr)
	}
	if found == "" {
		return nil
	}
	wipe := []string{"wipefs --all"}
	for _, child := range machine.children(path.Join(blocks, name)) {
		if strings.HasPrefix(child.Name(), name) {
			number := machine.value(path.Join(blocks, name, child.Name()), "partition")
			wipe = append(wipe, device+"-part"+number)
		}
	}

	return refuse("%s is not blank, it holds %s: if nothing on it counts, run %s %s, then join it",
		device, strings.Join(slices.Compact(strings.Fields(found)), ", "),
		strings.Join(wipe, " "), device)
}

func (host *Host) check(ctx context.Context, machine *server, layout *Layout, held *disk) error {
	parts := layout.parts(held)
	if freeErr := host.free(ctx, machine, parts); freeErr != nil {
		return freeErr
	}
	if blankErr := host.blank(ctx, machine, layout.Stick, held.Device); blankErr != nil {
		return blankErr
	}
	for _, each := range parts {
		if roomErr := host.room(ctx, machine, held, each); roomErr != nil {
			return roomErr
		}
	}

	return machine.failure
}

func (host *Host) enter(ctx context.Context, machine *server, held *part) error {
	if held.array == "" {
		return host.extend(ctx, machine, held)
	}
	entry := machine.entry(held.array, held.Name)
	steps := []string{"--remove", "--add-spare"}
	if !machine.exists(entry) {
		steps = steps[1:]
	} else if held.spare || machine.placed(entry) {
		steps = nil
	}
	for _, step := range steps {
		_, stepErr := host.Run(ctx, "", mdadm, "/dev/"+held.array, step, mapped+held.Name)
		if stepErr != nil {
			return stepErr
		}
	}
	if markErr := host.mark(ctx, machine, held, entry); markErr != nil {
		return markErr
	}

	return host.grow(ctx, machine, held)
}

func (host *Host) extend(ctx context.Context, machine *server, held *part) error {
	if machine.holds(held) {
		return nil
	}
	_, addErr := host.Run(ctx, "", btrfs, "device", "add", mapped+held.Name, held.mount)

	return addErr
}

func (host *Host) format(ctx context.Context, machine *server, layout *Layout, held *disk) error {
	if checkErr := host.check(ctx, machine, layout, held); checkErr != nil {
		return checkErr
	}
	typed, askErr := host.ask(ctx, layout, held)
	if askErr != nil {
		return askErr
	}
	table := sgdisk + " " + held.Table + " " + held.Device
	for _, command := range slices.Concat([]string{table}, held.Format) {
		if _, formatErr := host.Run(ctx, "", strings.Fields(command)...); formatErr != nil {
			return formatErr
		}
	}
	if held.Recovery == "" {
		return nil
	}
	_, keyErr := host.Run(ctx, typed, strings.Fields(held.Recovery)...)

	return keyErr
}

func (host *Host) free(ctx context.Context, machine *server, parts []*part) error {
	for _, name := range slices.Sorted(maps.Keys(machine.opened)) {
		ours := func(held *part) bool {
			return (name == held.Name || strings.HasPrefix(name, "temporary-cryptsetup-")) &&
				machine.rests(machine.opened[name], held.Partition)
		}
		if !slices.ContainsFunc(parts, ours) {
			continue
		}
		if _, freeErr := host.Run(ctx, "", "dmsetup", "remove", "--retry", name); freeErr != nil {
			return freeErr
		}
	}

	return nil
}

func (host *Host) grow(ctx context.Context, machine *server, held *part) error {
	array, entry := "/dev/"+held.array, machine.entry(held.array, held.Name)
	if held.spare || machine.placed(entry) {
		return nil
	}
	active := machine.count(machine.value(path.Dir(entry), raidDisks))
	if machine.failure != nil {
		return machine.failure
	}
	devices := fmt.Sprintf("--raid-devices=%d", active+1)
	if _, growErr := host.Run(ctx, "", mdadm, "--grow", array, devices); growErr != nil {
		return growErr
	}
	for range patience / pause {
		if machine.placed(entry) {
			return nil
		}
		time.Sleep(pause)
	}

	return fmt.Errorf("%w: %s", errNoPlace, array)
}

func (host *Host) mark(ctx context.Context, machine *server, held *part, entry string) error {
	if !held.slower || strings.Contains(machine.value(entry, role), "write_mostly") {
		return nil
	}
	_, markErr := host.Run(ctx, "writemostly", "tee", "/"+path.Join(entry, role))

	return markErr
}

func (host *Host) room(ctx context.Context, machine *server, held *disk, each *part) error {
	if each.array == "" {
		return nil
	}
	number := strings.TrimPrefix(each.Partition, held.Device+"-part")
	printed, tableErr := host.Run(ctx, "", slices.Concat([]string{sgdisk, "--pretend"},
		strings.Fields(held.Table), []string{"--info=" + number, held.Device})...)
	if tableErr != nil {
		return refuse("%s has no room for its partitions: %v", held.Device, tableErr)
	}
	name, _ := machine.target(held.Device)
	block := machine.count(machine.value(path.Join(blocks, name), "queue/logical_block_size"))
	own, least := block*machine.count(sectors(printed)), machine.least(each)
	if machine.failure == nil && own < least {
		return refuse("%s is too small: %s would hold %d MiB, and the smallest of %s holds %d MiB",
			held.Device, each.Partition, own/mebibyte, each.array, least/mebibyte)
	}

	return nil
}

func (host *Host) spread(ctx context.Context, machine *server, parts []*part) error {
	for _, held := range parts {
		if held.array == "" {
			if balanceErr := host.balance(ctx, held); balanceErr != nil {
				return balanceErr
			}
		}
	}

	return machine.failure
}

func (layout *Layout) parts(owner *disk) []*part {
	var parts []*part
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set := layout.Sets[name]
		for place, held := range slices.Concat(set.Members, set.Spares) {
			if held.Disk == owner.Device {
				parts = append(parts, &part{
					member: held, array: set.Array, metadata: set.Metadata,
					mount: layout.Mounts[name], peers: set.Members,
					slower: owner.WriteMostly, spare: place >= len(set.Members),
				})
			}
		}
	}

	return parts
}

func (held *part) full(name string, active int) []string {
	if active < len(held.peers) {
		return nil
	}

	return []string{fmt.Sprintf("%s holds its %d disks already", name, active)}
}

func (machine *server) admits(parts []*part) (taken bool, refusal error) {
	faults := make([]string, 0, len(parts))
	for _, held := range parts {
		taken = taken || machine.holds(held)
		faults = append(faults, machine.unready(held)...)
	}
	for _, held := range parts {
		if taken && machine.opened[held.Name] == "" {
			faults = append(faults, held.Name+" is not open, and another set holds its disk")
		}
	}
	if machine.failure == nil && len(faults) > 0 {
		return taken, refuse("no disk can join now:\n  %s", strings.Join(faults, "\n  "))
	}

	return taken, machine.failure
}

func (machine *server) count(text string) int {
	number, parseErr := strconv.Atoi(text)
	machine.remember(parseErr)

	return number
}

func (machine *server) entry(array, name string) string {
	return path.Join(arrays, array, "md", "dev-"+machine.opened[name])
}

func (machine *server) holds(held *part) bool {
	if held.array != "" {
		return machine.exists(machine.entry(held.array, held.Name))
	}
	folder := machine.mountedAs(held.peers)

	return folder != "" && slices.Contains(machine.within(folder, held.peers), held.member)
}

func (machine *server) least(held *part) int {
	least := math.MaxInt
	for _, peer := range held.peers {
		if machine.exists(machine.entry(held.array, peer.Name)) {
			partition, _ := machine.target(peer.Partition)
			size := machine.value(path.Join(blocks, partition), "size")
			least = min(least, sector*machine.count(size))
		}
	}

	return least
}

func (machine *server) placed(entry string) bool {
	_, parseErr := strconv.Atoi(machine.value(entry, slot))

	return parseErr == nil
}

func (machine *server) ungrown(held *part) []string {
	folder := path.Join(arrays, held.array, "md")
	faults := machine.work(folder, held.array)
	if held.spare || len(faults) > 0 {
		return faults
	}
	if machine.value(folder, syncAction) == checking {
		faults = append(faults, held.array+" is being checked")
	}

	return append(
		faults, held.full(held.array, machine.count(machine.value(folder, raidDisks)))...,
	)
}

func (machine *server) unready(held *part) []string {
	device, entry := machine.opened[held.Name], machine.entry(held.array, held.Name)
	if device != "" && !machine.rests(device, held.Partition) {
		return []string{held.Name + " is open on another disk: a new disk is declared last, " +
			"and one put back needs a reboot"}
	}
	if held.array == "" {
		return machine.unspread(held)
	}
	if !machine.exists(entry) {
		return machine.ungrown(held)
	}
	if fault := broken(machine.value(entry, role)); fault != "" {
		return []string{held.Name + fault}
	}
	if held.spare || machine.placed(entry) {
		return nil
	}

	return machine.ungrown(held)
}

func (machine *server) unspread(held *part) []string {
	folder := machine.mountedAs(held.peers)
	if folder == "" {
		return []string{unmounted + held.mount}
	}
	faults := slices.Concat(
		machine.closed(held.mount), machine.kinds(folder),
		machine.devices(folder, held.mount, held.peers),
		machine.members(machine.within(folder, held.peers), "", nil),
	)
	if work := machine.value(folder, "exclusive_operation"); work != "none" {
		faults = append(faults, held.mount+" is at work: "+work)
	}
	others := len(machine.children(path.Join(folder, "devices")))
	if machine.holds(held) {
		others--
	}

	return append(faults, held.full(held.mount, others)...)
}

func refuse(format string, values ...any) error {
	return RefusalError(fmt.Sprintf(format, values...))
}

func sectors(printed string) string {
	words := append(strings.Fields(printed), "")

	return words[slices.Index(words, "size:")+1]
}

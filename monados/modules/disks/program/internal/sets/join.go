// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	arrays   = "sys/block"
	asker    = "systemd-ask-password"
	because  = "%s:\n  %s"
	btrfs    = "btrfs"
	checked  = " is being checked: wait, or run sudo mdadm --action=idle /dev/"
	creates  = "create"
	detach   = "--remove"
	echoes   = "--echo=yes"
	forever  = "--timeout=0"
	examines = "--examine"
	kibibyte = 1 << 10
	listed   = "\n  "
	mapped   = "/dev/mapper/"
	mapper   = "dmsetup"
	reports  = "status"
	mdadm    = "mdadm"
	mebibyte = 1 << 20
	named    = "dm/name"
	noDisk   = "%s is missing"
	numbered = "partition"
	ofDisk   = "-part"
	piped    = "--key-file=-"
	patience = 30 * time.Second
	pause    = 100 * time.Millisecond
	readable = "monad-disk-readable"
	readOnly = "--readonly"
	sector   = 512
	sgdisk   = "sgdisk"
	start    = "start"
	table    = "--table"
	tee      = "tee"

	twoMinutes = "--timeout=120"

	signature  = "\xfc\x4e\x2b\xa9"
	superblock = 4 * kibibyte
	arrayAt    = superblock + 16
	arrayEnd   = arrayAt + 16
)

var (
	errMoved = errors.New("gave its number to another device: nothing was written on that one, " +
		"run this again")
	errNoPlace = errors.New("the new disk is not a copy yet")
	errStopped = errors.New("the balance was stopped before its end: run monad-disks again")
)

// Asker runs a command that asks the person, and returns what the person types.
type Asker func(ctx context.Context, command ...string) (string, error)

// Runner gives an input to a command, and returns what the command prints.
type Runner func(ctx context.Context, input string, command ...string) (string, error)

// Hander gives the terminal of the person to a command until it ends.
type Hander func(ctx context.Context, command ...string) error

// Host is the server whose sets a disk enters; Claim fails on a disk in use, Read runs a
// command that changes nothing, Scrub reads a part of a btrfs, Hide makes a file with no name,
// Compare names what differs between two folders, Empty forgets what was typed at the terminal and
// not read, and Self gives the path of this program. Disks names the program that changes the disks
// now, and Take what keeps this one from it, or gives the turn until it is let go. Probe runs a
// command whose status is the answer, and hides what it says of a wrong key.
type Host struct {
	Files   fs.FS
	Namer   Namer
	Ask     Asker
	Claim   func(device string) error
	Compare Comparer
	Disks   func() (holder string, failure error)
	Empty   func() error
	Hand    Hander
	Hide    Hider
	Now     func() time.Time
	Probe   Runner
	Read    Runner
	Run     Runner
	Scrub   Scrubber
	Self    func() (string, error)
	Say     func(message ...any)
	Take    func() (letGo func() error, holder string, failure error)
}

// RefusalError says why a disk cannot enter, before anything is written on it.
type RefusalError string

type part struct {
	member

	apart    string
	array    string
	metadata string
	mount    string
	reached  string
	roll     string
	check    job
	read     job
	scrub    job
	peers    []member
	spares   []member
	slower   bool
	spare    bool
}

// Error gives the reason.
func (reason RefusalError) Error() string {
	return string(reason)
}

// Holds says whether a set of the layout holds the disk already.
func (host *Host) Holds(layout *Layout, device string) bool {
	machine := look(host.Files, host.Namer)
	_, parts, unfit := machine.owner(layout, device)

	return unfit == nil && slices.ContainsFunc(parts, machine.holds)
}

// Join adds a blank disk that the layout declares to each of its sets. When one
// of them holds the disk already, it goes on with the others.
// Last, it mounts the start partition of the disk.
func (host *Host) Join(ctx context.Context, layout *Layout, device string) error {
	machine := look(host.Files, host.Namer)
	held, parts, unfit := machine.owner(layout, device)
	if unfit != nil {
		return unfit
	}
	if unread := host.strays(ctx, machine, held, parts); unread != nil {
		return unread
	}
	taken, refusal := machine.admits(parts, "no disk can join now", machine.unready)
	if refusal != nil {
		return refusal
	}

	if taken {
		refusal = host.stopReading(ctx, layout, parts)
	} else {
		refusal = host.prepare(ctx, machine, layout, held, parts)
	}
	if refusal != nil {
		return refusal
	}
	machine = look(host.Files, host.Namer)
	for _, each := range parts {
		if enterErr := host.enter(ctx, machine, each); enterErr != nil {
			return enterErr
		}
	}

	if spreadErr := host.spread(ctx, machine, parts); spreadErr != nil {
		return spreadErr
	}

	return host.mount(ctx, held.Start)
}

func (host *Host) add(ctx context.Context, machine *server, held *part) error {
	entry := machine.entry(held.array, held.Name)
	steps := []string{detach, halves.Anew}
	if !machine.exists(entry) {
		steps = steps[1:]
	} else if (held.spare || machine.placed(entry)) && broken(machine.value(entry, role)) == "" {
		steps = nil
	}
	if steps != nil && !held.spare {
		if forgetErr := host.forget(ctx, machine, held.check); forgetErr != nil {
			return forgetErr
		}
	}
	if stepErr := host.move(ctx, machine, held, steps); stepErr != nil {
		return stepErr
	}
	if markErr := host.mark(ctx, machine, held, entry); markErr != nil {
		return markErr
	}

	return host.strike(ctx, held)
}

// apart says that a leg is of another array than the one that this server has, by the kernel, or,
// while that does not run, by what its other legs say. Not when none of them does.
func (host *Host) apart(
	ctx context.Context, machine *server, held *part, claimed string,
) bool {
	used := machine.value(path.Join(arrays, held.array, "md"), "uuid")
	if used != "" {
		return used != claimed
	}
	other := false
	for _, peer := range slices.Concat(held.peers, held.spares) {
		if peer.Name == held.Name {
			continue
		}
		said, unread := host.examine(ctx, machine, peer.Name, mdadm, examines)
		name := strings.ReplaceAll(said["Array UUID"], ":", "")
		if name == strings.ReplaceAll(claimed, "-", "") {
			return false
		}
		other = other || unread == nil && name != ""
	}

	return other
}

func (host *Host) ask(ctx context.Context, layout *Layout, held *disk) (string, error) {
	if held.Recovery == "" {
		return "", nil
	}

	return host.proves(ctx, layout)
}

func (host *Host) balance(ctx context.Context, mount string, chunks []string) error {
	printed, runErr := host.Run(ctx, "", slices.Concat(
		[]string{btrfs, "balance", start}, chunks, []string{mount},
	)...)
	if runErr != nil {
		return runErr
	}
	if !strings.HasPrefix(printed, "Done") {
		return fmt.Errorf("%s: %w", mount, errStopped)
	}

	return nil
}

func (host *Host) blank(ctx context.Context, machine *server, stick string, held *disk) error {
	device := held.Device
	name, _ := machine.target(device)
	key, plugged := machine.target(partuuid + stick)
	if plugged && machine.exists(path.Join(blocks, name, key)) {
		return refuse("%s is the stick that unlocks this server", device)
	}
	if unread := host.reads(ctx, device); unread != nil {
		return unread
	}
	if machine.startsFrom(held) {
		return refuse("%s is not blank, %s is mounted from it: if nothing on it counts, run "+
			"sudo umount %s && %s, then try again", device, held.Start, held.Start,
			machine.wipe(device))
	}
	if claimErr := host.claims(device); claimErr != nil {
		return claimErr
	}
	found, searchErr := host.signed(ctx, machine, held)
	if searchErr != nil {
		return refuse("%s cannot be searched: %v", device, searchErr)
	}
	if len(found) == 0 {
		return nil
	}

	return refuse("%s is not blank, it holds %s: if nothing on it counts, run %s, then try again",
		device, strings.Join(slices.Compact(found), ", "), machine.wipe(device))
}

func (host *Host) check(ctx context.Context, machine *server, layout *Layout, held *disk) error {
	parts := layout.parts(held)
	if freeErr := host.free(ctx, machine, parts); freeErr != nil {
		return freeErr
	}
	if blankErr := host.blank(ctx, machine, layout.Stick, held); blankErr != nil {
		return blankErr
	}
	for _, each := range parts {
		if roomErr := host.room(ctx, machine, held, each); roomErr != nil {
			return roomErr
		}
	}

	return machine.failure
}

func (host *Host) claims(device string) error {
	if claimErr := host.Claim(device); claimErr != nil {
		return refuse("%s is in use, see lsblk, or cannot be read: %v", device, claimErr)
	}

	return nil
}

// divide gives the disk its partitions, and returns what the person typed for its format. The lock
// keeps udev from adding them first: sgdisk opens the disk to write and closes it before its table
// is there, udev then reads the table too, and the kernel names by its PARTUUID only a partition
// that it read itself.
func (host *Host) divide(
	ctx context.Context, machine *server, layout *Layout, held *disk, vacate func() error,
) (typed string, failure error) {
	if checkErr := host.check(ctx, machine, layout, held); checkErr != nil {
		return "", checkErr
	}
	typed, askErr := host.ask(ctx, layout, held)
	if askErr != nil {
		return "", askErr
	}
	if vacateErr := vacate(); vacateErr != nil {
		return "", vacateErr
	}
	if releaseErr := host.release(ctx, held, layout.parts(held)); releaseErr != nil {
		return "", releaseErr
	}
	named := held.divides()
	if held.drawn != "" {
		first := held.number(held.Partitions["esp"])
		named = append(named, "--partition-guid="+first+":"+held.drawn)
	}

	return typed, host.each(ctx, [][]string{
		slices.Concat(
			[]string{udev, "lock", twoMinutes, "--device=" + held.Device, sgdisk},
			named, []string{held.Device},
		),
		{udev, settles, twoMinutes},
	})
}

func (host *Host) each(ctx context.Context, commands [][]string) error {
	for _, command := range commands {
		if _, runErr := host.Run(ctx, "", command...); runErr != nil {
			return runErr
		}
	}

	return nil
}

func (host *Host) enter(ctx context.Context, machine *server, held *part) error {
	if held.array == "" {
		return host.extend(ctx, machine, held)
	}
	if addErr := host.add(ctx, machine, held); addErr != nil {
		return addErr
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

// foreign refuses a disk that ran in another array than the one in use, as that of another server:
// no restart brings it back.
func (host *Host) foreign(
	ctx context.Context, machine *server, owner *disk, parts []*part,
) error {
	array, open := host.strange(ctx, machine, parts)
	if array == "" || machine.failure != nil {
		return machine.failure
	}
	steps := []string{"sudo " + strings.Join(unmap(strings.Join(open, " ")), " ")}
	if machine.startsFrom(owner) {
		steps = append(steps, "sudo umount "+owner.Start)
	}

	return refuse("%s is not blank, it ran in another array than %s: if nothing on it counts, run "+
		"%s, then try again", owner.Device, array,
		strings.Join(append(steps, machine.wipe(owner.Device)), " && "))
}

// format formats each partition of a disk, and gives the passphrase to the one that takes it.
func (host *Host) format(ctx context.Context, held *disk, typed string) error {
	for _, command := range held.Format {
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
		if _, freeErr := host.Run(ctx, "", unmap(name)...); freeErr != nil {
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

	return machine.awaits(ctx, held.array, func() bool { return machine.placed(entry) })
}

func (host *Host) mark(ctx context.Context, machine *server, held *part, entry string) error {
	if !held.slower || strings.Contains(machine.value(entry, role), "write_mostly") {
		return nil
	}
	_, markErr := host.Run(ctx, "writemostly", tee, "/"+path.Join(entry, role))

	return markErr
}

func (host *Host) measure(
	ctx context.Context, machine *server, held *disk, each *part,
) (int, error) {
	printed, tableErr := host.Run(ctx, "", slices.Concat([]string{sgdisk, "--pretend"},
		held.divides(), []string{"--info=" + held.number(each.Partition), held.Device})...)
	if tableErr != nil {
		return 0, refuse("%s has no room for its partitions: %v", held.Device, tableErr)
	}
	name, _ := machine.target(held.Device)
	block := machine.count(machine.value(path.Join(blocks, name), "queue/logical_block_size"))

	return block * machine.count(sectors(printed)), nil
}

func (host *Host) mount(ctx context.Context, partition string) error {
	commands := [][]string{{systemctl, "daemon-reload"}, {systemctl, start, partition}}
	if mountErr := host.each(ctx, commands); mountErr != nil {
		return fmt.Errorf("%w\nthis run has ended its copies, but the start partition of the new "+
			"disk is not mounted: run sudo systemctl daemon-reload && sudo systemctl start %s\n"+
			"Keep any disk it replaces until monad-disks status exits 0", mountErr, partition)
	}

	return nil
}

func (host *Host) move(ctx context.Context, machine *server, held *part, steps []string) error {
	if len(steps) == 0 {
		return nil
	}
	names, array := []string{held.Name}, "/dev/"+held.array
	moveErr := host.enrolls(ctx, machine, held, func() error {
		for _, step := range steps {
			if stepErr := host.touch(ctx, machine, names, mdadm, array, step); stepErr != nil {
				return stepErr
			}
		}

		return nil
	})
	if moveErr != nil || machine.errors(held.array, held.member) == 0 {
		return moveErr
	}

	return host.order(ctx, machine.entry(held.array, held.Name), errorsFile, "0")
}

// prepare divides and formats a disk that joins.
func (host *Host) prepare(
	ctx context.Context, machine *server, layout *Layout, held *disk, parts []*part,
) error {
	typed, divideErr := host.divide(ctx, machine, layout, held, func() error {
		return host.stopReading(ctx, layout, parts)
	})
	if divideErr != nil {
		return divideErr
	}

	return host.format(ctx, held, typed)
}

func (host *Host) proves(ctx context.Context, layout *Layout) (string, error) {
	typed, askErr := host.types(ctx, "Recovery passphrase of this server:")
	if askErr != nil {
		return "", refuse("no passphrase was given: %v", askErr)
	}
	if openErr := host.tries(ctx, layout, typed, piped); openErr != nil {
		return "", refuse("the passphrase does not open the system of this server: %v", openErr)
	}

	return typed, nil
}

func (host *Host) reads(ctx context.Context, device string) error {
	if _, readErr := host.Run(ctx, "", readable, device); readErr != nil {
		return refuse("%s cannot be read, and nothing was written to it: %v", device, readErr)
	}

	return nil
}

// release stops what has waited since the start for the partitions that the table makes: beside the
// format, each would work on one of them.
func (host *Host) release(ctx context.Context, held *disk, parts []*part) error {
	checks, nameErr := host.Read(ctx, "", "systemd-escape", "--path",
		"--template=systemd-fsck@.service", held.Partitions["esp"])
	if nameErr != nil {
		return nameErr
	}
	waiting := []string{systemctl, stop, held.Start, strings.TrimSpace(checks)}
	for _, each := range parts {
		if each.Unlock != "" {
			waiting = append(waiting, each.Unlock)
		}
	}
	_, stopErr := host.Run(ctx, "", waiting...)

	return stopErr
}

func (host *Host) room(ctx context.Context, machine *server, held *disk, each *part) error {
	if each.array == "" {
		return nil
	}
	own, measureErr := host.measure(ctx, machine, held, each)
	if measureErr != nil {
		return measureErr
	}
	if least := machine.least(each); machine.failure == nil && own < least {
		return refuse("%s is too small: %s would hold %d MiB, and the smallest of %s holds %d MiB",
			held.Device, each.Partition, own/mebibyte, each.array, least/mebibyte)
	}

	return nil
}

// searches gives the kinds of what is written on a disk, or on one of its partitions.
func (host *Host) searches(ctx context.Context, device string) ([]string, error) {
	found, searchErr := host.Run(ctx, "", "wipefs", "--noheadings", "--output", "TYPE", device)

	return strings.Fields(found), searchErr
}

// signed gives the kinds of what a disk holds. Of one that a replace was formatting as it was cut,
// it leaves out what that format makes: anything else was put there since.
func (host *Host) signed(ctx context.Context, machine *server, held *disk) ([]string, error) {
	if !held.halfway {
		return host.searches(ctx, held.Device)
	}
	var kinds []string
	for _, partition := range machine.partitions(held.Device) {
		found, searchErr := host.searches(ctx, partition)
		if searchErr != nil {
			return nil, searchErr
		}
		made := []string{"DM_integrity", "crypto_LUKS"}
		if partition == held.Partitions["esp"] {
			made = []string{"vfat"}
		}
		kinds = append(kinds, slices.DeleteFunc(found, func(kind string) bool {
			return slices.Contains(made, kind)
		})...)
	}

	return kinds, nil
}

func (host *Host) spread(ctx context.Context, machine *server, parts []*part) error {
	for _, held := range parts {
		if held.array != "" {
			continue
		}
		for _, chunks := range []string{"-d", "-mconvert=" + held.metadata + ",soft"} {
			if balanceErr := host.balance(ctx, held.mount, []string{chunks}); balanceErr != nil {
				return balanceErr
			}
		}
	}

	return machine.failure
}

// strange gives the array that a disk was never in, and the parts of the disk that are open. One
// with a part that a set holds, or of an array of this server, or of one that nothing here tells
// from it, may hold data of this server: it gives none.
func (host *Host) strange(
	ctx context.Context, machine *server, parts []*part,
) (array string, open []string) {
	for _, held := range parts {
		claimed := machine.claims(held)
		if machine.holds(held) || claimed != "" && !host.apart(ctx, machine, held, claimed) {
			return "", nil
		}
		if claimed != "" {
			array = held.array
		}
		if machine.rests(machine.opened[held.Name], held.Partition) {
			open = append(open, held.Name)
		}
	}

	return array, open
}

func (host *Host) strays(
	ctx context.Context, machine *server, owner *disk, parts []*part,
) error {
	for _, held := range parts {
		if !machine.stray(held) {
			continue
		}
		if readErr := host.touch(ctx, machine, []string{held.Name}, readable); readErr != nil {
			return refuse("%s, of %s, cannot be read, and nothing was written to it: %v",
				held.Partition, held.array, readErr)
		}
	}

	return host.foreign(ctx, machine, owner, parts)
}

// strike takes out what was written down of a disk before it entered an array, as md copies all of
// it, and what the start found in its place. What says how another disk parted stays, as that one
// may come back with its files. A list that does not read names no disk, and the status says so.
func (host *Host) strike(ctx context.Context, held *part) error {
	without := func(name, word string) (content string, struck bool) {
		listed, unread := fs.ReadFile(host.Files, name)
		if unread != nil {
			return "", false
		}
		lines := slices.Collect(strings.Lines(string(listed)))
		left := slices.DeleteFunc(slices.Clone(lines), func(line string) bool {
			return strings.HasPrefix(line, word+" ")
		})

		return strings.Join(left, ""), len(left) < len(lines)
	}
	if content, struck := without(ranFile, held.Name); struck {
		if _, writeErr := host.Run(ctx, content, tee, "/"+ranFile); writeErr != nil {
			return writeErr
		}
	} else if content, struck = without(behindFile, held.Name); struck {
		if _, writeErr := host.Run(ctx, content, tee, "/"+behindFile); writeErr != nil {
			return writeErr
		}
	}
	if content, struck := without(strings.TrimPrefix(held.apart, "/"), held.Disk); struck {
		return host.save(ctx, held.apart, content)
	}

	return nil
}

func (host *Host) touch(
	ctx context.Context, machine *server, names []string, words ...string,
) error {
	for _, name := range names {
		leg, movedErr := machine.node(name)
		if movedErr != nil {
			return movedErr
		}
		words = append(words, leg)
	}
	_, runErr := host.Run(ctx, "", words...)

	return runErr
}

func (host *Host) tries(ctx context.Context, layout *Layout, given string, key ...string) error {
	_, openErr := host.Run(ctx, given, slices.Concat(
		[]string{cryptsetup, unlock, testOnly}, key, []string{layout.locked()},
	)...)

	return openErr
}

func (host *Host) types(ctx context.Context, question string, how ...string) (string, error) {
	return host.Ask(ctx, slices.Concat(
		[]string{asker, "-n", forever}, how, []string{question},
	)...)
}

func (layout *Layout) parts(owner *disk) []*part {
	var parts []*part
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set := layout.Sets[name]
		for place, held := range slices.Concat(set.Members, set.Spares) {
			if held.Disk == owner.Device {
				parts = append(parts, &part{
					member: held, apart: map[bool]string{true: layout.Apart}[name == system],
					array: set.Array, metadata: set.Metadata,
					mount: layout.Mounts[name], reached: private + name, roll: set.Roll,
					check: set.Check, read: set.Read, scrub: set.Scrub, peers: set.Members,
					spares: set.Spares, slower: owner.WriteMostly, spare: place >= len(set.Members),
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

func (machine *server) admits(
	parts []*part, outcome string, judged func(held *part) []string,
) (taken bool, refusal error) {
	faults := make([]string, 0, len(parts))
	for _, held := range parts {
		taken = taken || machine.holds(held)
		faults = append(append(faults, judged(held)...), machine.apart(held)...)
	}
	for _, held := range parts {
		if taken && machine.opened[held.Name] == "" {
			faults = append(faults, held.Name+" is not open, and another set holds its disk")
		}
	}
	if machine.failure == nil && len(faults) > 0 {
		return taken, refuse(because, outcome, strings.Join(faults, listed))
	}

	return taken, machine.failure
}

func (machine *server) apart(held *part) []string {
	if machine.claims(held) == "" || slices.Contains(machine.vouched, held.Name) {
		return nil
	}

	return []string{fmt.Sprintf("%s was left out of %s, and may hold writes that it lacks: "+
		"restart, and if it stays out monad-disks status says what to do",
		held.Name, held.array)}
}

func (machine *server) awaits(ctx context.Context, array string, done func() bool) error {
	for quiet := time.Duration(0); quiet < patience; {
		if done() || machine.failure != nil {
			return machine.failure
		}
		if machine.idle(array) {
			quiet += pause
		}
		if waitErr := wait(ctx); waitErr != nil {
			return waitErr
		}
	}

	return fmt.Errorf("%w: /dev/%s", errNoPlace, array)
}

// claims gives the array that a leg says it is of, in the words of the kernel, when it is out of
// the one declared.
func (machine *server) claims(held *part) string {
	if !machine.stray(held) {
		return ""
	}
	node, openErr := machine.node(held.Name)
	machine.remember(openErr)
	if openErr != nil {
		return ""
	}
	leg, openErr := machine.files.Open(strings.TrimPrefix(node, "/"))
	machine.remember(openErr)
	if openErr != nil {
		return ""
	}
	head := make([]byte, arrayEnd)
	_, readErr := io.ReadFull(leg, head)
	machine.remember(errors.Join(readErr, leg.Close()))
	if !strings.HasPrefix(string(head[superblock:]), signature) {
		return ""
	}
	name := head[arrayAt:]

	return fmt.Sprintf("%x-%x-%x-%x-%x", name[:4], name[4:6], name[6:8], name[8:10], name[10:])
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
	if !machine.rests(machine.opened[held.Name], held.Partition) {
		return false
	}
	if held.array != "" {
		return machine.exists(machine.entry(held.array, held.Name))
	}
	folder := machine.mountedAs(held.peers)

	return folder != "" && slices.Contains(machine.within(folder, held.peers), held.member)
}

func (machine *server) idle(array string) bool {
	return machine.value(path.Join(arrays, array, "md"), syncAction) == idle
}

func (machine *server) least(held *part) int {
	least, folder := math.MaxInt, path.Join(arrays, held.array, "md")
	switch machine.value(folder, degraded) {
	case "0":
	case "":
		return 0
	default:
		least = kibibyte * machine.count(machine.value(folder, "component_size"))
	}
	for _, peer := range held.peers {
		if machine.carrier(peer) == "" {
			partition, _ := machine.target(peer.Partition)
			least = min(least, sector*machine.size(partition))
		}
	}

	return least
}

func (machine *server) owner(
	layout *Layout, device string,
) (held *disk, parts []*part, refusal error) {
	place := slices.IndexFunc(layout.Disks, func(held disk) bool { return held.Device == device })
	if place < 0 {
		return nil, nil, refuse(
			"%s is not a disk of this server: declare it, and deploy", device,
		)
	}
	if _, present := machine.target(device); !present {
		return nil, nil, refuse(noDisk, device)
	}

	return &layout.Disks[place], layout.parts(&layout.Disks[place]), nil
}

func (machine *server) node(name string) (string, error) {
	if machine.value(path.Join(blocks, machine.opened[name]), named) != name {
		return "", fmt.Errorf("%s %w", name, errMoved)
	}

	return "/dev/" + machine.opened[name], nil
}

// partitions gives those that the kernel has of a disk, by the names that udev gives them.
func (machine *server) partitions(device string) []string {
	name, _ := machine.target(device)
	var names []string
	for _, child := range machine.children(path.Join(blocks, name)) {
		if strings.HasPrefix(child.Name(), name) {
			number := machine.value(path.Join(blocks, name, child.Name()), numbered)
			names = append(names, device+ofDisk+number)
		}
	}

	return names
}

func (machine *server) placed(entry string) bool {
	_, parseErr := strconv.Atoi(machine.value(entry, slot))

	return parseErr == nil
}

func (machine *server) stray(held *part) bool {
	return held.array != "" && machine.carrier(held.member) == "" &&
		!machine.exists(machine.entry(held.array, held.Name))
}

func (machine *server) ungrown(held *part) []string {
	folder := path.Join(arrays, held.array, "md")
	faults := machine.work(folder, held.array)
	if held.spare || len(faults) > 0 {
		return faults
	}
	if machine.value(folder, syncAction) == checking {
		faults = append(faults, held.array+checked+held.array)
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
		machine.devices(folder, held.mount, held.scrub.Unit, held.peers),
		machine.members(machine.within(folder, held.peers), "", "", nil),
	)
	if work := machine.value(folder, exclusive); work != unplaced {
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

func unmap(name string) []string {
	return []string{mapper, undo, "--retry", name}
}

func (machine *server) wipe(device string) string {
	return strings.Join(slices.Concat(
		[]string{"sudo wipefs --all"}, machine.partitions(device), []string{device},
	), " ")
}

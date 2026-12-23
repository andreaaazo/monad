// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	aside     = "-old"
	private   = "/run/monad-disks/"
	replacing = "device replace"
)

var (
	errNoRoom  = errors.New("the btrfs has no chunk to empty")
	errUnknown = errors.New("the kernel does not name each device of the btrfs")
)

type renewal struct {
	*Host

	layout  *Layout
	machine *server
	held    *disk
	parts   []*part
}

// Replace gives a blank disk that the layout declares the place of a dead one in each
// of its sets, and ends once it holds their copies. When one of them holds the disk
// already, it goes on with the others.
func (host *Host) Replace(ctx context.Context, layout *Layout, dead, device string) error {
	machine := look(host.Files, host.Namer)
	held, parts, unfit := machine.owner(layout, device)
	if unfit != nil {
		return unfit
	}
	if slices.ContainsFunc(layout.Disks, func(other disk) bool { return other.Device == dead }) {
		return refuse("%s is still declared: declare %s in its place, and deploy", dead, device)
	}
	if _, present := machine.target(dead); present {
		return refuse("%s is still in this server: replace takes the place of a disk that is "+
			"dead and taken out", dead)
	}
	taken, refusal := machine.admits(parts, "no disk can be replaced now", machine.unfilled)
	if refusal != nil {
		return refusal
	}

	run := &renewal{Host: host, layout: layout, machine: machine, held: held, parts: parts}
	copyErr := error(nil)
	if !taken {
		copyErr = host.format(ctx, machine, layout, held, func() error { return run.vacate(ctx) })
	}
	if copyErr == nil {
		copyErr = run.copy(ctx)
	}
	if !errors.Is(copyErr, errNoRoom) {
		copyErr = errors.Join(copyErr, run.leave(context.WithoutCancel(ctx)))
	}
	if copyErr != nil {
		return copyErr
	}

	return run.finish(ctx)
}

func (run *renewal) begin(ctx context.Context, held *part, id string) error {
	command := []string{
		btrfs, "replace", start, "-B", "-r", id, mapped + held.Name, held.reached,
	}
	if _, startErr := run.Run(ctx, "", command...); !errors.Is(startErr, syscall.ENOSPC) {
		return startErr
	}
	emptyErr := run.balance(ctx, held.reached, []string{"-dusage=0", "-musage=0"})
	if emptyErr != nil {
		return emptyErr
	}
	_, againErr := run.Run(ctx, "", command...)
	if errors.Is(againErr, syscall.ENOSPC) {
		return fmt.Errorf("%w: %w: pack the data with btrfs balance start -dusage=90 %s, which "+
			"stays mounted for it, then run the replace again", againErr, errNoRoom, held.reached)
	}

	return againErr
}

func (run *renewal) copy(ctx context.Context) error {
	if reachErr := run.reach(ctx); reachErr != nil {
		return reachErr
	}
	run.machine = look(run.Files, run.Namer)
	for _, step := range []func(context.Context, *part) error{run.seat, run.settle} {
		for _, each := range run.parts {
			if stepErr := step(ctx, each); stepErr != nil {
				return stepErr
			}
		}
	}

	return run.rest(ctx)
}

func (run *renewal) fill(ctx context.Context, held *part) error {
	folder := run.machine.mountedAs(held.peers)
	for run.machine.value(folder, exclusive) == replacing {
		if waitErr := wait(ctx); waitErr != nil {
			return waitErr
		}
	}
	if run.machine.failure != nil {
		return run.machine.failure
	}
	if !run.machine.holds(held) {
		id, _, goneErr := run.machine.gone(held)
		if goneErr != nil {
			return goneErr
		}
		if startErr := run.begin(ctx, held, id); startErr != nil {
			return startErr
		}
	}

	return run.balance(ctx, held.reached, []string{
		"-dconvert=" + pair + ",soft,profiles=single",
		"-mconvert=" + held.metadata + ",soft,profiles=single",
	})
}

func (run *renewal) finish(ctx context.Context) error {
	machine := look(run.Files, run.Namer)
	var commands [][]string
	for _, held := range run.parts {
		if held.array == "" {
			reread := []string{"udevadm", "trigger", "--settle", mapped + held.Name}
			commands = append(commands, reread)
		}
		if held.mount != "" && len(machine.closed(held.mount)) > 0 {
			commands = append(commands, []string{"systemctl", start, held.mount})
		}
		if name := held.Name + aside; machine.opened[name] != "" {
			commands = append(commands, unmap(name))
		}
	}

	if machine.failure != nil {
		return machine.failure
	}

	return run.each(ctx, commands)
}

func (run *renewal) fits(ctx context.Context, each *part) error {
	own, measureErr := run.measure(ctx, run.machine, run.held, each)
	if measureErr != nil {
		return measureErr
	}
	_, least, goneErr := run.machine.gone(each)
	if goneErr != nil {
		return goneErr
	}
	peer := run.machine.survivor(each)
	partition, _ := run.machine.target(peer.Partition)
	mapping := run.machine.opened[peer.Name]
	own -= sector * (run.machine.size(partition) - run.machine.size(mapping))
	if run.machine.failure == nil && own < least {
		return refuse("%s is too small: %s would hold %d MiB, and the disk it replaces held %d MiB",
			run.held.Device, each.Partition, own/mebibyte, least/mebibyte)
	}

	return run.machine.failure
}

func (run *renewal) leave(ctx context.Context) error {
	var commands [][]string
	for _, each := range run.parts {
		if len(run.machine.closed(each.reached)) == 0 {
			commands = append(commands, []string{"umount", each.reached})
		}
	}

	return run.each(ctx, commands)
}

func (run *renewal) reach(ctx context.Context) error {
	var commands [][]string
	for _, each := range run.parts {
		if each.array == "" && len(run.machine.closed(each.reached)) > 0 {
			commands = append(commands, []string{
				"mount", "--mkdir=0700", "--types", btrfs, "--options",
				"degraded,subvolid=5,nosuid,nodev,noexec",
				mapped + run.machine.survivor(each).Name, each.reached,
			})
		}
	}

	return run.each(ctx, commands)
}

func (run *renewal) rest(ctx context.Context) error {
	for _, spare := range run.layout.spares() {
		if run.machine.carrier(spare.member) != "" {
			continue
		}
		if addErr := run.add(ctx, run.machine, spare); addErr != nil {
			return addErr
		}
	}

	return run.machine.failure
}

func (run *renewal) seat(ctx context.Context, held *part) error {
	if held.array == "" {
		return nil
	}
	if addErr := run.add(ctx, run.machine, held); addErr != nil || held.spare {
		return addErr
	}
	placed := func() bool {
		return run.machine.placed(run.machine.entry(held.array, held.Name))
	}
	waitErr := run.machine.awaits(ctx, held.array, func() bool {
		full := run.machine.value(path.Join(arrays, held.array, "md"), degraded) == "0"

		return full && run.machine.idle(held.array) || placed()
	})
	if waitErr != nil || placed() {
		return waitErr
	}
	if used := run.machine.used(held); len(used) > 0 {
		_, waitErr = run.Run(ctx, "", mdadm, "/dev/"+held.array,
			"--replace", mapped+used[0], "--with", mapped+held.Name)
	}

	return waitErr
}

func (run *renewal) settle(ctx context.Context, held *part) error {
	if held.array == "" {
		return run.fill(ctx, held)
	}
	entry := run.machine.entry(held.array, held.Name)

	return run.machine.awaits(ctx, held.array, func() bool {
		copied := strings.Contains(run.machine.value(entry, role), inSync)

		return held.spare || copied && run.machine.idle(held.array)
	})
}

func (run *renewal) vacate(ctx context.Context) error {
	if reachErr := run.reach(ctx); reachErr != nil {
		return reachErr
	}
	var commands [][]string
	for _, each := range run.parts {
		check := run.fits
		if each.array != "" {
			check = run.wake
		}
		commands = append(commands, run.machine.evicts(each)...)
		if checkErr := check(ctx, each); checkErr != nil {
			return checkErr
		}
	}

	return run.each(ctx, commands)
}

func (run *renewal) wake(ctx context.Context, each *part) error {
	if run.machine.value(path.Join(arrays, each.array, "md"), degraded) != "" {
		return run.machine.failure
	}
	if _, runErr := run.Run(ctx, "", mdadm, "--run", "/dev/"+each.array); runErr != nil {
		return runErr
	}

	return run.room(ctx, run.machine, run.held, each)
}

func (layout *Layout) spares() []*part {
	var spares []*part
	for place := range layout.Disks {
		for _, each := range layout.parts(&layout.Disks[place]) {
			if each.spare {
				spares = append(spares, each)
			}
		}
	}

	return spares
}

func (machine *server) dead(device string) bool {
	carriers := machine.children(path.Join(blocks, device, slaves))

	return !slices.ContainsFunc(carriers, func(carrier fs.DirEntry) bool {
		return machine.exists(path.Join(blocks, carrier.Name()))
	})
}

func (machine *server) evicts(held *part) [][]string {
	var commands [][]string
	if machine.exists(machine.entry(held.array, held.Name)) {
		name := mapped + held.Name
		commands = [][]string{{mdadm, "/dev/" + held.array, "--fail", name, detach, name}}
	}
	switch {
	case machine.opened[held.Name] == "":
		return nil
	case held.array == "":
		return [][]string{{mapper, "rename", held.Name, held.Name + aside}}
	default:
		return append(commands, unmap(held.Name))
	}
}

func (machine *server) gone(held *part) (number string, size int, refusal error) {
	for _, entry := range machine.children(path.Join(machine.mountedAs(held.peers), devInfo)) {
		bytes, lost, lostErr := machine.lost(held, entry.Name())
		if lostErr != nil {
			return "", 0, lostErr
		}
		if !lost {
			continue
		}
		if number != "" {
			return "", 0, refuse("%s misses more than one disk: put back each one that still "+
				"works, as replace needs every other disk", held.mount)
		}
		number, size = entry.Name(), bytes
	}
	if number == "" {
		return "", 0, cmp.Or(machine.failure, refuse("%s misses no disk", held.mount))
	}

	return number, size, machine.failure
}

func (machine *server) lost(held *part, number string) (size int, lost bool, refusal error) {
	folder := machine.mountedAs(held.peers)
	name, size := machine.namer(held.reached, number)
	device := cmp.Or(machine.opened[name], name)
	gone := machine.value(path.Join(folder, devInfo, number), missing) == "1"
	if size == 0 || !gone && !machine.exists(path.Join(blocks, device)) {
		return 0, false, fmt.Errorf("%w: %s, %s", errUnknown, held.mount, name)
	}

	return size, gone || machine.dead(device) || !machine.exists(folder+legs+device), nil
}

func (machine *server) shut(held *part) []string {
	var faults []string
	for _, peer := range held.peers {
		fault := machine.carrier(peer)
		if _, present := machine.target(peer.Disk); present && fault != "" && peer != held.member {
			faults = append(faults, fault)
		}
	}

	return faults
}

func (machine *server) size(device string) int {
	return machine.count(machine.value(path.Join(blocks, device), "size"))
}

func (machine *server) survivor(held *part) member {
	place := slices.IndexFunc(held.peers, func(peer member) bool {
		return peer != held.member && machine.carrier(peer) == ""
	})
	if place < 0 {
		return member{}
	}

	return held.peers[place]
}

func (machine *server) unfilled(held *part) []string {
	device := machine.opened[held.Name]
	if device != "" && !machine.rests(device, held.Partition) && !machine.dead(device) {
		return []string{held.Name + " is open on another disk, which still answers"}
	}
	switch {
	case held.array == "":
		return machine.unrenewed(held)
	case !machine.holds(held):
		return machine.unvacant(held)
	}
	if fault := broken(machine.value(machine.entry(held.array, held.Name), role)); fault != "" {
		return []string{held.Name + fault}
	}

	return nil
}

func (machine *server) unrenewed(held *part) []string {
	if machine.survivor(held) == (member{}) {
		return []string{"no other disk of " + held.mount + " is open"}
	}
	folder := machine.mountedAs(held.peers)
	if folder == "" {
		return machine.shut(held)
	}
	work := machine.value(folder, exclusive)
	if work == unplaced || work == replacing && machine.holds(held) {
		return nil
	}

	return []string{held.mount + " is at work: " + work}
}

func (machine *server) unvacant(held *part) []string {
	folder := path.Join(arrays, held.array, "md")
	if !machine.exists(folder) {
		return []string{held.array + " does not run, and none of its disks is open"}
	}
	if work := machine.value(folder, syncAction); work != "" && work != idle {
		return []string{held.array + " is at work: " + work}
	}
	if held.spare || machine.value(folder, degraded) != "0" || len(machine.used(held)) > 0 {
		return nil
	}

	return []string{held.array + " misses no disk"}
}

func (machine *server) used(held *part) []string {
	var used []string
	for _, spare := range held.spares {
		if machine.placed(machine.entry(held.array, spare.Name)) {
			used = append(used, spare.Name)
		}
	}

	return used
}

func wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(pause):
		return nil
	}
}

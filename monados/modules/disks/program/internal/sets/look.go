// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	apartFrom = "-leg"
	before    = "old/"
	bySector  = "%d sectors"
	endLook   = "To end it: sudo systemctl stop '" + looks + "*' && sudo monad-disks close-disk"
	half      = 2
	inBlocks  = "%d KiB"
	lazily    = "--lazy"
	ofLook    = "look-"
	looking   = "/run/" + looks
	looks     = "monad-disks-look"
	notHere   = "not here: "
	largest   = 256
	least     = 16
	resumes   = "to go on with the read: sudo systemctl start --no-block %s. After it %s may be " +
		"written over: copy first what only that disk holds"
	seen      = within + ". Copy files out of here: no disk changes. exit ends it"
	unlocking = 1024
	unshown   = "%s does not open: %w"
	within    = "read only in " + looking + ": %s, with their subvolumes at the top"
)

var (
	errEnded = errors.New("look ended: a line above says why, or another command ended it, as " +
		"join, replace, or a start of the return or of the read")
	errHeader = errors.New("its array header does not say where its data are")
	errOpen   = errors.New("a disk gives no answer, so what look opened is still held: all of it " +
		"closes by itself once that disk answers, and a restart of the server does not end before")
	errUnshown = errors.New("nothing opens: the lines above say why")
)

// Look gives the terminal to a shell of its own, which sees, read only, what a disk that is out
// of its arrays holds, and the fast data while they stay closed. A unit holds the shell, so all
// closes with it, however it ends. It stops the read, which would bring that disk back. Its work is
// that of OpenDisk, or of WriteDisk.
func (host *Host) Look(ctx context.Context, layout *Layout, device, work string) error {
	machine := look(host.Files, host.Namer)
	if len(machine.lookedAt()) > 0 {
		return refuse("look is open already. " + endLook)
	}
	left, _, refusal := machine.left(layout, device)
	if work == toWrite {
		refusal = cmp.Or(host.unwritable(ctx, layout), host.excuses(layout, refusal))
	}
	if refusal != nil {
		return refusal
	}
	parts := len(left) + len(machine.behind(layout, 0))
	room, refusal := machine.spares(parts)
	if refusal != nil {
		return refusal
	}
	self, selfErr := host.Self()
	if selfErr != nil {
		return selfErr
	}
	unit := layout.Sets[system].Read.Unit
	_, stopErr := host.Run(ctx, "", systemctl, stop, unit)
	defer func() {
		goesOn := fmt.Sprintf(resumes, unit, device)
		if waitErr := host.waits(layout); waitErr != nil {
			goesOn = waitErr.Error()
		}
		host.Say(goesOn)
	}()
	if failure := errors.Join(stopErr, host.clears(ctx)); failure != nil {
		return failure
	}

	openErr := host.Hand(ctx, "systemd-run", "--pty", "--wait", "--collect", "--quiet",
		"--unit="+looks, "--setenv=PATH", "--property=User=root", "--property=PrivateMounts=yes",
		fmt.Sprintf("--property=TemporaryFileSystem=%s:mode=0700,size=%dM", looking, parts*room),
		"--property=WorkingDirectory="+looking, "--property=SendSIGHUP=yes",
		"--property=TimeoutStopSec=5", "--property=ExecStopPost="+self+" close-disk",
		self, work, strconv.Itoa(room), device)
	if ended := (&exec.ExitError{}); errors.As(openErr, &ended) {
		return errEnded
	}

	return openErr
}

// OpenDisk is the work of the unit of Look: it opens each part that opens, with some MiB of memory
// for what the opening changes, then runs the shell. The data in use open last and are let go
// first, so an old disk that stops answering does not hold them.
func (host *Host) OpenDisk(ctx context.Context, layout *Layout, device, mebibytes string) error {
	room, roomErr := strconv.Atoi(mebibytes)
	if roomErr != nil {
		return roomErr
	}
	used := look(host.Files, host.Namer).behind(layout, room)
	open, openErr := host.reveals(ctx, layout, device, room, used)
	if openErr != nil {
		return openErr
	}
	if len(open) == 0 {
		return errUnshown
	}
	host.Say(fmt.Sprintf(seen, strings.Join(open, joint)))

	return errors.Join(host.shell(ctx), host.lets(ctx, open))
}

// CloseDisk removes what OpenDisk made, once its unit ended, however it ended. What a program that
// waits for a disk with no answer still holds goes by itself, once that program ends.
func (host *Host) CloseDisk(ctx context.Context) error {
	machine := look(host.Files, host.Namer)
	if left := machine.lookedAt(); len(left) > 0 {
		_, closeErr := host.Run(ctx, "", append([]string{mapper, undo, deferred}, left...)...)
		if closeErr != nil {
			return closeErr
		}
	}
	for range closing {
		machine = look(host.Files, host.Namer)
		if machine.failure != nil || len(machine.lookedAt()) == 0 {
			return machine.failure
		}
		if waitErr := wait(ctx); waitErr != nil {
			return waitErr
		}
	}

	return errOpen
}

// leaves ends the shell of Look, which holds the disk that comes back, and says when a disk with
// no answer keeps it open. A copy of the data that waits for an answer stops it first.
func (host *Host) leaves(ctx context.Context, layout *Layout) error {
	if waitErr := host.waits(layout); waitErr != nil {
		return waitErr
	}
	machine := look(host.Files, host.Namer)
	if len(machine.lookedAt()) == 0 {
		return nil
	}
	_, stopErr := host.Run(ctx, "", systemctl, stop, looks+"*")
	if stopErr == nil && len(look(host.Files, host.Namer).lookedAt()) > 0 {
		return errOpen
	}

	return stopErr
}

// located gives what mdadm says of the place of the data on a leg, and, when the superblock of the
// leg was erased, what it says of a disk in use: mdadm takes that place from one as it adds a leg.
func (host *Host) located(
	ctx context.Context, machine *server, held *part,
) (said map[string]string, failure error) {
	said, failure = host.examine(ctx, machine, held.Name, mdadm, examines)
	used := machine.inUse(held.array)
	if failure == nil || errors.Is(failure, errSilent) || len(used) == 0 {
		return said, failure
	}
	node, movedErr := machine.node(held.Name)
	if movedErr != nil {
		return nil, movedErr
	}
	if _, readErr := host.superblock(ctx, node); !errors.Is(readErr, halves.ErrErased) {
		return nil, failure
	}

	return host.examine(ctx, machine, used[0], mdadm, examines)
}

// parts gives the data of a leg that is out of its array, a device that holds the leg for itself
// alone: md refuses it meanwhile.
func (host *Host) parts(
	ctx context.Context, layout *Layout, held *part, room int,
) (*volume, error) {
	machine := look(host.Files, host.Namer)
	said, readErr := host.located(ctx, machine, held)
	if readErr != nil {
		return nil, readErr
	}
	var from, size int
	_, fromErr := fmt.Sscanf(said["Data Offset"], bySector, &from)
	_, sizeErr := fmt.Sscanf(said["Array Size"], inBlocks, &size)
	if fromErr != nil || sizeErr != nil {
		return nil, errHeader
	}
	name := ofLook + "old-" + held.name()
	key := []string{"--key-file=" + held.read.Key}
	if held.read.Key == "" {
		key = layout.key()
	}
	leg, movedErr := machine.node(held.Name)
	if movedErr != nil {
		return nil, movedErr
	}
	_, holdErr := host.Run(ctx, "", mapper, creates, name+apartFrom, readOnly, table,
		fmt.Sprintf("0 %d linear %s %d", size*kibibyte/sector, leg, from))

	return &volume{
		name: name, from: mapped + name + apartFrom, open: "", store: looking,
		shown: path.Join(looking, before, held.name()), key: key, asks: true,
		room: room * mebibyte, writes: false,
	}, holdErr
}

func (host *Host) legs(
	ctx context.Context, layout *Layout, left []*part, room int,
) (legs []*volume, faults []string) {
	for _, held := range left {
		leg, legErr := host.parts(ctx, layout, held, room)
		if legErr != nil {
			faults = append(faults, fmt.Errorf(unshown, held.Name, legErr).Error())

			continue
		}
		legs = append(legs, leg)
	}

	return legs, faults
}

func (host *Host) lets(ctx context.Context, open []string) error {
	steps := make([][]string, 0, 1)
	for _, name := range open {
		if !strings.HasPrefix(name, before) {
			steps = append(steps, []string{umount, lazily, path.Join(looking, name)})
		}
	}

	return host.each(context.WithoutCancel(ctx), steps)
}

// reveals opens each part of the disk that is out, and the data in use after them, and names what
// does not open.
func (host *Host) reveals(
	ctx context.Context, layout *Layout, device string, room int, used []*volume,
) (open []string, failure error) {
	left, others, refusal := look(host.Files, host.Namer).left(layout, device)
	if refusal != nil {
		return nil, refusal
	}
	legs, unheld := host.legs(ctx, layout, left, room)
	open, closed := host.shows(ctx, append(legs, used...))
	for _, other := range slices.Concat(others, unheld, closed) {
		host.Say(notHere, other)
	}

	return open, ctx.Err()
}

func (host *Host) shell(ctx context.Context) error {
	endErr := host.Hand(ctx, "bash", "--login")
	if ended := (&exec.ExitError{}); errors.As(endErr, &ended) {
		return ctx.Err()
	}

	return endErr
}

func (host *Host) shows(ctx context.Context, volumes []*volume) (open, faults []string) {
	for _, held := range volumes {
		name := strings.TrimPrefix(held.shown, looking+"/")
		openErr := host.hides(ctx, held)
		if openErr == nil {
			_, openErr = host.opens(ctx, held)
		}
		if openErr == nil {
			open = append(open, name)

			continue
		}
		if fullErr := host.filled(ctx, held); errors.Is(fullErr, errFull) {
			openErr = fullErr
		}
		faults = append(faults, fmt.Errorf(unshown, name, openErr).Error())
	}

	return open, faults
}

// behind gives the data in use that stay closed.
func (machine *server) behind(layout *Layout, room int) []*volume {
	var volumes []*volume
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set := layout.Sets[name]
		if !machine.withheld(&set, layout.Mounts[name]) {
			continue
		}
		closed := machine.closedBy(
			&part{array: set.Array, read: set.Read}, ofLook+name, path.Join(looking, name),
		)
		closed.store, closed.room, closed.asks = looking, room*mebibyte, true
		volumes = append(volumes, closed)
	}

	return volumes
}

// left gives each part of a disk that is out of its array, and says why the others are not.
func (machine *server) left(
	layout *Layout, device string,
) (left []*part, others []string, refusal error) {
	place := slices.IndexFunc(layout.Disks, func(held disk) bool { return held.Device == device })
	if place < 0 {
		return nil, nil, refuse("%s is not a disk of this server: monad-disks status names those "+
			"that are out", device)
	}
	for _, held := range layout.parts(&layout.Disks[place]) {
		fault := machine.carrier(held.member)
		switch {
		case held.array == "":
			others = append(others, held.Name+" is of a btrfs, which only its other disks open")
		case fault != "":
			others = append(others, fault)
		case !machine.runs(held.array):
			others = append(others, held.array+" does not run, so "+held.Name+" may be the only "+
				"copy in use, not an old one: monad-disks status says what it misses")
		case machine.exists(machine.entry(held.array, held.Name)):
			others = append(others, held.Name+" is in "+held.array)
		default:
			left = append(left, held)
		}
	}
	if machine.failure == nil && len(left) == 0 {
		return nil, nil, refuse("%s has nothing old to show:\n  %s", device,
			strings.Join(others, listed))
	}

	return left, others, machine.failure
}

// lookedAt gives what Look opened, each device after those that hold it.
func (machine *server) lookedAt() []string {
	names := slices.DeleteFunc(slices.Collect(maps.Keys(machine.opened)), func(name string) bool {
		return !strings.HasPrefix(name, ofLook)
	})
	slices.SortFunc(names, func(one, other string) int {
		return cmp.Or(cmp.Compare(depth(one), depth(other)), cmp.Compare(one, other))
	})

	return names
}

// spares gives the MiB of memory for what the opening of each part changes: for them all, half of
// what is free beside the most that a key takes, which cryptsetup made with at most 1 GiB and half
// of the memory of the server.
func (machine *server) spares(parts int) (room int, refusal error) {
	memory := make(map[string]int)
	for line := range strings.Lines(machine.value(processes, "meminfo")) {
		held := strings.Fields(line)
		memory[held[0]] = machine.count(held[1]) / kibibyte
	}
	free, derives := memory["MemAvailable:"], min(unlocking, memory["MemTotal:"]/half)
	room = min(largest, (free-derives)/half/parts)
	if machine.failure == nil && room < least {
		return 0, refuse("nothing was opened: it needs %d MiB of memory free, and %d are",
			derives+least*half*parts, free)
	}

	return room, machine.failure
}

func depth(name string) int {
	if strings.HasSuffix(name, replayed) {
		return 0
	}

	return 1
}

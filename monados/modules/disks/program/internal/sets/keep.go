// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
)

const (
	activating = "activating"
	apartLook  = "; sudo monad-disks look %s shows its files"
	erase      = "erase"
	fastLook   = ": the menu chooses the system alone, and mdadm took the fast data of the disks " +
		"written most; sudo monad-disks look %s shows them"
	halfway = "%w\nit stopped halfway: while monad-disks status shows what is set aside, run " +
		"this again%s"
	latest = "%s: fewer than two disks in use hold it whole, so what no longer reads there " +
		"may be left only on %s: nothing was erased. First add a whole disk to it, with sudo " +
		"monad-disks join"
	numbering   = 5 * time.Minute
	numbers     = "monad-boot-align-%d.service"
	startsAgain = " to go on. The next starts go on from the disks in use"
	written     = "Update Time"
)

var errNoTurn = errors.New("nothing was erased: the start partitions of the disks in use did " +
	"not take the next start, which may go back to the other disks: " + whyNot)

type rival struct {
	*part

	last string
}

// KeepDisk erases what is set aside of each array that the disk serves, once the person types it:
// md copies the disks in use over it. When that is the system, their start partitions first take
// every next start, or one cut halfway would look on the others for versions that are gone.
func (host *Host) KeepDisk(ctx context.Context, layout *Layout, device string) error {
	if _, noTerminal := host.Ask(ctx, "tty", "--silent"); noTerminal != nil {
		return refuse("keep asks before it erases: run it in a terminal")
	}
	first, left, refusal := host.judges(ctx, layout, device)
	if refusal != nil {
		return refusal
	}
	unit := layout.Sets[system].Read.Unit
	ran, keepErr := host.pauses(ctx, unit)
	if keepErr == nil {
		var erased bool
		erased, keepErr = first.erases(ctx, layout, device, left)
		ran = ran || erased
	}
	if ran {
		_, startErr := host.Run(context.WithoutCancel(ctx), "", systemctl, start, behind, unit)
		keepErr = errors.Join(keepErr, startErr)
	}

	return keepErr
}

func (host *Host) judges(
	ctx context.Context, layout *Layout, device string,
) (run *returning, left []rival, refusal error) {
	if waitErr := host.waits(layout); waitErr != nil {
		return nil, nil, refuse("%v", waitErr)
	}
	run = host.returning(layout, nil)
	if len(run.machine.lookedAt()) > 0 {
		return nil, nil, refuse("look is open: copy out what you need. " + endLook)
	}
	run.machine.sift(layout)
	run.machine.recall(layout, host.Now())
	_, parts, unfit := run.machine.owner(layout, device)
	if unfit != nil {
		return nil, nil, unfit
	}
	left, refusal = run.rivals(ctx, layout, device, parts)
	unmounted := run.machine.unstarted(layout.Disks)
	if refusal == nil && layout.turns(left) && unmounted != nil {
		refusal = refuse("whose turn the next start is does not read: %s",
			strings.Join(unmounted, listed))
	}

	return run, left, errors.Join(run.machine.failure, refusal)
}

// pauses stops the read, which holds the data in use, and says whether it ran.
func (host *Host) pauses(ctx context.Context, unit string) (ran bool, failure error) {
	state, readErr := host.Read(ctx, "", systemctl, "show", "--property=ActiveState", "--value",
		unit)
	_, stopErr := host.Run(ctx, "", systemctl, stop, unit)

	return strings.TrimSpace(state) == activating, errors.Join(readErr, stopErr)
}

func (run *returning) again(
	ctx context.Context, layout *Layout, device string, left []rival,
) (judged *returning, changed error) {
	if layout.turns(left) {
		changed = run.turn(ctx, layout)
	}
	if changed == nil {
		var now []rival
		judged, now, changed = run.judges(ctx, layout, device)
		if changed == nil && !slices.EqualFunc(left, now, rival.equal) {
			changed = refuse("what is set aside changed since it was shown: run this again")
		}
	}
	if changed != nil && layout.turns(left) {
		short, stop := context.WithTimeout(context.WithoutCancel(ctx), numbering)
		defer stop()
		changed = errors.Join(changed, run.number(short, layout, run.machine.begun.why))
	}

	return judged, changed
}

func (run *returning) beside(
	ctx context.Context, layout *Layout, held *part,
) (left []rival, refusal error) {
	for _, other := range layout.asides(run.machine, held) {
		if fault := run.machine.unsound(layout, held); fault != nil {
			return nil, fault
		}
		last, unfit := run.dated(ctx, other)
		if unfit != nil {
			return nil, unfit
		}
		if run.machine.failure == nil && run.machine.unmarked(held.array) < twice {
			return nil, refuse(latest, held.array, other.Disk)
		}
		left = append(left, rival{part: other, last: last})
	}

	return left, nil
}

func (run *returning) confirm(ctx context.Context, layout *Layout, left []rival) error {
	found, readErr := Read(run.Files, run.Namer, layout, run.Now())
	if readErr != nil {
		return readErr
	}
	for _, set := range found {
		if set.Faults != nil {
			run.Say(set.Name, ": not whole", listed, strings.Join(set.Faults, listed))
		}
	}
	for _, each := range left {
		used := run.machine.wrote(layout.holding(each.array)).last
		run.Say(fmt.Sprintf("this erases for good the %s of %s, last written %s; the disks in "+
			"use were last written %s, before this start", path.Base(each.reached), each.Disk,
			each.last, used.In(run.Now().Location()).Format(time.ANSIC)))
	}
	if emptyErr := run.Empty(); emptyErr != nil {
		return emptyErr
	}
	typed, askErr := run.types(ctx, "Type "+erase+" to go on:", echoes)
	if askErr != nil || strings.TrimSpace(typed) != erase {
		return refuse("nothing was erased: %s was not typed", erase)
	}

	return nil
}

func (run *returning) dated(ctx context.Context, held *part) (last string, refusal error) {
	heard := run.ask(ctx, []*part{held})[held.Name]
	doubt, failure := error(nil), heard.failure
	if failure == nil {
		doubt, failure = run.doubt(ctx, held, heard.said)
	}
	last = heard.said[written]
	switch {
	case failure != nil:
		return "", refuse("what %s holds is not known: %v", held.Disk, failure)
	case doubt == nil:
		return "", refuse("%s holds nothing of its own, and comes back by itself: run %s",
			held.Disk, anew)
	case !errors.Is(doubt, errWrote):
		return "", refuse("%s stays as it is: %v", held.Disk, doubt)
	case last == "":
		return "", refuse("when %s was last written is not known", held.Disk)
	default:
		return last, nil
	}
}

func (run *returning) erases(
	ctx context.Context, layout *Layout, device string, left []rival,
) (erased bool, failure error) {
	if unsure := run.confirm(ctx, layout, left); unsure != nil {
		return false, unsure
	}
	judged, changed := run.again(ctx, layout, device, left)
	if changed != nil {
		return false, changed
	}

	return true, judged.takes(context.WithoutCancel(ctx), layout, left)
}

func (run *returning) number(ctx context.Context, layout *Layout, word string) error {
	if _, writeErr := run.Run(ctx, word, tee, "/"+reasonFile); writeErr != nil {
		return writeErr
	}
	restart := []string{systemctl, "restart"}
	for place := range layout.Disks {
		if run.machine.mounted(layout.Disks[place].Start) != nil {
			restart = append(restart, fmt.Sprintf(numbers, place))
		}
	}
	_, restartErr := run.Run(ctx, "", restart...)

	return restartErr
}

func (run *returning) rivals(
	ctx context.Context, layout *Layout, device string, parts []*part,
) (left []rival, refusal error) {
	machine, itself := run.machine, ""
	for _, held := range parts {
		if machine.aside[held.Name] != "" {
			itself = map[bool]string{true: apartLook, false: fastLook}[held.mount == ""]
		}
		if held.array == "" || !machine.serves(held.array, held.Name) {
			continue
		}
		beside, unfit := run.beside(ctx, layout, held)
		if unfit != nil {
			return nil, unfit
		}
		left = append(left, beside...)
	}
	switch {
	case left != nil:
		return left, nil
	case itself != "":
		return nil, refuse(
			"%s is set aside, and this server runs from the others%s",
			device,
			fmt.Sprintf(itself, device),
		)
	default:
		return nil, refuse("nothing is set aside beside %s: there is nothing to erase", device)
	}
}

// takes gives each place to md. What was read of an array stays known until its last one, so that a
// run that goes on after a failure does not read it again, and no later than that.
func (run *returning) takes(ctx context.Context, layout *Layout, left []rival) error {
	var kept error
	for place, each := range left {
		unread := *each.part
		unread.read = job{}
		if enterErr := run.enter(ctx, &unread); enterErr != nil {
			next := map[bool]string{true: startsAgain, false: ""}[layout.turns(left)]

			return errors.Join(fmt.Errorf(halfway, enterErr, next), kept,
				run.settle(ctx, layout, left[:place]))
		}
		if place+1 == len(left) || left[place+1].array != each.array {
			_, dropErr := run.Run(ctx, "", remove, force, each.read.Result)
			kept = errors.Join(kept, dropErr)
		}
	}

	return errors.Join(kept, run.settle(ctx, layout, left))
}

func (run *returning) settle(ctx context.Context, layout *Layout, left []rival) error {
	begun := &run.machine.begun
	apart := maps.Clone(begun.apart)
	for _, each := range left {
		if each.starts() {
			delete(apart, each.Disk)
		}
	}
	if !maps.Equal(apart, begun.apart) {
		return run.save(ctx, layout.Apart, lined(apart))
	}

	return nil
}

func (run *returning) turn(ctx context.Context, layout *Layout) error {
	notes := strings.TrimPrefix(layout.Notes, "/")
	told := func() int { return strings.Count(run.machine.value("", notes), keptWord) }
	before := told()
	short, stop := context.WithTimeout(ctx, numbering)
	defer stop()
	turnErr := run.number(ctx, layout, keptWord)
	for turnErr == nil && told() == before {
		turnErr = wait(short)
	}
	if turnErr != nil {
		return fmt.Errorf("%w\n%w", errNoTurn, turnErr)
	}

	return nil
}

func (each rival) equal(other rival) bool {
	return each.Name == other.Name && each.last == other.last
}

func (each rival) starts() bool {
	return each.mount == ""
}

func (layout *Layout) asides(machine *server, held *part) []*part {
	var left []*part
	for place := range layout.Disks {
		for _, other := range layout.parts(&layout.Disks[place]) {
			if other.array == held.array && machine.aside[other.Name] != "" {
				left = append(left, other)
			}
		}
	}

	return left
}

func (layout *Layout) holding(array string) *declared {
	for name := range layout.Sets {
		if set := layout.Sets[name]; set.Array == array {
			return &set
		}
	}

	return &declared{}
}

func (layout *Layout) turns(left []rival) bool {
	return layout.Notes != "" && slices.ContainsFunc(left, rival.starts)
}

func (machine *server) unsound(layout *Layout, held *part) error {
	if machine.value(path.Join(arrays, held.array, "md"), syncAction) == checking {
		return refuse("%s%s%s", held.array, checked, held.array)
	}
	if machine.wrote(layout.holding(held.array)).last.IsZero() {
		return refuse("when the disks in use were last written is not known: sudo journalctl " +
			"--boot --unit=monad-arrays.service says why. Restart, and run this again")
	}
	for _, peer := range slices.Concat(held.peers, held.spares) {
		entry := machine.entry(held.array, peer.Name)
		state := machine.value(entry, role)
		switch {
		case state == "":
		case broken(state) != "":
			return refuse("%s%s, and it is in use: put a new disk in its place first", peer.Disk,
				broken(state))
		case !strings.Contains(state, inSync) && machine.placed(entry):
			return refuse("%s is not a whole copy yet: wait until md has copied it, then run this "+
				"again", peer.Disk)
		default:
		}
	}

	return nil
}

func (machine *server) unmarked(array string) int {
	found := 0
	for _, name := range machine.inUse(array) {
		if machine.value(machine.entry(array, name), badBlocks) == "" {
			found++
		}
	}

	return found
}

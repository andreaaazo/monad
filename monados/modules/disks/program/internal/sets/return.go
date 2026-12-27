// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	answers   = 15 * time.Second
	badBlocks = "bad_blocks"
	copying   = "dd"
	direct    = "iflag=direct"
	dirtied   = "%d bits (chunks), %d dirty"
	last      = ". Last, as it erases this one for good: "
	nameless  = ". No command by hand reaches it before that restart, as udev gave it no name"
	placing   = "Device Role"
	present   = "AR"
	quietly   = "status=none"
	remove    = "rm"
	renew     = "; or take this one out, and put a new one in its place"
	rescue    = ". It may be the only copy of the last writes, so leave it. First connect each " +
		"disk that monad-disks status calls missing, and restart"
	seating = 5 * time.Second
	then    = "; then do what it says"
	twice   = 2
	waiting = ", with no place yet: md gives it one, and copies it, when it ends its other work"
)

var (
	errAsked     = errors.New("no disk comes back before look --write has its answer")
	errHeld      = errors.New("it had a place, so it may hold part of a cut copy")
	errNoWhole   = errors.New("no disk in use is a whole copy of its array")
	errPending   = errors.New("the disks in use were not read yet")
	errShort     = errors.New("it lists an array not whole, so it may hold part of a cut copy")
	errSilent    = fmt.Errorf("it gave no answer in %v", answers)
	errStayed    = errors.New("a disk stays out for a failure, which is named above")
	errUnclear   = errors.New("its bitmap does not say whether it had a place")
	errUnproven  = errors.New("no disk in use shows that it holds nothing of its own")
	errUnwritten = errors.New("it has blocks that it could not write, which this one may hold")
	errWrote     = errors.New("it had a place, and may hold writes that the disks in use lack")
)

type answer struct {
	said    map[string]string
	failure error
}

type returning struct {
	*Host

	machine  *server
	aside    map[string]string
	heard    map[string]*witness
	read     map[string][]string
	old      []*part
	unplaced []*part
	waits    bool
}

type witness struct {
	leg     *halves.Leg
	failure error
}

// ReturnDisks adds again each disk that the start left out of its array, when all of it
// answers, when a disk in use shows that it holds nothing of its own, and, for a spare, no copy
// on it was cut: md copies all of it when it takes a place. One that had a place waits for
// ReadDisks, which this starts, unless two disks in use are whole; and ReadDisks waits for one
// that md gives no place yet, and opens the data that waited for one that has it. Any other disk
// that is out stays as it is, and those that may hold writes of their own are listed for who asks
// how the sets are. None comes back while a copy of the data waits for an answer, nor when that
// does not read.
func (host *Host) ReturnDisks(ctx context.Context, layout *Layout) error {
	leftErr := host.leaves(ctx, layout)
	run := host.returning(nil)
	run.waits = host.waits(layout) != nil
	markErr := run.mark(ctx, layout)
	stayed := run.every(ctx, layout)
	for _, held := range run.old {
		host.Say(held.Name, " comes back to ", held.array, " once ", held.read.Unit, " has read "+
			"what the disks in use hold: sudo journalctl --unit=", held.read.Unit, " says how it "+
			"goes")
	}
	waits := slices.Concat(run.old, run.unplaced)
	if len(waits) > 0 && waits[0].read.Unit != "" {
		_, startErr := host.Run(ctx, "", systemctl, start, behind, waits[0].read.Unit)
		stayed = errors.Join(stayed, startErr)
	}

	return errors.Join(markErr, stayed, run.machine.failure, leftErr, run.list(ctx))
}

func (host *Host) returning(read map[string][]string) *returning {
	return &returning{
		Host: host, machine: look(host.Files, host.Namer), aside: make(map[string]string),
		heard: make(map[string]*witness), old: nil, unplaced: nil, read: read,
		waits: false,
	}
}

func (run *returning) ask(ctx context.Context, legs []*part) map[string]answer {
	heard := make(map[string]answer)
	for _, each := range legs {
		if each.array == "" {
			continue
		}
		said, failure := run.examine(ctx, run.machine, each.Name, "monad-disk-answers")
		heard[each.Name] = answer{said: said, failure: failure}
		if errors.Is(failure, errSilent) {
			for _, other := range legs {
				heard[other.Name] = heard[each.Name]
			}

			return heard
		}
	}

	return heard
}

func (run *returning) back(
	ctx context.Context, held *part, heard answer, legs []*part,
) error {
	doubt, readErr := error(nil), heard.failure
	if readErr == nil {
		doubt, readErr = run.weighs(ctx, held, heard.said)
	}
	stays, ways := held.Name+" stays out of "+held.array+", as it is: ", rescue
	if len(legs) == 1 {
		ways += renew
	}
	switch {
	case readErr != nil:
		run.keeps(held.Name)

		return fmt.Errorf("%s%w", stays, readErr)
	case doubt == nil:
		return run.enter(ctx, held)
	case errors.Is(doubt, errPending):
		run.old = append(run.old, held)
	case errors.Is(doubt, errNoWhole), errors.Is(doubt, errUnwritten), errors.Is(doubt, errAsked):
		run.Say(stays, doubt)
	case errors.Is(doubt, errWrote):
		run.aside[held.Name] = "last written " + heard.said["Update Time"]
		run.Say(stays, doubt, rescue, then)
	case !run.machine.exists(strings.TrimPrefix(mapped, "/") + held.Name):
		run.Say(stays, doubt, ways, nameless)
	default:
		run.Say(stays, doubt, ways, last, held.byHand())
	}

	return nil
}

func (held *part) byHand() string {
	line := "sudo mdadm /dev/" + held.array + " --add-spare " + mapped + held.Name
	if held.slower {
		line += " && echo writemostly | sudo tee /" + path.Join(arrays, held.array, "md",
			"dev-$(basename $(realpath "+mapped+held.Name+"))", role)
	}

	return line
}

func (run *returning) doubt(
	ctx context.Context, held *part, said map[string]string,
) (doubt, failure error) {
	left, failure := run.leg(ctx, held.Name)
	if failure != nil {
		return nil, failure
	}
	doubt, failure = run.judge(ctx, held, left)
	if doubt != nil || failure != nil || !left.Spare() {
		return doubt, failure
	}

	return run.signs(ctx, held, said)
}

func (run *returning) enter(ctx context.Context, held *part) error {
	if held.read.Unit != "" {
		if _, dropErr := run.Run(ctx, "", remove, force, held.read.Result); dropErr != nil {
			return dropErr
		}
	}
	if addErr := run.add(ctx, run.machine, held); addErr != nil || held.spare {
		return addErr
	}
	short, stop := context.WithTimeout(ctx, seating)
	defer stop()
	entry := run.machine.entry(held.array, held.Name)
	waitErr := run.machine.awaits(short, held.array, func() bool {
		return run.machine.value(path.Dir(entry), degraded) == "0" || run.machine.placed(entry)
	})
	if errors.Is(waitErr, context.DeadlineExceeded) {
		run.Say(held.Name, " is in ", held.array, waiting)
		run.unplaced = append(run.unplaced, held)

		return nil
	}
	if waitErr == nil && held.read.Key != "" && run.machine.mounted(held.mount) == nil {
		run.unplaced = append(run.unplaced, held)
	}

	return waitErr
}

func (run *returning) every(ctx context.Context, layout *Layout) error {
	var stayed error
	for place := range layout.Disks {
		if !run.tried(ctx, layout.parts(&layout.Disks[place])) {
			stayed = errStayed
		}
	}

	return stayed
}

func (run *returning) hear(ctx context.Context, name string) *witness {
	if run.heard[name] == nil {
		leg, readErr := run.leg(ctx, name)
		run.heard[name] = &witness{leg: leg, failure: readErr}
	}

	return run.heard[name]
}

func (run *returning) judge(
	ctx context.Context, held *part, left *halves.Leg,
) (doubt, failure error) {
	inside, doubt, failure := run.witnesses(ctx, held, false)
	_, reason := halves.Return(left, inside)
	if held.read.Unit == "" || left.Spare() || len(inside) >= twice {
		return run.verdict(left, reason, doubt, failure)
	}
	inside, doubt, failure = run.witnesses(ctx, held, true)
	_, reason = halves.Return(left, inside)
	if reason == nil && !slices.Equal(run.read[held.array], run.machine.inUse(held.array)) {
		return errPending, nil
	}

	return run.verdict(left, reason, doubt, failure)
}

func (run *returning) keeps(name string) {
	if before := run.machine.aside[name]; before != "" {
		run.aside[name] = before
	}
}

func (run *returning) leg(ctx context.Context, name string) (*halves.Leg, error) {
	node, readErr := run.machine.node(name)
	if readErr != nil {
		return nil, readErr
	}
	content, readErr := run.answer(ctx, copying, "if="+node, "bs=4096", "skip=1", "count=1",
		direct, quietly)
	if readErr != nil {
		return nil, readErr
	}

	return halves.Read([]byte(content))
}

func (run *returning) list(ctx context.Context) error {
	if maps.Equal(run.aside, run.machine.aside) {
		return nil
	}
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(run.aside)) {
		lines = append(lines, name+" "+run.aside[name]+"\n")
	}
	_, writeErr := run.Run(ctx, strings.Join(lines, ""), tee, "/"+asideFile)

	return writeErr
}

func (run *returning) mark(ctx context.Context, layout *Layout) error {
	machine, set := run.machine, layout.Sets[system]
	machine.recall(layout, run.Now())
	apart := maps.Clone(machine.begun.apart)
	whole := machine.value(path.Join(arrays, set.Array, "md"), degraded) == "0"
	for _, held := range slices.Concat(set.Members, set.Spares) {
		each := machine.parted(&set, &held)
		switch {
		case !each.used.last.IsZero():
			apart[held.Disk] = each
		case whole && broken(machine.value(machine.entry(set.Array, held.Name), role)) == "":
			delete(apart, held.Disk)
		default:
		}
	}
	if unread := machine.begun.unread; unread != nil && len(apart) > 0 {
		return unread
	} else if unread == nil && maps.Equal(apart, machine.begun.apart) {
		return nil
	}

	return run.save(ctx, layout.Apart, lined(apart))
}

func lined(apart map[string]parting) string {
	lines := make([]string, 0, len(apart))
	for _, device := range slices.Sorted(maps.Keys(apart)) {
		each := apart[device]
		lines = append(lines, fmt.Sprintln(device, each.used.last.Unix(), each.used.count,
			each.left.last.Unix(), each.left.count))
	}

	return strings.Join(lines, "")
}

func (run *returning) signs(
	ctx context.Context, held *part, said map[string]string,
) (doubt, failure error) {
	places := strings.Fields(said["Array State"] + " .")[0]
	if strings.Trim(places, present) != "" || strconv.Itoa(len(places)) != said["Raid Devices"] {
		return errShort, nil
	}
	if said["Internal Bitmap"] == "" {
		return errUnclear, nil
	}
	said, failure = run.examine(ctx, run.machine, held.Name, mdadm, "--examine-bitmap")
	if failure != nil {
		return nil, failure
	}
	var bits, dirty int
	_, scanErr := fmt.Sscanf(said["Bitmap"], dirtied, &bits, &dirty)
	switch {
	case scanErr != nil, bits == 0:
		return errUnclear, nil
	case dirty != bits:
		return errHeld, nil
	default:
		return nil, nil
	}
}

func (run *returning) tried(ctx context.Context, legs []*part) bool {
	var heard map[string]answer
	back := true
	for _, each := range legs {
		if !run.machine.stray(each) || !run.machine.runs(each.array) ||
			(run.read != nil && each.read.Unit == "") {
			continue
		}
		if heard == nil {
			heard = run.ask(ctx, legs)
		}
		if failure := run.back(ctx, each, heard[each.Name], legs); failure != nil {
			run.Say(failure)
			back = false
		}
	}

	return back
}

func (run *returning) verdict(
	left *halves.Leg, reason, doubt, failure error,
) (verdict, unread error) {
	switch {
	case reason == nil:
		if failure != nil {
			run.Say(failure)
		}

		return nil, nil
	case failure != nil:
		return nil, failure
	case doubt != nil:
		return doubt, nil
	case errors.Is(reason, halves.ErrApart) && !left.Spare():
		return errWrote, nil
	case errors.Is(reason, halves.ErrApart):
		return errUnproven, nil
	default:
		return errNoWhole, nil
	}
}

// weighs holds back a disk that could come back, while a copy of the data waits for an answer.
func (run *returning) weighs(
	ctx context.Context, held *part, said map[string]string,
) (doubt, failure error) {
	doubt, failure = run.doubt(ctx, held, said)
	if run.waits && failure == nil && (doubt == nil || errors.Is(doubt, errPending)) {
		return errAsked, nil
	}

	return doubt, failure
}

func (run *returning) witnesses(
	ctx context.Context, held *part, read bool,
) (inside []*halves.Leg, doubt, failure error) {
	for _, peer := range slices.Concat(held.peers, held.spares) {
		entry := run.machine.entry(held.array, peer.Name)
		if !run.machine.serves(held.array, peer.Name) {
			continue
		}
		said := run.hear(ctx, peer.Name)
		switch {
		case !run.machine.serves(held.array, peer.Name):
		case said.failure != nil:
			failure = errors.Join(failure, used(peer.Name, said.failure))
		case run.machine.value(entry, badBlocks) == "":
			inside = append(inside, said.leg)
		case read:
			inside = append(inside, said.leg.Forgiven())
		default:
			doubt = used(peer.Name, errUnwritten)
		}
	}

	return inside, doubt, failure
}

func (host *Host) examine(
	ctx context.Context, machine *server, name string, words ...string,
) (map[string]string, error) {
	leg, movedErr := machine.node(name)
	if movedErr != nil {
		return nil, movedErr
	}
	printed, readErr := host.answer(ctx, append(words, leg)...)
	said := make(map[string]string)
	for line := range strings.Lines(printed) {
		key, value, _ := strings.Cut(line, " : ")
		said[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	return said, readErr
}

func (host *Host) answer(ctx context.Context, words ...string) (string, error) {
	ctx, end := context.WithCancel(ctx)
	defer end()
	var printed string
	given := make(chan error, 1)
	go func() {
		text, readErr := host.Read(ctx, "", words...)
		printed = text
		given <- readErr
	}()
	select {
	case readErr := <-given:
		return printed, readErr
	case <-time.After(answers):
		return "", errSilent
	}
}

func (machine *server) runs(array string) bool {
	return machine.value(path.Join(arrays, array, "md"), degraded) != ""
}

func used(name string, reason error) error {
	return fmt.Errorf("%s, in use: %w", name, reason)
}

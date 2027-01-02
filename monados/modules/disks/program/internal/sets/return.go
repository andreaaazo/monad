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
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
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
	rejoin    = ". First connect each disk that monad-disks status calls missing, "
	rescue    = ". It may be the only copy of the last writes, so leave it"
	seating   = 5 * time.Second
	then      = "; then do what it says"
	twice     = 2
	unopen    = then + " of each one not open"
	waiting   = ", with no place yet: md gives it one, and copies it, when it ends its other work"
)

var (
	errAsked = errors.New("no disk comes back before look --write has its answer")
	errHeld  = errors.New("it had a place, so it may hold part of a cut copy")
	errLater = errors.New("a newer monadOS wrote down the replace that brings it in: " +
		"monad-disks status says what to do")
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

type leaving struct {
	name, said, after string
}

type returning struct {
	*Host

	machine  *server
	aside    map[string]string
	heard    map[string]*witness
	read     map[string][]string
	listed   map[string]string
	rolls    map[string]*roll
	later    string
	late     []string
	left     []leaving
	mute     []string
	held     []string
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
// on it was cut: md copies all of it when it takes a place. One that had a place, or that a cut
// caught as it took one, waits for ReadDisks, which this starts, unless two disks in use are whole;
// and ReadDisks waits for one that md gives no place yet, and opens the data that waited for one
// that has it. Any other disk that is out stays as it is, and those that may hold writes of their
// own are listed for who asks how the sets are. None comes back while a copy of the data waits for
// an answer, nor when that does not read.
func (host *Host) ReturnDisks(ctx context.Context, layout *Layout) error {
	leftErr := host.leaves(ctx, layout)
	run := host.returning(ctx, layout, nil)
	run.waits = host.waits(layout) != nil
	markErr := run.mark(ctx, layout)
	rollErr := run.enrolled(ctx)
	stayed := run.every(ctx, layout, markErr == nil)
	for _, held := range run.old {
		host.Say(held.Name, " comes back to ", held.array, " once ", held.read.Unit, " has read "+
			"what the disks in use hold: ", measured, ", and sudo journalctl --unit=",
			held.read.Unit, " says how it goes")
	}
	waits := slices.Concat(run.old, run.unplaced)
	if len(waits) > 0 && waits[0].read.Unit != "" {
		_, startErr := host.Run(ctx, "", systemctl, start, behind, waits[0].read.Unit)
		stayed = errors.Join(stayed, startErr)
	}
	listErr := run.list(ctx)
	for place := range layout.Disks {
		run.shut(layout.parts(&layout.Disks[place]))
	}

	return errors.Join(markErr, rollErr, stayed, run.machine.failure, leftErr, listErr)
}

func (host *Host) returning(
	ctx context.Context, layout *Layout, read map[string][]string,
) *returning {
	machine := look(host.Files, host.Namer)
	machine.asked = look(host.Files, host.Namer).waiting(layout)
	host.lays(ctx, machine, layout)
	machine.judges = true
	machine.renewed = machine.replacing(layout)
	machine.recall(layout, host.Now())
	later := ""
	if kept := machine.takeover(layout); kept != nil && errors.Is(kept.void, errNewer) {
		later = kept.New
	}

	return &returning{
		Host: host, machine: machine, aside: make(map[string]string),
		heard: make(map[string]*witness), held: nil, listed: nil, late: nil, later: later,
		left: nil,
		mute: nil, old: nil, rolls: nil, unplaced: nil, read: read, waits: false,
	}
}

// ask gives one time to all of the legs, whatever their disks: each is asked at once. The names are
// read before, as the machine is not to be read by two at a time.
func (run *returning) ask(ctx context.Context, legs []*part) map[string]answer {
	given, asked := make([]answer, len(legs)), sync.WaitGroup{}
	for place, each := range legs {
		if each.array == "" {
			continue
		}
		leg, movedErr := run.machine.node(each.Name)
		if movedErr != nil {
			given[place].failure = movedErr

			continue
		}
		asked.Go(func() {
			said, failure := run.fields(ctx, "monad-disk-answers", leg)
			given[place] = answer{said: said, failure: failure}
		})
	}
	asked.Wait()
	heard := make(map[string]answer)
	for place, each := range legs {
		heard[each.Name] = given[place]
		if run.hush(each.Disk, given[place].failure) {
			run.mute = append(run.mute, each.Disk)
		}
	}

	return heard
}

// awaitsRead says that the disks in use now are not those that were read whole.
func (run *returning) awaitsRead(array string) bool {
	return !slices.Equal(run.read[array], run.machine.inUse(array))
}

func (run *returning) back(
	ctx context.Context, held *part, heard answer, legs []*part,
) error {
	doubt, readErr := run.weighs(ctx, held, heard)
	stays, ways := held.Name+" stays out of "+held.array+", as it is: ", run.ways(legs)
	switch {
	case run.blank(held, readErr):
		run.Say(held.Name, " is new to ", held.array, ofReplace)
	case readErr != nil:
		run.keeps(held.Name)

		return fmt.Errorf("%s%w", stays, readErr)
	case doubt == nil:
		return run.enter(ctx, held)
	case errors.Is(doubt, errPending):
		run.old = append(run.old, held)
	case errors.Is(doubt, errNoWhole), errors.Is(doubt, errUnwritten), errors.Is(doubt, errAsked),
		errors.Is(doubt, errLater):
		run.Say(stays, doubt)
	case errors.Is(doubt, errWrote):
		run.aside[held.Name] = "last written " + heard.said[written]
		run.leave(held, stays+doubt.Error(), then)
	case !run.machine.exists(strings.TrimPrefix(mapped, "/") + held.Name):
		run.leave(held, stays+doubt.Error(), ways+nameless)
	default:
		run.leave(held, stays+doubt.Error(), ways+last+held.byHand())
	}

	return nil
}

// blank says that a leg that shows no superblock is of the new disk of a replace, which did not add
// it to its array yet: it gives an answer, and its head reads.
func (run *returning) blank(held *part, readErr error) bool {
	return !errors.Is(readErr, errSilent) && held.Disk == run.machine.renewed &&
		run.machine.claims(held) == "" && run.machine.failure == nil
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
	ctx context.Context, held *part, heard answer,
) (doubt, failure error) {
	left, failure := run.leg(ctx, held.Name)
	switch {
	case errors.Is(failure, halves.ErrErased) && run.entering(ctx, held):
		return run.readFirst(held.array), nil
	case failure != nil:
		run.hush(held.Disk, failure)

		return nil, failure
	case heard.failure != nil:
		return nil, heard.failure
	default:
	}
	doubt, failure = run.judge(ctx, held, left)
	if failure != nil || !left.Spare() || doubt != nil && !errors.Is(doubt, errPending) {
		return doubt, failure
	}
	sign, failure := run.signs(ctx, held, left, heard.said)

	return cmp.Or(sign, doubt), failure
}

// doubted gives the legs of each disk to ask: one with a leg out of its array, or one that gave no
// answer at the start.
func (run *returning) doubted(layout *Layout) [][]*part {
	var disks [][]*part
	for place := range layout.Disks {
		legs := layout.parts(&layout.Disks[place])
		if len(run.strays(legs)) > 0 || run.unasked(legs) {
			disks = append(disks, legs)
		}
	}

	return disks
}

func (run *returning) enter(ctx context.Context, held *part) error {
	if held.read.Unit != "" {
		if _, dropErr := run.Run(ctx, "", remove, force, held.read.Result); dropErr != nil {
			return dropErr
		}
	}
	if noteErr := run.meets(ctx, run.machine.layout, held); noteErr != nil {
		return noteErr
	}
	addErr := run.add(ctx, run.machine, held)
	if now := run.rolls[held.array]; now != nil {
		run.rolls[held.array] = now.without(held.Name)
	}
	if addErr != nil || held.spare {
		return addErr
	}

	return errors.Join(run.seats(ctx, held), run.asksBack(ctx, held))
}

// entering says that an add was giving a leg to its array when the power went. It was proven to
// hold no write of its own before that add, and md wrote none on one whose superblock mdadm had
// just erased: only the last good copy of a block may still be there, so the read goes first.
func (run *returning) entering(ctx context.Context, held *part) bool {
	run.calls(ctx)
	now := run.rolls[held.array]

	return held.read.Unit != "" && now != nil && slices.Contains(now.enters, held.Name)
}

func (run *returning) every(ctx context.Context, layout *Layout, marked bool) error {
	disks, stayed := run.doubted(layout), error(nil)
	heard := run.ask(ctx, slices.Concat(disks...))
	forgetErr := run.outgrows(ctx, layout, heard)
	run.wakes(disks)
	for _, legs := range disks {
		if !run.tried(ctx, legs, heard) {
			stayed = errStayed
		}
	}
	run.listed, run.machine.aside = run.machine.aside, run.aside
	run.machine.recall(layout, run.Now())
	run.machine.begun.lost = run.machine.begun.lost && !marked
	run.machine.aside = make(map[string]string)
	for _, each := range run.left {
		run.machine.aside[each.name] = each.said
	}
	for _, name := range run.held {
		run.machine.aside[name] = errAsked.Error()
	}
	for _, each := range run.left {
		run.Say(each.said, run.rescue(each.after))
	}

	return errors.Join(forgetErr, stayed)
}

func (run *returning) hear(ctx context.Context, name string) *witness {
	if run.heard[name] == nil {
		leg, readErr := run.leg(ctx, name)
		run.heard[name] = &witness{leg: leg, failure: readErr}
	}

	return run.heard[name]
}

// hush says whether a read of a disk gave no answer, and notes it: no other leg of it comes back.
func (run *returning) hush(device string, failure error) bool {
	silent := errors.Is(failure, errSilent)
	if silent {
		run.machine.silent[device] = leftOut
	}

	return silent
}

func (run *returning) judge(
	ctx context.Context, held *part, left *halves.Leg,
) (doubt, failure error) {
	run.calls(ctx)
	inside, doubt, failure := run.witnesses(ctx, held, false)
	_, reason := halves.Return(left, inside, run.rolls[held.array].proves(left))
	if held.read.Unit == "" || len(inside) >= twice || left.Spare() && reason == nil {
		return run.verdict(left, reason, doubt, failure)
	}
	inside, doubt, failure = run.witnesses(ctx, held, true)
	_, reason = halves.Return(left, inside, run.rolls[held.array].proves(left))
	if reason == nil && run.awaitsRead(held.array) {
		return errPending, nil
	}

	return run.verdict(left, reason, doubt, failure)
}

func (run *returning) keeps(name string) {
	if before := run.machine.aside[name]; before != "" {
		run.aside[name] = before
	}
}

func (run *returning) leave(held *part, said, after string) {
	run.left = append(run.left, leaving{name: held.Name, said: said, after: after})
}

func (run *returning) leg(ctx context.Context, name string) (*halves.Leg, error) {
	node, readErr := run.machine.node(name)
	if readErr != nil {
		return nil, readErr
	}

	return run.superblock(ctx, node)
}

func (run *returning) list(ctx context.Context) error {
	if maps.Equal(run.aside, run.listed) {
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

// marked says whether the bitmap of a spare is as mdadm writes it: md writes its own once the spare
// has a place.
func (run *returning) marked(ctx context.Context, held *part) (doubt, failure error) {
	said, failure := run.examine(ctx, run.machine, held.Name, mdadm, "--examine-bitmap")
	if failure != nil {
		run.hush(held.Disk, failure)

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

// readFirst holds a disk back until all that the disks in use hold was read, unless two are whole:
// then md takes a block that does not read from the other.
func (run *returning) readFirst(array string) error {
	if len(run.machine.unmarked(array)) < twice && run.awaitsRead(array) {
		return errPending
	}

	return nil
}

func (run *returning) rescue(after string) string {
	if run.machine.update() != "" {
		return rescue + ", and " + run.machine.ends("")
	}

	after = "and restart" + run.machine.until("") + after
	if !run.machine.settled(true) {
		return rescue + rejoin + "then " + meanwhile + after
	}

	return rescue + rejoin + after
}

func (run *returning) seats(ctx context.Context, held *part) error {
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

// signs says whether a copy on a spare may have been cut. One that a disk in use vouches for holds
// no write of its own, only maybe the last good copy of a block: it waits for the read as an old
// disk does, and comes back at once beside two whole disks. So does one cut before its place, when
// a disk that vouches for it has blocks that it could not write.
func (run *returning) signs(
	ctx context.Context, held *part, left *halves.Leg, said map[string]string,
) (doubt, failure error) {
	lacks, known := gaps(said), run.vouched(held, left)
	if lacks && !known {
		return errShort, nil
	}
	doubt, failure = run.traces(ctx, held, said)
	if failure != nil || !known || held.read.Unit == "" {
		return doubt, failure
	}
	sound, whole := run.machine.unmarked(held.array), run.machine.inUse(held.array)
	if doubt != nil || lacks && len(sound) < len(whole) {
		return run.readFirst(held.array), nil
	}

	return nil, nil
}

func (run *returning) strays(legs []*part) []*part {
	return slices.DeleteFunc(slices.Clone(legs), func(each *part) bool {
		return !run.machine.stray(each) || !run.machine.runs(each.array) ||
			(run.read != nil && each.read.Unit == "")
	})
}

// traces says whether the bitmap of a spare shows a copy on it. One that was cut before mdadm wrote
// its bitmap shows none.
func (run *returning) traces(
	ctx context.Context, held *part, said map[string]string,
) (doubt, failure error) {
	if said["Internal Bitmap"] == "" {
		return errUnclear, nil
	}

	return run.marked(ctx, held)
}

// tried keeps a disk out whole when one of its legs is silent, or when it went silent since.
func (run *returning) tried(
	ctx context.Context, legs []*part, heard map[string]answer,
) bool {
	out, device := run.strays(legs), legs[0].Disk
	if run.machine.silent[device] != "" && len(out) == 0 {
		run.Say(device, ": ", errSilent)

		return false
	}
	back := true
	for _, each := range out {
		said := heard[each.Name]
		if run.machine.silent[device] != "" {
			said = answer{said: nil, failure: errSilent}
		}
		if failure := run.back(ctx, each, said, legs); failure != nil {
			run.Say(failure)
			back = false
		}
	}

	return back
}

func (run *returning) unasked(legs []*part) bool {
	open := slices.ContainsFunc(legs, func(each *part) bool {
		return each.array != "" && run.machine.opened[each.Name] != ""
	})

	return open && run.read == nil && slices.ContainsFunc(legs, func(each *part) bool {
		return run.machine.silent[each.Disk] != "" && run.machine.unopened(each.member)
	})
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

// vouched says that a disk in use proves that a spare has no write of its own, whatever places it
// lists. One with blocks that it could not write does so only where a read can show that they hold
// nothing.
func (run *returning) vouched(held *part, left *halves.Leg) bool {
	return slices.ContainsFunc(slices.Concat(held.peers, held.spares), func(peer member) bool {
		said, entry := run.heard[peer.Name], run.machine.entry(held.array, peer.Name)
		if said == nil || said.failure != nil || !run.machine.serves(held.array, peer.Name) {
			return false
		}
		if held.read.Unit != "" {
			return said.leg.Forgiven().Vouches(left)
		}

		return run.machine.value(entry, badBlocks) == "" && said.leg.Vouches(left)
	})
}

// wakes notes each disk that gave no answer at the start, and gives one now.
func (run *returning) wakes(disks [][]*part) {
	for _, legs := range disks {
		device := legs[0].Disk
		if run.machine.silent[device] != "" && !slices.Contains(run.mute, device) {
			run.late = append(run.late, device)
			delete(run.machine.silent, device)
		}
	}
}

// ways offers a new disk only for one that no other array uses, and never while a copy waits, as
// replace then refuses.
func (run *returning) ways(legs []*part) string {
	if len(legs) == 1 && !run.waits {
		return unopen + renew
	}

	return unopen
}

// weighs holds back a disk that could come back, while a copy of the data waits for an answer, and
// the one that the replace of a newer version brings in. One that was entering is read even when
// mdadm finds no superblock on it.
func (run *returning) weighs(
	ctx context.Context, held *part, heard answer,
) (doubt, failure error) {
	if heard.failure != nil &&
		(errors.Is(heard.failure, errSilent) || !run.entering(ctx, held)) {
		return nil, heard.failure
	}
	doubt, failure = run.doubt(ctx, held, heard)
	switch enters := doubt == nil || errors.Is(doubt, errPending); {
	case failure != nil, errors.Is(doubt, errWrote):
		return doubt, failure
	case enters && run.waits:
		run.held = append(run.held, held.Name)

		return errAsked, nil
	case run.later == held.Disk:
		return errLater, nil
	default:
		return doubt, nil
	}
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
			run.hush(peer.Disk, said.failure)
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

	return host.fields(ctx, append(words, leg)...)
}

func (host *Host) fields(ctx context.Context, words ...string) (map[string]string, error) {
	printed, readErr := host.answer(ctx, words...)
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

// gaps says that a superblock lists a place of its array with no disk in it, or not each place.
func gaps(said map[string]string) bool {
	places := strings.Fields(said["Array State"] + " .")[0]

	return strings.Trim(places, present) != "" ||
		strconv.Itoa(len(places)) != said["Raid Devices"]
}

func used(name string, reason error) error {
	return fmt.Errorf("%s, in use: %w", name, reason)
}

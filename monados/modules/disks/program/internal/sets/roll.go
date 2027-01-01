// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	entering  = "enters"
	entry     = "dev-"
	lastWhole = "since"
	twoBlocks = "count=2"
	unproven  = ": a disk that is only old may stay out of "
)

var errNameless = errors.New("the kernel gives it no name")

// roll names the legs that an array has, and those that an add was giving it, which are not in yet.
type roll struct {
	enters  []string
	shared  writes
	names   []halves.Identity
	since   uint64
	reduced bool
}

type inmate struct {
	*witness

	array, name string
}

// enrolls writes the roll of an array, the identities of the legs that it has, around the add of
// one: first without the others that are out, whose number md may then give to another, last with
// the new one. Until then it names the one that enters as it did before, or an add that fails would
// leave it with no proof: the add draws another identity. A cut between the two leaves a leg in use
// that the roll lacks, or one whose superblock mdadm erased: so the first also says which enters.
func (host *Host) enrolls(
	ctx context.Context, machine *server, held *part, add func() error,
) error {
	if held.roll == "" {
		return add()
	}
	inside := slices.DeleteFunc(host.inmates(ctx, machine, held.array), func(each inmate) bool {
		return each.name == held.Name
	})
	node, readErr := machine.node(held.Name)
	if readErr != nil {
		return readErr
	}
	before, first := parsed(machine.value("", held.roll[1:])), drawn(inside)
	first.since, first.shared, first.reduced = before.since, before.shared, before.reduced
	first.enters = append(before.without(held.Name).waiting(inside), held.Name)
	old, blank := host.superblock(ctx, node)
	if blank == nil && slices.Contains(before.names, old.Identity()) {
		first.names = append(first.names, old.Identity())
	}
	if listErr := host.save(ctx, held.roll, first.spelled()); listErr != nil {
		return listErr
	}
	if addErr := add(); addErr != nil {
		return addErr
	}
	fresh, readErr := host.superblock(ctx, node)
	if readErr != nil {
		return readErr
	}
	entered := &witness{leg: fresh, failure: nil}
	inside = append(inside, inmate{witness: entered, array: held.array, name: held.Name})
	machine.answered[path.Base(node)] = entered
	last := drawn(inside)
	last.enters = before.waiting(inside)

	return host.save(ctx, held.roll, last.spelled())
}

// inmates asks all at once, and once in a run, each leg that the arrays have now. The names are
// read before, as the machine is not to be read by two at a time.
func (host *Host) inmates(ctx context.Context, machine *server, names ...string) []inmate {
	var found []inmate
	asked := sync.WaitGroup{}
	for _, array := range names {
		for _, node := range machine.seated(array) {
			said := inmate{
				array: array, name: machine.called(node, named), witness: machine.answered[node],
			}
			switch {
			case said.witness != nil:
			case said.name == "":
				said.name, said.witness = node, &witness{leg: nil, failure: errNameless}
			default:
				said.witness = &witness{leg: nil, failure: nil}
				asked.Go(func() { said.leg, said.failure = host.superblock(ctx, "/dev/"+node) })
			}
			machine.answered[node] = said.witness
			found = append(found, said)
		}
	}
	asked.Wait()

	return found
}

func (host *Host) superblock(ctx context.Context, node string) (*halves.Leg, error) {
	content, readErr := host.answer(ctx, copying, "if="+node, "bs=4096", "skip=1", twoBlocks,
		direct, quietly)
	if readErr != nil {
		return nil, readErr
	}

	return halves.Read([]byte(content))
}

// calls reads once each leg that the arrays have now, and gives the roll of each array: none when a
// leg does not read, as it may have the number of a disk that is out. The roll of a whole array
// starts again from the legs that it has. So does one that lacks a leg, or whose array was whole
// since a start that found it reduced: a person, or an older version, added a leg that it never
// had.
func (run *returning) calls(ctx context.Context) {
	if run.rolls != nil {
		return
	}
	run.rolls = make(map[string]*roll)
	found := run.inmates(ctx, run.machine, slices.Sorted(maps.Keys(run.kept()))...)
	for array, text := range run.kept() {
		if now := run.machine.renews(array, parsed(text), found); now.names != nil {
			run.rolls[array] = now
		}
	}
	for _, each := range found {
		run.heard[each.name] = each.witness
		if each.failure != nil {
			run.Say(used(each.name, each.failure), unproven, each.array)
		}
	}
}

// enrolled writes each roll that starts again.
func (run *returning) enrolled(ctx context.Context) error {
	run.calls(ctx)
	failure := error(nil)
	for _, name := range slices.Sorted(maps.Keys(run.machine.layout.Sets)) {
		set := run.machine.layout.Sets[name]
		now, known := run.rolls[set.Array]
		if known && now.spelled() != run.kept()[set.Array] {
			failure = errors.Join(failure, run.save(ctx, set.Roll, now.spelled()))
		}
	}

	return failure
}

// kept gives what the roll of each array that runs says.
func (run *returning) kept() map[string]string {
	kept := make(map[string]string)
	for name := range run.machine.layout.Sets {
		set := run.machine.layout.Sets[name]
		if set.Roll != "" && run.machine.runs(set.Array) {
			content, unread := fs.ReadFile(run.machine.files, strings.TrimPrefix(set.Roll, "/"))
			run.machine.found(unread)
			kept[set.Array] = string(content)
		}
	}

	return kept
}

// renews gives the roll of an array by the legs that it has now, and none when one does not read.
func (machine *server) renews(array string, before *roll, found []inmate) *roll {
	inside := slices.DeleteFunc(slices.Clone(found), func(each inmate) bool {
		return each.array != array
	})
	now := drawn(inside)
	if len(now.names) < len(inside) {
		return &roll{enters: nil, names: nil, since: 0, shared: writes{}, reduced: false}
	}
	now.enters = before.waiting(inside)
	if machine.value(path.Join(arrays, array, "md"), degraded) == "0" {
		return now
	}
	now.since, now.reduced = moment(inside), true
	shared, sure := before.shared, true
	if !before.reduced {
		shared, sure = machine.parting(inside, now.since)
	}
	if sure && before.holds(now) {
		now.names, now.shared = before.names, shared
	}

	return now
}

// parting gives the last write that the legs in use may share with one that left, by what they said
// before this start: none when their array went on past its last whole moment, which is then as it
// was. When it did not, either all was stopped whole, or a cut left the bitmap behind, and md gave
// that moment to the count of this start: only a leg that was in that very write is merely old.
func (machine *server) parting(
	inside []inmate, last uint64,
) (shared writes, sure bool) {
	for _, each := range inside {
		if !machine.serves(each.array, each.name) {
			continue
		}
		ran := machine.begun.ran[each.name].writes
		switch {
		case last < ran.count:
		case ran.last.IsZero(), !shared.last.IsZero() && shared != ran:
			return writes{}, false
		default:
			shared = ran
		}
	}

	return shared, true
}

// seated gives the device of each leg that an array has, but a faulty one.
func (machine *server) seated(array string) []string {
	var nodes []string
	folder := path.Join(arrays, array, "md")
	for _, each := range machine.children(folder) {
		node, leg := strings.CutPrefix(each.Name(), entry)
		if leg && broken(machine.value(path.Join(folder, each.Name()), role)) == "" {
			nodes = append(nodes, node)
		}
	}

	return nodes
}

// holds says that a roll of before still names whoever was with the legs that the array has now.
func (kept *roll) holds(now *roll) bool {
	lacks := slices.ContainsFunc(now.names, func(each halves.Identity) bool {
		return !slices.Contains(kept.names, each)
	})

	return !lacks && (!kept.reduced || kept.since == now.since)
}

// proves gives the legs that the roll names, for one that is out: none when that one was not in the
// last write that those in use may share with it.
func (kept *roll) proves(left *halves.Leg) []halves.Identity {
	if kept == nil || !kept.shared.last.IsZero() &&
		!left.Alongside(kept.shared.last.Unix(), kept.shared.count) {
		return nil
	}

	return kept.names
}

func (kept *roll) spelled() string {
	lines := make([]string, 0, len(kept.names))
	for _, each := range kept.names {
		lines = append(lines, hex.EncodeToString(each[:])+"\n")
	}
	slices.Sort(lines)
	if kept.reduced {
		line := []any{lastWhole, kept.since}
		if !kept.shared.last.IsZero() {
			line = append(line, kept.shared.last.Unix(), kept.shared.count)
		}
		lines = append(lines, fmt.Sprintln(line...))
	}
	for _, name := range slices.Sorted(slices.Values(kept.enters)) {
		lines = append(lines, fmt.Sprintln(entering, name))
	}

	return strings.Join(lines, "")
}

// waiting gives the legs that were entering and that the array does not have yet.
func (kept *roll) waiting(inside []inmate) []string {
	return slices.DeleteFunc(slices.Clone(kept.enters), func(name string) bool {
		return slices.ContainsFunc(inside, func(each inmate) bool { return each.name == name })
	})
}

// without gives what the roll still says once a leg entered: who else was entering, and no more who
// the array had, as md may have given one of their numbers to that leg.
func (kept *roll) without(name string) *roll {
	return &roll{
		enters: slices.DeleteFunc(slices.Clone(kept.enters), func(other string) bool {
			return other == name
		}), names: nil, since: 0, shared: writes{}, reduced: false,
	}
}

func drawn(inside []inmate) *roll {
	now := &roll{enters: nil, names: nil, since: 0, shared: writes{}, reduced: false}
	for _, each := range inside {
		if each.failure == nil {
			now.names = append(now.names, each.leg.Identity())
		}
	}

	return now
}

func moment(inside []inmate) uint64 {
	last := uint64(0)
	for _, each := range inside {
		last = max(last, each.leg.Moment())
	}

	return last
}

func parsed(text string) *roll {
	kept := &roll{enters: nil, names: nil, since: 0, shared: writes{}, reduced: false}
	for line := range strings.Lines(text) {
		words := strings.Fields(line)
		each, unclear := hex.DecodeString(strings.Join(words, " "))
		switch {
		case len(words) > 1 && words[0] == lastWhole:
			kept.since, kept.shared = lastOf(words[1:])
			kept.reduced = true
		case len(words) == twice && words[0] == entering:
			kept.enters = append(kept.enters, words[1])
		case unclear == nil && len(each) == len(halves.Identity{}):
			kept.names = append(kept.names, halves.Identity(each))
		default:
		}
	}

	return kept
}

// lastOf reads the line of a reduced start. One that is not clear agrees with no other.
func lastOf(words []string) (since uint64, shared writes) {
	var second int64
	_, unclear := fmt.Sscan(strings.Join(words, " "), &since, &second, &shared.count)
	if unclear == nil {
		shared.last = time.Unix(second, 0)

		return since, shared
	}
	if _, unclear = fmt.Sscan(words[0], &since); unclear != nil || len(words) > 1 {
		since = math.MaxUint64
	}

	return since, writes{}
}

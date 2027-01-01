// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

// stranger is who signed with a key that no device had.
const stranger = "a key of no device"

const letIn = " (let in by "

// past is what the changes since a state made of the files of devices/. Whose each is, its graph
// and its signature say, by the names that the keys had in that state: one that a thief wrote since
// then names nobody.
type past struct {
	// Who had each key in the state, and which changes gave each other key to a device since.
	known map[string][]string
	gave  map[string][]string
	// Each change since, with the ones before it, who signed it, and what it quotes.
	parents map[string][]string
	signs   map[string]string
	quotes  history.Quotes
	// The object of each file of a device, in each of them and in the states that they began from,
	// and the device that it says.
	held    map[string]map[string]string
	devices map[string]*device.Device
	next    string
	// This machine, and its key.
	host string
	own  string
	// They are more than a look reads, or the devices of a person make in a day.
	isCrowd bool
}

// hands is who did something: how each is told, and all those that it may be of, with this machine
// and without.
type hands struct{ by, named, others map[string]bool }

// pastOf reads it, from a state to a change.
func (look *Look) pastOf(ctx context.Context, from, next string) (*past, error) {
	past := &past{
		devices: make(map[string]*device.Device),
		gave:    make(map[string][]string),
		held:    make(map[string]map[string]string),
		known:   make(map[string][]string),
		next:    next,
		host:    look.Host,
		own:     rights.Fingerprint(look.Own.Signs),
		parents: make(map[string][]string),
	}
	walk, err := look.History.Walk(ctx, next, "^"+from)
	if err != nil {
		return nil, err
	}
	if past.isCrowd = len(walk) > look.Limits.Told; past.isCrowd {
		return past, look.starts(ctx, past, from, []string{from, next})
	}
	changes := make([]string, len(walk))
	for at, line := range walk {
		changes[at], past.parents[line[0]] = line[0], line[1:]
	}
	if past.signs, err = look.History.Signs(ctx, changes); err != nil {
		return nil, err
	}
	err = look.starts(ctx, past, from, past.before(changes, from))
	if err != nil {
		return nil, err
	}

	return past, look.changesOf(ctx, past, from, changes)
}

// changesOf reads what each change since the state wrote.
func (look *Look) changesOf(ctx context.Context, past *past, from string, changes []string) error {
	written, quotes, err := look.History.Written(ctx, device.Folder, past.next, "^"+from)
	if err != nil {
		return err
	}
	past.quotes = quotes
	for _, change := range changes {
		before := make(map[string]string)
		if len(past.parents[change]) > 0 {
			before = past.held[past.parents[change][0]]
		}
		past.held[change] = after(before, written[change])
	}
	err = look.devicesOf(ctx, past)
	if err != nil {
		return err
	}
	for _, change := range changes {
		for file := range written[change] {
			past.gives(change, file)
		}
	}

	return nil
}

// devicesOf reads the device of each object that was not read yet.
func (look *Look) devicesOf(ctx context.Context, past *past) error {
	files := make(map[string]string)
	for _, held := range past.held {
		for file, object := range held {
			if past.devices[object] == nil {
				files[object] = file
			}
		}
	}
	contents, err := look.History.Blobs(ctx, slices.Sorted(maps.Keys(files)))
	for object, file := range files {
		past.devices[object] = read(file, contents[object])
	}

	return err
}

// starts reads some states, and who had each key in the first.
func (look *Look) starts(ctx context.Context, past *past, from string, states []string) error {
	var err error
	for _, state := range states {
		past.held[state], err = look.History.Under(ctx, state, device.Folder)
		if err != nil {
			return err
		}
	}
	err = look.devicesOf(ctx, past)
	for file := range past.held[from] {
		if key := past.key(from, file); key != "" {
			past.known[key] = append(past.known[key], device.Name(file))
		}
	}

	return err
}

// mayBe says whether a device did it itself, as far as anybody knows.
func (hands *hands) mayBe(name string) bool { return hands.named[name] || hands.named[stranger] }

// adds is one of those who did something. Who is in the folder no more cannot be put out of it, and
// this machine is no other.
func (past *past) adds(who *hands, told string, names []string) {
	who.by[told] = true
	for _, name := range names {
		who.named[name] = true
		if name != past.host && past.held[past.next][device.Place(name)] != "" {
			who.others[name] = true
		}
	}
}

// before is the states that some changes began from, with one of them.
func (past *past) before(changes []string, from string) []string {
	states := []string{from}
	for _, change := range changes {
		for _, parent := range past.parents[change] {
			if !past.isSince(parent) && !slices.Contains(states, parent) {
				states = append(states, parent)
			}
		}
	}

	return states
}

// comesAfter says whether a change has one of others before it, since the state, or is one.
func (past *past) comesAfter(change string, others []string) bool {
	seen := map[string]bool{change: true}
	for back := []string{change}; len(back) > 0; back = back[1:] {
		if slices.Contains(others, back[0]) {
			return true
		}
		for _, parent := range past.parents[back[0]] {
			if past.isSince(parent) && !seen[parent] {
				seen[parent], back = true, append(back, parent)
			}
		}
	}

	return false
}

// did is who made something of the file of a device what it is: each of the changes that made it
// so, and each join that went back to that from what came after it.
func (past *past) did(file string, says func(one *device.Device) string) *hands {
	who := &hands{
		by: make(map[string]bool), named: make(map[string]bool), others: make(map[string]bool),
	}
	if past.isCrowd {
		for _, names := range past.known {
			past.adds(who, "one of more changes than you make in a day", names)
		}

		return who
	}
	has := func(change string) string { return says(past.devices[past.held[change][file]]) }
	made, joins := past.made(past.next, has)
	for _, change := range made {
		past.tells(who, change)
	}
	for _, join := range joins {
		if past.undoes(join, has) {
			past.tells(who, join)
		}
	}

	return who
}

// givers is the devices of the state that gave a key to one since then, also by keys of the same
// kind.
func (past *past) givers(key string, seen map[string]bool) []string {
	if names := past.known[key]; len(names) > 0 || seen[key] {
		return names
	}
	seen[key] = true
	var names []string
	for _, change := range past.gave[key] {
		names = append(names, past.givers(past.signs[change], seen)...)
		if quote := past.quotes[change]; quote.Key != "" {
			names = append(names, past.givers(quote.Key, seen)...)
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
}

// gives notes that a change gave a key to a device that had it in no change before, since the
// state.
func (past *past) gives(change, file string) {
	key := past.key(change, file)
	if key != "" && !slices.ContainsFunc(past.parents[change], func(parent string) bool {
		return past.isSince(parent) && past.key(parent, file) == key
	}) {
		past.gave[key] = append(past.gave[key], change)
	}
}

// isSince says whether a change came after the state.
func (past *past) isSince(change string) bool { return past.parents[change] != nil }

// key is the one that signs for a device after a change.
func (past *past) key(change, file string) string {
	if one := past.devices[past.held[change][file]]; one != nil {
		return rights.Fingerprint(one.Signs)
	}

	return ""
}

// made is the changes that made something what a change has: back along those that have it so
// too, each that none before it since the state has. One that took it from an older state made
// it as well. With them are the joins on the way, of which one side had it otherwise.
func (past *past) made(change string, has func(change string) string) (made, joins []string) {
	seen := map[string]bool{change: true}
	for back := []string{change}; len(back) > 0; back = back[1:] {
		one := back[0]
		same := slices.DeleteFunc(slices.Clone(past.parents[one]), func(parent string) bool {
			return !past.isSince(parent) || has(parent) != has(change)
		})
		if len(same) == 0 {
			made = append(made, one)
		} else if len(same) < len(past.parents[one]) {
			joins = append(joins, one)
		}
		for _, parent := range same {
			if !seen[parent] {
				seen[parent], back = true, append(back, parent)
			}
		}
	}

	return made, joins
}

// tells adds who made a change: who signed it, and whom that quotes. Who signed it may have made
// that up, but this machine, which then did nothing itself.
func (past *past) tells(who *hands, change string) {
	key, quote := past.signs[change], past.quotes[change]
	told, names := past.who(change, key)
	if quote.Key == "" {
		past.adds(who, told, names)

		return
	}
	quoted, others := past.who(change, quote.Key)
	if key != past.own {
		quoted, others = quoted+" (as "+told+" says)", append(names, others...)
	}
	past.adds(who, quoted, others)
}

// undoes says whether a side of a join had something otherwise, after the change that made it what
// the join has.
func (past *past) undoes(join string, has func(change string) string) bool {
	made, _ := past.made(join, has)

	return slices.ContainsFunc(past.parents[join], func(side string) bool {
		return past.isSince(side) && has(side) != has(join) && past.comesAfter(side, made)
	})
}

// who is the devices that stand behind a key when a change was made, and how they are told: those
// that had it in the state, or else those that gave it to one since.
func (past *past) who(change, key string) (told string, names []string) {
	if names = past.known[key]; len(names) > 0 {
		return strings.Join(names, orElse), names
	}
	givers := past.givers(key, make(map[string]bool))
	if len(givers) == 0 {
		return stranger, []string{stranger}
	}
	had := make(map[string]bool)
	for _, one := range append(slices.Clone(past.parents[change]), change) {
		for file := range past.held[one] {
			if past.key(one, file) == key {
				had[device.Name(file)] = true
			}
		}
	}
	maps.DeleteFunc(had, func(name string, _ bool) bool { return slices.Contains(givers, name) })
	told = strings.Join(givers, orElse)
	if len(had) > 0 {
		told = strings.Join(slices.Sorted(maps.Keys(had)), orElse) + letIn + told + ")"
	}

	return told, slices.Concat(slices.Sorted(maps.Keys(had)), givers)
}

// after is the files of a change after another one: the same ones, when it wrote none.
func after(before, written map[string]string) map[string]string {
	if len(written) == 0 {
		return before
	}
	held := maps.Clone(before)
	for file, object := range written {
		if held[file] = object; object == "" {
			delete(held, file)
		}
	}

	return held
}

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

// stranger is who signed with a key that no device had then.
const stranger = "a key of no device"

// atOnce is how many files of devices are read at a time: a thief may have written many.
const atOnce = 10_000

// past is what each change of the folder made of the files of devices/, up to one of them. Whose a
// change is, its graph and its signature say: no order of a list, and no name of now.
type past struct {
	history *history.History
	quotes  history.Quotes
	parents map[string][]string
	// Each object of such a file, as the device that it says, and by the key which signs for that.
	devices map[string]*device.Device
	keys    map[string]string
	// Each name that a key had at some time.
	had map[string]map[string]bool
	// The object of each file of a device, after each change.
	held map[string]map[string]string
	own  string
}

// hands is who did something: how each is told, and all those that it may be of, with this machine
// and without.
type hands struct{ by, named, others map[string]bool }

// mayBe says whether a device did it itself, as far as anybody knows.
func (hands *hands) mayBe(name string) bool { return hands.named[name] || hands.named[stranger] }

// pastOf reads it, up to a change.
func (look *Look) pastOf(ctx context.Context, next string) (*past, error) {
	walk, err := look.History.Walk(ctx, next)
	if err != nil {
		return nil, err
	}
	written, quotes, err := look.History.Written(ctx, device.Folder, next)
	if err != nil {
		return nil, err
	}
	one := &past{
		devices: make(map[string]*device.Device), had: make(map[string]map[string]bool),
		held: make(map[string]map[string]string, len(walk)), history: look.History,
		keys: make(map[string]string), own: rights.Fingerprint(look.Own.Signs),
		parents: make(map[string][]string, len(walk)), quotes: quotes,
	}
	files := make(map[string]map[string]bool)
	for _, line := range walk {
		one.follows(line[0], line[1:], written[line[0]])
		for file, object := range written[line[0]] {
			add(files, object, file)
		}
	}
	delete(files, "")
	for part := range slices.Chunk(slices.Sorted(maps.Keys(files)), atOnce) {
		contents, readErr := look.History.Blobs(ctx, part)
		if readErr != nil {
			return nil, readErr
		}
		for _, object := range part {
			one.reads(object, files[object], contents[object])
		}
	}

	return one, nil
}

// did is who made something of the file of a device what it is, in the changes that one state
// does not hold: each whose change has it otherwise than all those before it.
func (past *past) did(
	ctx context.Context,
	changes []string,
	file string,
	says func(one *device.Device) string,
) (*hands, error) {
	var made []string
	for _, change := range changes {
		said := says(past.devices[past.held[change][file]])
		if !slices.ContainsFunc(past.parents[change], func(parent string) bool {
			return says(past.devices[past.held[parent][file]]) == said
		}) {
			made = append(made, change)
		}
	}
	signs, err := past.history.Signs(ctx, made)
	who := &hands{
		by:     make(map[string]bool),
		named:  make(map[string]bool),
		others: make(map[string]bool),
	}
	for _, change := range made {
		past.tells(who, change, signs[change])
	}

	return who, err
}

// follows is a change after the ones before it, with what it wrote against the first of them.
func (past *past) follows(change string, parents []string, written map[string]string) {
	before := make(map[string]string)
	if len(parents) > 0 {
		before = past.held[parents[0]]
	}
	past.parents[change], past.held[change] = parents, over(before, written)
}

// reads is what an object says, in each file that has it.
func (past *past) reads(object string, files map[string]bool, content []byte) {
	for file := range files {
		past.devices[object] = read(file, content)
		past.keys[object] = rights.Fingerprint(past.devices[object].Signs)
		add(past.had, past.keys[object], device.Name(file))
	}
}

func add(all map[string]map[string]bool, key, one string) {
	if all[key] == nil {
		all[key] = make(map[string]bool)
	}
	all[key][one] = true
}

// over is the files of a change after another one: the same ones, when it wrote none.
func over(before, written map[string]string) map[string]string {
	if len(written) == 0 {
		return before
	}
	after := maps.Clone(before)
	for file, object := range written {
		if after[file] = object; object == "" {
			delete(after, file)
		}
	}

	return after
}

// tells adds who made a change: who signed it, and whom that quotes. Who signed it may have made
// that up, but this machine, which then did nothing itself.
func (past *past) tells(who *hands, change, key string) {
	names := past.who(change, key)
	told := strings.Join(names, orElse)
	quote := past.quotes[change]
	if quote.Key != "" {
		quoted := past.who(change, quote.Key)
		if key == past.own {
			names, told = quoted, strings.Join(quoted, orElse)
		} else {
			names, told = append(
				names,
				quoted...,
			), strings.Join(
				quoted,
				" or ",
			)+" (as "+told+" says)"
		}
	}
	who.by[told] = true
	for _, name := range names {
		who.named[name] = true
		if name != stranger && (key != past.own || quote.Key != "") {
			who.others[name] = true
		}
	}
}

// who is the devices of a key when a change was made: as the changes before it have them, or
// itself, or else all those that ever had it.
func (past *past) who(change, key string) []string {
	if key == "" {
		return []string{stranger}
	}
	for _, one := range append(slices.Clone(past.parents[change]), change) {
		if names := past.with(one, key); len(names) > 0 {
			return names
		}
	}
	if len(past.had[key]) == 0 {
		return []string{stranger}
	}

	return slices.Sorted(maps.Keys(past.had[key]))
}

// with is the devices that have a key after a change.
func (past *past) with(change, key string) []string {
	var names []string
	for file, object := range past.held[change] {
		if past.keys[object] == key {
			names = append(names, device.Name(file))
		}
	}
	slices.Sort(names)

	return names
}

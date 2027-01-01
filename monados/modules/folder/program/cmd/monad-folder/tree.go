// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in main.go.
package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
)

const (
	approvesWord = "approves"
	offersWord   = "offers"
	resealsWord  = "reseals"

	sealed = ".sops.json"
)

// asking is what the owner said of a device that is out, for the tree that they are shown.
type asking struct {
	leaving

	// Back are the files that they want as they were.
	Back []string `json:"back"`
	// Since is from when someone else may have had it, in seconds, or none for never.
	Since int64 `json:"since"`
}

// offer is a tree that the owner is shown, whole: on their word it is what each device gets, and what
// the secrets and the servers are made of.
type offer struct {
	look.Ground

	// Tree is its state.
	Tree string `json:"tree"`
	// Base is the folder before the day that was asked, with nothing of the device and with the lock
	// of the tree, or none that this machine knows.
	Base string `json:"base"`
	// WentBack says that the clock of this machine did before that day: there may be more of them than
	// changed since.
	WentBack bool `json:"wentBack"`
	// Changed are the files of the two that differ. With no base they are all, and with no day the
	// ones that the device itself wrote.
	Changed []string `json:"changed"`
	// Mine are the ones of these that no other device has yet.
	Mine []string `json:"mine"`
	// Renewed is the lock of the tree, when it is not the one of before.
	Renewed *look.Renewed `json:"renewed"`
	// Wrong is why nothing can be made of it, or nothing.
	Wrong string `json:"wrong"`
	// Servers are the ones to update, each where it was before the day.
	Servers map[string]*server `json:"servers"`
	// Came are the ones that this machine did not know then.
	Came []string `json:"came"`
	// Lost are the ones of then that are no more servers.
	Lost []string `json:"lost"`
	// Moved are the ones that were elsewhere then, or that are another machine now.
	Moved []*moved `json:"moved"`
}

// moved is a server that is not where it was: only its owner knows which of the two is right.
type moved struct {
	Name string `json:"name"`
	// How says where it was and where it is.
	How string `json:"how"`
}

// approval is the yes of the owner, to the tree that they saw.
type approval struct {
	look.Ground

	Name string `json:"name"`
	Tree string `json:"tree"`
	// Whole says that it holds what the owner is writing as well.
	Whole bool `json:"whole"`
}

// offers is the tree that the owner is shown.
func offers(ctx context.Context, given *settings) error {
	word := &asking{}

	return given.hearing(ctx, word, func(state *state, _ bool) error {
		found, err := state.offers(ctx, given, word)
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(found)
	})
}

// approves makes the folder, here and on the others, the tree that the owner approved, and puts it
// where the rest works. It says no when the folder is not any more the one that it was made from.
func approves(ctx context.Context, given *settings) error {
	word := &approval{}

	return given.hearing(ctx, word, func(state *state, _ bool) error {
		ground, err := state.Ground(ctx)
		if err != nil {
			return err
		}
		if *ground != word.Ground {
			return json.NewEncoder(os.Stdout).Encode(false)
		}
		err = state.Becomes(ctx, ground, word.Tree,
			given.Host+" keeps the folder without "+word.Name, word.Whole)
		if err == nil {
			err = state.Copy(ctx, word.Tree, given.tree())
		}
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(true)
	})
}

// reseals gives the folder, here and on the others, the secrets that were closed in the tree.
func reseals(ctx context.Context, given *settings) error {
	word := &leaving{}

	return given.hearing(ctx, word, func(state *state, _ bool) error {
		held, err := state.History.Files(ctx, state.of)
		if err != nil {
			return err
		}
		files := make(map[string][]byte)
		for _, file := range held {
			if !strings.HasSuffix(file, sealed) {
				continue
			}
			if files[file], err = os.ReadFile(filepath.Join(given.tree(), file)); err != nil {
				return err
			}
		}
		ground, err := state.Ground(ctx)
		if err != nil {
			return err
		}
		tree, err := state.History.With(ctx, state.of, files)
		if err == nil {
			err = state.Becomes(ctx, ground, tree, given.Host+" closes the secrets to "+word.Name,
				false)
		}
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(true)
	})
}

// compares makes the tree since a day: what the folder holds, with the files that the owner wants
// back, on a lock that nobody else wrote.
func (state *state) compares(
	ctx context.Context,
	before string,
	word *asking,
	went *gone,
	found *offer,
) error {
	var trusted []byte
	if before != "" {
		var err error
		if trusted, err = state.History.Content(ctx, before, history.Lock); err != nil {
			return err
		}
		if found.Base, err = state.at(before).without(ctx, went); err != nil {
			return err
		}
		isBack := func(file string) bool { return slices.Contains(word.Back, file) }
		found.Tree, err = state.History.Over(ctx, found.Tree, found.Base, isBack,
			func(file, _ string) bool { return isBack(file) })
		if err != nil {
			return err
		}
	}
	lock, err := state.History.Content(ctx, found.Tree, history.Lock)
	if err != nil {
		return err
	}
	if before == "" || !bytes.Equal(lock, trusted) {
		if found.Renewed, err = state.Renews(ctx, found.Tree, trusted); err != nil {
			return err
		}
		if found.Tree = found.Renewed.State; found.Tree == "" {
			return nil
		}
	}

	return state.differs(ctx, found)
}

// differs says what the owner has to look at. The lock is none of it: nobody can judge one.
func (state *state) differs(ctx context.Context, found *offer) error {
	lock, err := state.History.Content(ctx, found.Tree, history.Lock)
	if err != nil {
		return err
	}
	if found.Base == "" {
		found.Changed, err = state.History.Files(ctx, found.Tree)
		found.Changed = slices.DeleteFunc(found.Changed, func(file string) bool {
			return file == history.Lock
		})
	} else {
		found.Base, err = state.History.With(ctx, found.Base,
			map[string][]byte{history.Lock: lock})
		if err == nil {
			found.Changed, err = state.History.Changed(ctx, found.Base, found.Tree)
		}
	}
	if err != nil || found.Last == "" {
		return err
	}
	found.Mine, err = state.History.Changed(ctx, found.Last, found.Here)
	found.Mine = slices.DeleteFunc(found.Mine, func(file string) bool {
		return !slices.Contains(found.Changed, file)
	})

	return err
}

// gone is what goes with a device: its keys of SSH, by name and by what they are, the ones by which it
// signed, and the ones by which it was met and opened what others sealed for it.
type gone struct {
	name    string
	keys    []string
	publics []string
	signers []string
	others  []string
}

// goings is what went with a device, as the folder was before it did.
func (state *state) goings(ctx context.Context, word *leaving) (*gone, error) {
	said, err := state.Said(ctx, word.Name)
	if err != nil {
		return nil, err
	}
	went := &gone{keys: word.Keys, name: word.Name}
	for _, content := range said {
		signs, others := device.Keys(content)
		if signs != "" && !slices.Contains(went.signers, signs) {
			went.signers = append(went.signers, signs)
		}
		went.others = append(went.others, others...)
	}
	change, err := state.Went(ctx, word.Name)
	if err != nil || change == "" {
		return went, err
	}

	return went, state.named(ctx, went, change+"~1")
}

// named adds to what went each key of SSH that has the name of the device in a state, and what the
// keys are there: who stole it may have given one another name since.
func (state *state) named(ctx context.Context, went *gone, of string) error {
	keys, err := state.at(of).keys(ctx)
	for _, name := range slices.Sorted(maps.Keys(keys)) {
		isIts := slices.Contains(went.keys, name) || name == owner(name)+"/"+went.name
		if isIts && !slices.Contains(went.keys, name) {
			went.keys = append(went.keys, name)
		}
		if isIts && !slices.Contains(went.publics, keys[name]) {
			went.publics = append(went.publics, keys[name])
		}
	}

	return err
}

// lets is why a tree still lets in who holds a key that went, or nothing. A device by another name may
// have it, and of a server what it makes of all its files is asked, whichever of them says it.
func (state *state) lets(
	ctx context.Context,
	given *settings,
	tree string,
	went *gone,
) (string, error) {
	why := ""
	err := state.at(tree).each(ctx, device.Folder, ".json", func(name string, content []byte) error {
		signs, others := device.Keys(content)
		if slices.ContainsFunc(append(others, signs), func(key string) bool {
			return slices.Contains(went.others, key) || slices.Contains(went.signers, key)
		}) {
			why = device.Place(name) + " holds a key of " + went.name
		}

		return nil
	})
	keys := slices.Concat(went.publics, went.signers)
	if err != nil || why != "" || len(keys) == 0 {
		return why, err
	}
	servers, err := state.at(tree).servers(ctx, went.name)
	if err != nil {
		return "", err
	}
	if err = state.Copy(ctx, tree, given.tree()); err != nil {
		return "", err
	}
	for _, name := range slices.Sorted(maps.Keys(servers)) {
		enter, entersErr := given.judge().Enters(ctx, given.tree(), name)
		if entersErr != nil {
			return "", entersErr
		}
		if slices.ContainsFunc(keys, func(key string) bool { return isLetIn(enter, key) }) {
			return fmt.Sprintf("%s would still let %s in, by what its files say", name, went.name),
				nil
		}
	}

	return "", nil
}

// offers is a tree with nothing of the device, and what the owner has to know of it.
func (state *state) offers(
	ctx context.Context,
	given *settings,
	word *asking,
) (*offer, error) {
	ground, err := state.Ground(ctx)
	if err != nil {
		return nil, err
	}
	went, err := state.goings(ctx, &word.leaving)
	if err != nil {
		return nil, err
	}
	found := &offer{Ground: *ground}
	from, before := state, ""
	if word.Since != 0 {
		from = state.at(ground.Here)
	}
	if ground.Last != "" {
		before, found.WentBack, err = state.before(ctx, word, went)
	}
	if err == nil {
		found.Tree, err = from.without(ctx, went)
	}
	if err != nil {
		return nil, err
	}
	if word.Since != 0 {
		err = state.compares(ctx, before, word, went, found)
	} else {
		found.Changed, err = state.Touched(ctx, found.Tree, went.signers)
	}
	if err != nil || found.Tree == "" {
		return found, err
	}
	news, err := state.History.Changed(ctx, state.of, found.Tree)
	if err == nil && len(news) > 0 {
		found.Wrong, err = state.Refuses(ctx, found.Tree)
	}
	if err == nil && found.Wrong == "" {
		found.Wrong, err = state.lets(ctx, given, found.Tree, went)
	}
	if err == nil {
		err = state.stand(ctx, word, found)
	}

	return found, err
}

// before is the folder before the day that was asked, or none that this machine knows: then the keys
// of the device are the ones of its first state too.
func (state *state) before(
	ctx context.Context,
	word *asking,
	went *gone,
) (before string, wentBack bool, err error) {
	if word.Since != 0 {
		before, wentBack, err = state.History.At(ctx, time.Unix(word.Since, 0))
	}
	oldest := before
	if err == nil && oldest == "" {
		oldest, err = state.History.First(ctx, state.of)
	}
	if err != nil {
		return "", false, err
	}

	return before, wentBack, state.named(ctx, went, oldest)
}

// at is another state of the same folder.
func (state *state) at(of string) *state {
	other := *state
	other.of = of

	return &other
}

// stand says of each server whether it is where it was before the day that was asked.
func (state *state) stand(ctx context.Context, word *asking, found *offer) error {
	now, err := state.at(found.Tree).servers(ctx, word.Name)
	if err != nil || word.Since == 0 {
		found.Servers = now

		return err
	}
	then := make(map[string]*server)
	if found.Base != "" {
		if then, err = state.at(found.Base).servers(ctx, word.Name); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(now)) {
		switch {
		case then[name] == nil:
			found.Came = append(found.Came, name)
		case now[name].Address == "":
		case then[name].Address != now[name].Address:
			found.Moved = append(found.Moved, &moved{Name: name, How: name + " was at " +
				cmp.Or(then[name].Address, "no address") + ", and is at " + now[name].Address})
			delete(then, name)
		case then[name].Identity != now[name].Identity:
			found.Moved = append(found.Moved, &moved{Name: name, How: name + " is at " +
				now[name].Address + " as before, and shows another identity"})
			delete(then, name)
		default:
		}
	}
	for _, name := range slices.Sorted(maps.Keys(then)) {
		if now[name] == nil {
			found.Lost = append(found.Lost, name)
			delete(then, name)
		}
	}
	found.Servers = then

	return nil
}

// without is a state with nothing of the device.
func (state *state) without(ctx context.Context, went *gone) (string, error) {
	files, err := state.lacks(ctx, went.name, went.keys, went.publics)
	if err != nil {
		return "", err
	}

	return state.History.With(ctx, state.of, files)
}

// isLetIn says whether a key is among the ones that a server lets in, whatever stands before it there.
func isLetIn(enter []string, key string) bool {
	const parts = 2

	words := strings.Fields(key)

	return len(words) >= parts && slices.ContainsFunc(enter, func(one string) bool {
		return slices.Contains(strings.Fields(one), words[1])
	})
}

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
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	approvesWord = "approves"
	offersWord   = "offers"
	resealsWord  = "reseals"

	readable = 0o644
	sealed   = ".sops.json"
)

// asking is what the owner said of a device that is out, for the tree that they are shown.
type asking struct {
	leaving

	// Back are the files that they want as they were.
	Back paths `json:"back"`
	// Since is from when someone else may have had it, in seconds, or none for never.
	Since int64 `json:"since"`
}

// offer is a tree that the owner is shown, whole: on their word it is what each device gets, and
// what
// the secrets and the servers are made of.
type offer struct {
	look.Ground

	// Tree is its state.
	Tree string `json:"tree"`
	// Base is the folder before the day that was asked, with nothing of the device and with the
	// lock
	// of the tree, or none that this machine knows.
	Base string `json:"base"`
	// Changed are the files of the two that differ. With no base they are all, and with no day the
	// ones that the device itself wrote.
	Changed paths `json:"changed"`
	// Mine are the ones of these that no other device has yet.
	Mine paths `json:"mine"`
	// Holders are the files by which another device has a key that the one that went had too.
	Holders paths `json:"holders"`
	// Goes are the keys of SSH that the owner did not name, and that are one of the device: they
	// are in
	// no tree, nor in what comes back.
	Goes []string `json:"goes"`
	// Stays are the ones that the device had too, and that nobody can say whose they are.
	Stays []string `json:"stays"`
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
	// Missing are the ones of others that were there before the day, and that no name has in the
	// tree.
	Missing []string `json:"missing"`
	// WentBack says that the clock of this machine did before that day: there may be more of them
	// than
	// changed since.
	WentBack bool `json:"wentBack"`
}

// moved is a server that is not where it was: only its owner knows which of the two is right.
type moved struct {
	Name string `json:"name"`
	// How says where it was and where it is.
	How string `json:"how"`
}

// paths are names of files. One may be no text, which JSON would write as another name: each goes
// quoted.
type paths []string

// MarshalJSON is each of them, quoted.
func (paths paths) MarshalJSON() ([]byte, error) {
	quoted := make([]string, 0, len(paths))
	for _, path := range paths {
		quoted = append(quoted, strconv.Quote(path))
	}

	return json.Marshal(quoted)
}

// UnmarshalJSON is each of them as it was.
func (paths *paths) UnmarshalJSON(content []byte) error {
	var quoted []string
	err := json.Unmarshal(content, &quoted)
	*paths = (*paths)[:0]
	for _, one := range quoted {
		if err == nil {
			one, err = strconv.Unquote(one)
			*paths = append(*paths, one)
		}
	}

	return err
}

// answer says whether the tree that the owner approved is the folder of each device now, and else
// whose
// change came meanwhile, when it is of another device.
type answer struct {
	By      []string `json:"by"`
	IsGiven bool     `json:"isGiven"`
}

// approval is the yes of the owner, to the tree that they saw.
type approval struct {
	look.Ground

	Name string `json:"name"`
	Tree string `json:"tree"`
	// Back are the files that they wanted as they were.
	Back paths `json:"back"`
	// Whole says that it holds what the owner is writing as well.
	Whole bool `json:"whole"`
}

// sorts is which servers are updated, each where it was, and which are left to the owner.
func (found *offer) sorts(now, then map[string]*server) {
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if then[name] == nil {
			found.Came = append(found.Came, name)
		} else if how := then[name].moves(now[name]); how != "" {
			found.Moved = append(found.Moved, &moved{Name: name, How: name + how})
			delete(then, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(then)) {
		if now[name] == nil {
			found.Lost = append(found.Lost, name)
			delete(then, name)
		}
	}
	found.Servers = then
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
// where the rest works. It says no when the folder is not the one that it was made from any more: a
// look that signs meanwhile what the owner had written changes nothing of that.
func approves(ctx context.Context, given *settings) error {
	word := &approval{}

	return given.hearing(ctx, word, func(state *state, _ bool) error {
		ground, err := state.Ground(ctx)
		if err != nil {
			return err
		}
		said := &answer{IsGiven: word.holds(ground)}
		if said.IsGiven {
			err = state.becomes(ctx, given, ground, word)
		} else {
			said.By, err = state.Givers(ctx, word.Last, ground.Last)
		}
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(said)
	})
}

// reseals gives the folder, here and on the others, the secrets that were closed in the tree, and
// says which it had newer by then.
func reseals(ctx context.Context, given *settings) error {
	word := &approval{}

	return given.hearing(ctx, word, func(state *state, _ bool) error {
		ground, err := state.Ground(ctx)
		if err != nil {
			return err
		}
		files, newer, err := state.closed(ctx, word.Tree, ground.Here, given.tree())
		if err != nil {
			return err
		}
		tree, err := state.History.With(ctx, state.of, files)
		if err == nil {
			err = state.Becomes(ctx, &look.Approval{
				Ground: *ground, State: tree, Whole: false,
				Subject: given.Host + " closes the secrets to " + word.Name,
			})
		}
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(paths(newer))
	})
}

// holds says whether the folder is still the one that the tree was made from.
func (word *approval) holds(ground *look.Ground) bool {
	if word.Whole {
		return ground.Here == word.Here
	}

	return ground.Last == word.Last
}

// gone is what goes with a device. A key is known by its name and by what it is, which for one of
// SSH is its second word alone: who stole the device may have given one of its keys another name
// since, and
// its name to a key of somebody else.
type gone struct {
	name string
	// Keys are the ones of SSH, by their names, and publics what they are.
	keys    []string
	publics []string
	// Signers are the ones by which it signed, and others each that it alone had before the day.
	signers []string
	others  []string
}

// held is who has each key, by what it is.
type held map[string][]string

// request is what makes a tree: the word of the owner, what went, and the folder before the day, or
// none that this machine knows.
type request struct {
	*asking

	went   *gone
	before string
}

// at is another state of the same folder.
func (state *state) at(of string) *state {
	other := *state
	other.of = of

	return &other
}

// becomes gives each device the tree, and puts it where the rest works.
func (state *state) becomes(
	ctx context.Context,
	given *settings,
	ground *look.Ground,
	word *approval,
) error {
	err := state.asides(ctx, word)
	if err == nil {
		err = state.Becomes(ctx, &look.Approval{
			Ground: *ground, State: word.Tree, Whole: word.Whole,
			Subject: given.Host + " keeps the folder without " + word.Name,
		})
	}
	if err == nil {
		err = state.Copy(ctx, word.Tree, given.tree())
	}

	return err
}

// asides keeps apart what only this machine had of a file that the owner wants as it was.
func (state *state) asides(ctx context.Context, word *approval) error {
	if word.Last == "" || len(word.Back) == 0 {
		return nil
	}
	mine, err := state.History.Changed(ctx, word.Last, word.Here)
	for _, file := range word.Back {
		if err != nil || !slices.Contains(mine, file) {
			continue
		}
		content, readErr := state.History.Content(ctx, word.Here, file)
		if err = readErr; err == nil && content != nil {
			_, err = state.History.Keep(ctx, history.Aside, file, content)
		}
	}

	return err
}

// back takes each file that the owner wants as it was from the folder of before, as it was there or
// not at all. What went with the device is in neither.
func (state *state) back(ctx context.Context, word *request, found *offer) (err error) {
	if found.Base, err = state.at(word.before).without(ctx, word.went); err != nil {
		return err
	}
	isBack := func(file string) bool { return slices.Contains(word.Back, file) }
	found.Tree, err = state.History.Over(ctx, found.Tree, found.Base, isBack,
		func(file, _ string) bool { return isBack(file) })
	if err != nil {
		return err
	}

	return state.cleans(ctx, word, found)
}

// cleans takes the keys that went out of the tree once more: what a file says may hang on another
// one, so one may say only here that it holds one. A file that is written again hangs on none.
func (state *state) cleans(ctx context.Context, word *request, found *offer) error {
	const most = 20

	for range most {
		tree := state.at(found.Tree)
		files, err := tree.loses(ctx, nil, word.went.publics)
		if err != nil || len(files) == 0 {
			return err
		}
		names, err := tree.holds(ctx, word.went.publics)
		if err != nil {
			return err
		}
		found.Goes = alone(append(found.Goes, names...))
		found.Tree, err = state.History.With(ctx, found.Tree, files)
		if err != nil {
			return err
		}
	}

	return nil
}

// before finds the folder before the day that was asked, and what of the device is in it. When
// this machine knows none, its first state says whose each key was.
func (state *state) before(ctx context.Context, word *request, found *offer) (err error) {
	if found.Last == "" {
		return nil
	}
	if word.Since != 0 {
		word.before, found.WentBack, err = state.History.At(ctx, time.Unix(word.Since, 0))
	}
	oldest := word.before
	if err == nil && oldest == "" {
		oldest, err = state.History.First(ctx, state.of)
	}
	if err != nil {
		return err
	}
	from := state
	if word.Since != 0 {
		from = state.at(found.Here)
	}

	return errors.Join(from.named(ctx, state.at(oldest), word, found),
		from.signed(ctx, state.at(oldest), word, found))
}

// closed is each file of secrets that was closed in a copy of the tree, and the ones that are not
// in the folder as they were in the tree: those stay, and the copy gets them.
func (state *state) closed(
	ctx context.Context,
	tree, here, copied string,
) (files map[string][]byte, newer []string, err error) {
	files = make(map[string][]byte)
	held, err := state.History.Files(ctx, tree)
	for _, file := range held {
		if err != nil || !strings.HasSuffix(file, sealed) {
			continue
		}
		before, readErr := state.History.Content(ctx, tree, file)
		now, nowErr := state.History.Content(ctx, here, file)
		closed, closedErr := os.ReadFile(filepath.Join(copied, file))
		err = errors.Join(readErr, nowErr, closedErr)
		switch {
		case err != nil || bytes.Equal(closed, before):
		case bytes.Equal(now, before):
			files[file] = closed
		default:
			newer = append(newer, file)
			err = replaces(filepath.Join(copied, file), now)
		}
	}

	return files, newer, err
}

// replaces gives a file another content, or takes it away for none.
func replaces(file string, content []byte) error {
	if content == nil {
		return os.Remove(file)
	}

	return place.Write(file, content, readable)
}

// compares makes the tree since a day: what the folder holds, with the files that the owner wants
// back, on a lock that nobody else wrote.
func (state *state) compares(ctx context.Context, word *request, found *offer) error {
	var trusted []byte
	if word.before != "" {
		if err := state.back(ctx, word, found); err != nil {
			return err
		}
		lock, err := state.History.Content(ctx, word.before, history.Lock)
		if err != nil {
			return err
		}
		trusted = lock
	}
	lock, err := state.History.Content(ctx, found.Tree, history.Lock)
	if err != nil {
		return err
	}
	if word.before == "" || !bytes.Equal(lock, trusted) {
		found.Renewed, err = state.Renews(ctx, found.Tree, trusted)
		if err != nil {
			return err
		}
		found.Tree = found.Renewed.State
	}

	return state.differs(ctx, found)
}

// differs says what the owner has to look at. The lock is none of it: nobody can judge one.
func (state *state) differs(ctx context.Context, found *offer) error {
	if found.Tree == "" {
		return nil
	}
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
			found.Changed, err = state.knownFirst(ctx, found)
		}
	}
	if err != nil || found.Last == "" {
		return err
	}
	found.Mine, err = state.History.Changed(ctx, found.Last, found.Here)
	found.Mine = slices.DeleteFunc(found.Mine, func(file string) bool {
		return !slices.Contains(found.Changed, file)
	})

	return errors.Join(err, state.misses(ctx, found))
}

// lets is why a tree still lets in who holds a key that went, or nothing: another device or a
// person has it, or a server lets it in, or nobody of its own person. Each server is asked what it
// makes of all its files, whichever of them says it.
func (state *state) lets(ctx context.Context, given *settings, went *gone) (string, error) {
	now, err := state.devices(ctx)
	if err != nil {
		return "", err
	}
	names, err := state.holds(ctx, went.publics)
	if err != nil {
		return "", err
	}
	holders := make([]string, 0, len(names))
	for _, name := range names {
		holders = append(holders, people+owner(name)+person)
	}
	for _, key := range went.others {
		holders = append(holders, now[key]...)
	}
	if len(holders) > 0 {
		return holders[0] + " holds a key of " + went.name, nil
	}

	return state.admit(ctx, given, went)
}

// admit is why a server of the tree lets in a key that went, or nobody of its own person.
func (state *state) admit(
	ctx context.Context,
	given *settings,
	went *gone,
) (why string, err error) {
	servers, err := state.servers(ctx, went.name)
	if err != nil || len(servers) == 0 {
		return "", err
	}
	err = state.Copy(ctx, state.of, given.tree())
	for _, name := range slices.Sorted(maps.Keys(servers)) {
		if err == nil && why == "" {
			why, err = state.enters(ctx, given, servers[name], went)
		}
	}

	return why, err
}

// enters is why a server cannot be made of the tree, or nothing.
func (state *state) enters(
	ctx context.Context,
	given *settings,
	server *server,
	went *gone,
) (string, error) {
	var enter map[string][]string
	err := state.Within(ctx, func(ctx context.Context) (failed error) {
		enter, failed = given.judge().Enters(ctx, given.tree(), server.Name)

		return failed
	})
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return notice.Quoted(err.Error()), nil
	}
	all := slices.Concat(slices.Collect(maps.Values(enter))...)
	if slices.ContainsFunc(slices.Concat(went.publics, went.signers), func(key string) bool {
		return isLetIn(all, key)
	}) {
		return server.Name + " would still let " + went.name + " in, by what its files say", nil
	}
	if len(enter[server.User]) == 0 {
		return "nobody would enter " + server.Name + " any more", nil
	}

	return "", nil
}

// makes is the tree, what differs in it, and the lock that it has.
func (state *state) makes(ctx context.Context, word *request, found *offer) error {
	err := state.before(ctx, word, found)
	if err != nil {
		return err
	}
	from := state
	if word.Since != 0 {
		from = state.at(found.Here)
	}
	found.Tree, err = from.without(ctx, word.went)
	if err == nil {
		err = state.cleans(ctx, word, found)
	}
	if err != nil {
		return err
	}
	if word.Since == 0 {
		found.Changed, err = state.Touched(ctx, found.Tree, word.went.signers)

		return err
	}

	return state.compares(ctx, word, found)
}

// misses finds the keys of SSH of others that are no more: who stole the device may have given the
// name
// of one to another.
func (state *state) misses(ctx context.Context, found *offer) error {
	if found.Base == "" {
		return nil
	}
	then, err := state.at(found.Base).enterers(ctx)
	if err != nil {
		return err
	}
	now, err := state.at(found.Tree).enterers(ctx)
	for key, names := range then {
		if len(now[key]) == 0 {
			found.Missing = append(found.Missing, names...)
		}
	}
	slices.Sort(found.Missing)

	return err
}

// named finds the keys of SSH that went. What the device had before the day is its own, by whatever
// name, also when its owner gave it to another one too. What came since is its own unless another
// name
// has it: then it stays, and the owner reads so.
func (state *state) named(
	ctx context.Context,
	oldest *state,
	word *request,
	found *offer,
) error {
	then, err := oldest.enterers(ctx)
	if err != nil {
		return err
	}
	late, err := state.lately(ctx, word.went.name)
	if err != nil {
		return err
	}
	now, err := state.enterers(ctx)
	if err != nil {
		return err
	}
	for _, each := range []held{then, late, now} {
		for key, names := range each {
			if slices.ContainsFunc(names, word.isIts) {
				word.takes(key, then, now, word.isIts, found)
			}
		}
	}
	found.Goes, found.Stays = alone(found.Goes), alone(found.Stays)

	return nil
}

// isIts says whether a name is of a key of SSH that the device had.
func (word *request) isIts(name string) bool {
	return slices.Contains(word.Keys, name) || name == owner(name)+"/"+word.went.name
}

// others are the ones of these names that are of a key which the device had not.
func (word *request) others(names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), word.isIts)
}

// keeps says whether a key that the file of the device ever said is its own, and notes who has
// it too.
func (word *request) keeps(key string, then, now []string, found *offer) bool {
	isOther := func(file string) bool { return file != device.Place(word.went.name) }
	if key == "" || slices.ContainsFunc(then, isOther) {
		return false
	}
	isFromBefore := word.before != "" && len(then) > 0
	if isFromBefore {
		word.went.others = append(word.went.others, key)
	}
	for _, file := range now {
		if isOther(file) {
			found.Holders = append(found.Holders, file)
		}
	}

	return isFromBefore || !slices.ContainsFunc(now, isOther)
}

// shows is the keys of the people whose file comes back, or of the others.
func (word *request) shows(names []string, isBack bool) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return slices.Contains(word.Back, people+owner(name)+person) != isBack
	})
}

// takes says of a key of SSH that the device had whether it goes, and by which names.
func (word *request) takes(
	key string,
	then, now held,
	isIts func(name string) bool,
	found *offer,
) {
	for _, name := range slices.Concat(then[key], now[key]) {
		if isIts(name) {
			word.went.keys = append(word.went.keys, name)
		}
	}
	others := func(names []string) []string {
		return slices.DeleteFunc(slices.Clone(names), isIts)
	}
	seen := slices.Concat(word.shows(now[key], false), word.shows(then[key], true))
	switch {
	case len(others(then[key]))+len(others(now[key])) == 0:
		word.went.publics = append(word.went.publics, key)
		found.Goes = append(found.Goes, word.shows(now[key], false)...)
	case word.before != "" && slices.ContainsFunc(then[key], isIts):
		word.went.publics = append(word.went.publics, key)
		found.Goes = append(found.Goes, others(seen)...)
	case word.before == "" || len(then[key]) == 0:
		found.Stays = append(found.Stays, others(seen)...)
	default:
	}
}

// holds is the names by which people have one of these keys.
func (state *state) holds(ctx context.Context, publics []string) ([]string, error) {
	keys, err := state.keys(ctx)
	maps.DeleteFunc(keys, func(_, public string) bool {
		return !slices.Contains(publics, bare(public))
	})

	return slices.Sorted(maps.Keys(keys)), err
}

// knownFirst is each file that differs, first the ones that were there before the day: a person
// knows those, and a thief may add thousands beside them.
func (state *state) knownFirst(ctx context.Context, found *offer) ([]string, error) {
	files, err := state.History.Changed(ctx, found.Base, found.Tree)
	if err != nil {
		return nil, err
	}
	held, err := state.History.Files(ctx, found.Base)
	rank := func(file string) int {
		if slices.Contains(held, file) {
			return 0
		}

		return 1
	}
	slices.SortStableFunc(files, func(one, other string) int { return rank(one) - rank(other) })

	return files, err
}

// lately is who had each key of SSH just before a device went out, or nobody.
func (state *state) lately(ctx context.Context, name string) (held, error) {
	change, err := state.Went(ctx, name)
	if err != nil || change == "" {
		return nil, err
	}

	return state.at(change + "~1").enterers(ctx)
}

// enterers is who has each key of SSH.
func (state *state) enterers(ctx context.Context) (held, error) {
	keys, err := state.keys(ctx)
	each := make(held)
	for name, public := range keys {
		each[bare(public)] = append(each[bare(public)], name)
	}

	return each, err
}

// signed finds the keys by which the device signed, in each version of its file, and the files by
// which
// another has a key that it had: the file of a stolen device says what its thief wrote, so one that
// another had before is of that one.
func (state *state) signed(
	ctx context.Context,
	oldest *state,
	word *request,
	found *offer,
) error {
	said, err := state.Versions(ctx, word.went.name)
	if err != nil {
		return err
	}
	then, err := oldest.devices(ctx)
	if err != nil {
		return err
	}
	now, err := state.devices(ctx)
	if err != nil {
		return err
	}
	people, err := oldest.enterers(ctx)
	if err != nil {
		return err
	}
	for _, content := range said {
		signs, others := device.Keys(content)
		for _, key := range append(others, signs) {
			had := slices.Concat(then[key], word.others(people[bare(key)]))
			isIts := word.keeps(key, had, now[key], found)
			if isIts && key == signs {
				word.went.signers = append(word.went.signers, key)
			}
		}
	}

	return nil
}

// devices is the files by which each key of a device is there.
func (state *state) devices(ctx context.Context) (held, error) {
	each := make(held)
	err := state.each(ctx, device.Folder, inJSON, func(name string, content []byte) error {
		signs, others := device.Keys(content)
		for _, key := range append(others, signs) {
			if key != "" {
				each[key] = append(each[key], device.Place(name))
			}
		}

		return nil
	})

	return each, err
}

// offers is a tree with nothing of the device, and what the owner has to know of it.
func (state *state) offers(ctx context.Context, given *settings, word *asking) (*offer, error) {
	ground, err := state.Ground(ctx)
	if err != nil {
		return nil, err
	}
	went := &gone{keys: slices.Clone(word.Keys), name: word.Name}
	found := &offer{Ground: *ground}
	err = state.makes(ctx, &request{asking: word, went: went}, found)
	if err != nil || found.Tree == "" {
		return found, err
	}
	if found.Wrong, err = state.refuses(ctx, given, found.Tree, went); err != nil {
		return nil, err
	}

	return found, state.stand(ctx, word, found)
}

// refuses is why nothing can be made of a tree, or nothing. One that changes nothing was judged
// before, but for a device that went anyway.
func (state *state) refuses(
	ctx context.Context,
	given *settings,
	tree string,
	went *gone,
) (string, error) {
	news, err := state.History.Changed(ctx, state.of, tree)
	if err != nil {
		return "", err
	}
	judged := tree
	if len(news) == 0 {
		judged = state.of
	}
	stays, err := state.Refuses(ctx, judged)
	if err != nil {
		return "", err
	}
	if stays != nil {
		return notice.Quoted(stays.Why), nil //nolint:nilerr // Its owner reads why, and chooses.
	}
	if len(news)+len(went.publics)+len(went.signers) == 0 {
		return "", nil
	}

	return state.at(tree).lets(ctx, given, went)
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
	found.sorts(now, then)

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

// moves is how a server is not where it was, or nothing. One of which nothing is said any more is
// still there.
func (server *server) moves(now *server) string {
	switch {
	case now.Address == "":
		return ""
	case server.Address != now.Address:
		return " was at " + cmp.Or(server.Address, "no address") + ", and is at " + now.Address
	case server.Identity != now.Identity:
		return " is at " + now.Address + " as before, and shows another identity"
	default:
		return ""
	}
}

// isLetIn says whether a key is among the ones that a server lets in, whatever stands before it
// there. Only what follows a kind of key is one: who stole a device may have given it a key that is
// the kind, or the comment, of each other one.
func isLetIn(enter []string, key string) bool {
	for _, words := range enter {
		kind := ""
		for word := range strings.FieldsSeq(words) {
			isKey := strings.HasPrefix(kind, "ssh") || strings.HasPrefix(kind, "ecdsa-") ||
				strings.HasPrefix(kind, "sk-")
			if isKey && word == bare(key) {
				return true
			}
			kind = word
		}
	}

	return false
}

// alone is some names in order, each once.
func alone(names []string) []string {
	slices.Sort(names)

	return slices.Compact(names)
}

// bare is what a key is, without its kind and the comment after it.
func bare(key string) string {
	const parts = 2

	words := strings.Fields(key)
	if len(words) < parts {
		return key
	}

	return words[1]
}

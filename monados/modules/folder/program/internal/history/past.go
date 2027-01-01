// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in history.go.
package history

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// A copy for a server or a new PC holds all that the folder ever held, and may be as large as a
// state of it. What seals it takes some of that.
const (
	heavyBytes = 1 << 20
	pastBytes  = mostBytes - heavyBytes

	heavyFile = "heavy.json"
	pastFile  = "past.json"
)

// past is how much all that was given holds, by the change that it was worked out for.
type past struct {
	Change string `json:"change"`
	// With names some objects that are not given yet, and Whole is what that pack holds with them.
	With string `json:"with"`
	// Packed is what the one pack of a copy held when it was last made, or none.
	Packed int `json:"packed"`
	// Since is what came after that, as Git keeps it: a file that changed a little is there whole
	// each time, and a pack holds the change alone.
	Since int `json:"since"`
	Whole int `json:"whole"`
}

// seen is the object of a large file as it was at a time, so that none reads it each minute. Each
// write moves that time, also one after which a program puts its own back.
type seen struct {
	Object  string `json:"object"`
	Changed int64  `json:"changed"`
	Size    int64  `json:"size"`
}

func (past *past) holds() int { return past.Packed + past.Since }

// IsPast says whether all that was given is more than a copy may hold.
func (history *History) IsPast(ctx context.Context) (bool, error) {
	known, err := history.weighed(ctx)
	if err == nil && known.holds() > pastBytes {
		err = history.packs(ctx, known)
	}

	return err == nil && known.holds() > pastBytes, err
}

// each is every object that a change holds, with all that came before it, after another one or not.
func (history *History) each(ctx context.Context, changes ...string) ([]string, error) {
	listed, err := history.git.Text(ctx,
		slices.Concat([]string{lists, allObjects, noNames}, changes)...)
	if err != nil {
		return nil, fmt.Errorf("what the history holds: %w", err)
	}

	return strings.Fields(listed), nil
}

// weighed is what is known of all that was given, worked out by what came since.
func (history *History) weighed(ctx context.Context) (*past, error) {
	known := &past{}
	content, err := os.ReadFile(filepath.Join(history.place, pastFile))
	if err == nil && json.Unmarshal(content, known) != nil {
		known = &past{}
	}
	shared, err := history.tip(ctx, Shared)
	if err != nil || shared == "" {
		return &past{}, err
	}
	if known.Change == shared {
		return known, nil
	}
	changes, follows := []string{shared}, false
	if known.Change != "" {
		follows, err = history.Follows(ctx, shared, known.Change)
	}
	if err != nil {
		return nil, err
	}
	if follows {
		changes = append(changes, "^"+known.Change)
	} else {
		known = &past{}
	}
	more, err := history.used(ctx, changes...)
	if err != nil {
		return nil, err
	}
	known.Change, known.Since, known.With = shared, known.Since+more, ""

	return known, history.knows(pastFile, known)
}

func (history *History) knows(file string, known any) error {
	content, err := json.Marshal(known)
	if err != nil {
		return err
	}

	return place.Write(filepath.Join(history.place, file), content, ours)
}

// larges is the object of each large file of the folder, which it writes nowhere: a private key may
// be in one, and one that stays here would fill the history with each version.
func (history *History) larges(
	ctx context.Context,
	sizes map[string]int,
) (map[string]string, error) {
	known, now := make(map[string]seen), make(map[string]seen)
	content, err := os.ReadFile(filepath.Join(history.place, heavyFile))
	if err == nil && json.Unmarshal(content, &known) != nil {
		known = nil
	}
	heavy := maps.Clone(sizes)
	maps.DeleteFunc(heavy, func(_ string, size int) bool { return size < heavyBytes })
	var news []string
	for file := range heavy {
		one, readErr := history.stands(file)
		if readErr != nil {
			return nil, readErr
		}
		one.Object = known[file].Object
		if now[file] = one; one != known[file] {
			news = append(news, file)
		}
	}
	err = history.hashes(ctx, news, now)
	if err != nil {
		return nil, err
	}
	if !maps.Equal(known, now) {
		err = history.knows(heavyFile, now)
	}
	objects := make(map[string]string, len(now))
	for file, one := range now {
		objects[file] = one.Object
	}

	return objects, err
}

// stands is when a file last changed, and its size.
func (history *History) stands(file string) (seen, error) {
	var state syscall.Stat_t
	if err := syscall.Stat(filepath.Join(history.folder, file), &state); err != nil {
		return seen{}, fmt.Errorf(about, file, err)
	}

	return seen{Changed: state.Ctim.Nano(), Size: state.Size}, nil
}

// outgrown is the files to leave out so that a copy of all that the folder ever held stays small
// enough, and why the ones that the others have cannot be: each version of them is kept. A small
// one
// is never of them, or a folder would take no edit any more.
func (history *History) outgrown(
	ctx context.Context,
	sizes, given map[string]int,
) (large []string, why, err error) {
	objects, err := history.larges(ctx, sizes)
	if err != nil || len(objects) == 0 {
		return nil, nil, err
	}
	files := make(map[string][]string)
	news, changed := make(map[string]int), make(map[string]int)
	for file, object := range objects {
		files[object] = append(files[object], file)
		news[object] = sizes[file]
		if _, isGiven := given[file]; isGiven {
			changed[object] = sizes[file]
		}
	}
	maps.DeleteFunc(news, func(object string, _ int) bool { return changed[object] > 0 })
	known, err := history.against(ctx, news, changed)
	if err != nil {
		return nil, nil, err
	}
	grown := of(files, slices.Collect(maps.Keys(changed)))
	holds, err := history.holdsWith(ctx, known, changed, known.Change, grown...)
	if err != nil {
		return nil, nil, err
	}
	if len(grown) > 0 && holds > pastBytes {
		large, why = grown, fmt.Errorf("%w: each version of %s stays", ErrPast, grown[0])
	}

	return append(large, of(files, larger(news, sumOf(news), pastBytes-holds, nil))...), why, nil
}

// outgrows is ErrPast for a change by hand with a large file by which a copy would be too large.
func (history *History) outgrows(ctx context.Context, shared, change string) error {
	changes := []string{change}
	if shared != "" {
		changes = append(changes, "^"+shared)
	}
	objects, err := history.each(ctx, changes...)
	if err != nil {
		return err
	}
	sizes, err := history.sizes(ctx, objects)
	if err != nil {
		return err
	}
	maps.DeleteFunc(sizes, func(_ string, size int) bool { return size < heavyBytes })
	known, err := history.against(ctx, sizes)
	if err != nil || len(sizes) == 0 {
		return err
	}
	holds, err := history.holdsWith(ctx, known, sizes, change)
	if err == nil && holds > pastBytes {
		err = ErrPast
	}

	return err
}

// against is what is known of all that was given, as closely as some objects need it, each with its
// size: those that are there already go.
func (history *History) against(ctx context.Context, adds ...map[string]int) (*past, error) {
	known, err := history.weighed(ctx)
	if err != nil || known.Change == "" || known.holds()+sumOf(adds...) <= pastBytes {
		return known, err
	}
	held, err := history.each(ctx, known.Change)
	if err != nil {
		return nil, err
	}
	for _, object := range held {
		for _, some := range adds {
			delete(some, object)
		}
	}
	if known.holds()+sumOf(adds...) > pastBytes {
		err = history.packs(ctx, known)
	}

	return known, err
}

// holdsWith is how much a copy holds with some objects too. By their size alone first: a file that
// changed a little is there whole, so when that is too much the pack of them is made, once.
func (history *History) holdsWith(
	ctx context.Context,
	known *past,
	adds map[string]int,
	change string,
	files ...string,
) (int, error) {
	most := known.holds() + sumOf(adds)
	if len(adds) == 0 || most <= pastBytes || known.Packed > pastBytes {
		return most, nil
	}
	name := strings.Join(slices.Sorted(maps.Keys(adds)), " ")
	if known.With == name {
		return known.Whole, nil
	}
	whole, err := history.packed(ctx, change, files...)
	if err != nil {
		return 0, err
	}
	known.With, known.Whole = name, whole

	return whole, history.knows(pastFile, known)
}

// packs makes the one pack of a copy, unless nothing came since the last, or that one was too large
// already: it only grows.
func (history *History) packs(ctx context.Context, known *past) error {
	if known.Since == 0 || known.Packed > pastBytes {
		return nil
	}
	packed, err := history.packed(ctx, known.Change)
	if err != nil {
		return err
	}
	known.Packed, known.Since = packed, 0

	return history.knows(pastFile, known)
}

// packed is how large the one pack of a copy is, of a change and all that came before it, with some
// files of the folder as they are now. It is made in a folder of its own, which goes, so the
// history
// gets nothing; and in one thread, as each takes memory of its own.
func (history *History) packed(
	ctx context.Context,
	change string,
	files ...string,
) (size int, err error) {
	folder, err := os.MkdirTemp(history.drafts, drafts)
	if err != nil {
		return 0, fmt.Errorf("a pack of the history: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(folder)) }()

	beside := filepath.Join(folder, objects)
	err = os.Mkdir(beside, private)
	if err != nil {
		return 0, err
	}
	git := history.git.With(
		"GIT_ALTERNATE_OBJECT_DIRECTORIES="+filepath.Join(history.place, objects),
		"GIT_INDEX_FILE="+filepath.Join(folder, indexed), "GIT_OBJECT_DIRECTORY="+beside,
	)
	holds := change + "\n"
	if len(files) > 0 {
		var tree string
		_, err = git.Text(ctx, append([]string{"--literal-pathspecs", adds, forced, "--"},
			files...)...)
		if err == nil {
			tree, err = git.Text(ctx, writes)
		}
		holds += tree + "\n"
	}
	if err == nil {
		_, err = git.Output(ctx, []byte(holds), "-c", oneThread,
			"-c", "pack.windowMemory=1g", "pack-objects", quiet, "--revs", "--delta-base-offset",
			filepath.Join(folder, "all"))
	}
	if err != nil {
		return 0, fmt.Errorf("how large a copy of the history is: %w", err)
	}

	return bytesIn(filepath.Join(folder, "all-*.pack"))
}

// hashes puts in each of these files the object that Git would make of it.
func (history *History) hashes(ctx context.Context, files []string, now map[string]seen) error {
	if len(files) == 0 {
		return nil
	}
	told, err := history.git.Text(ctx, append([]string{hashObject, "--"}, files...)...)
	if err != nil {
		return fmt.Errorf("a large file of the folder: %w", err)
	}
	for at, object := range strings.Fields(told) {
		one := now[files[at]]
		one.Object = object
		now[files[at]] = one
	}

	return nil
}

// sizes is how large each of these objects is.
func (history *History) sizes(ctx context.Context, objects []string) (map[string]int, error) {
	told, err := history.git.Output(ctx, []byte(strings.Join(objects, "\n")+"\n"), show,
		"--batch-check=%(objectname) %(objectsize)")
	if err != nil {
		return nil, fmt.Errorf("how large a file is: %w", err)
	}
	sizes := make(map[string]int, len(objects))
	for line := range strings.Lines(string(told)) {
		object, size, _ := strings.Cut(strings.TrimSpace(line), " ")
		count, countErr := strconv.Atoi(size)
		if countErr != nil {
			return nil, fmt.Errorf(strange, errTold, line)
		}
		sizes[object] = count
	}

	return sizes, nil
}

// used is how many bytes a change holds as Git keeps it, with all that came before it, or after
// another one.
func (history *History) used(ctx context.Context, changes ...string) (int, error) {
	told, err := history.git.Text(ctx,
		slices.Concat([]string{lists, allObjects, "--disk-usage"}, changes)...)
	if err != nil {
		return 0, fmt.Errorf("how large the history is: %w", err)
	}
	count, err := strconv.Atoi(told)
	if err != nil {
		return 0, fmt.Errorf(strange, errTold, told)
	}

	return count, nil
}

// bytesIn is how many bytes the files of that form hold.
func bytesIn(form string) (held int, err error) {
	files, err := filepath.Glob(form)
	for _, file := range files {
		state, stateErr := os.Stat(file)
		if stateErr != nil {
			return 0, stateErr
		}
		held += int(state.Size())
	}

	return held, err
}

// of is each file with one of these objects, in order.
func of(files map[string][]string, objects []string) []string {
	var found []string
	for _, object := range objects {
		found = append(found, files[object]...)
	}
	slices.Sort(found)

	return found
}

func sumOf(adds ...map[string]int) int {
	held := 0
	for _, some := range adds {
		sum, _ := total(some)
		held += sum
	}

	return held
}

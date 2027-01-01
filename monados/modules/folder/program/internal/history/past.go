// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in history.go.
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
	"time"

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

// past is how much all that was given holds, by the change that it was worked out for: as Git keeps
// it, and as the one pack of a copy, which is smaller and takes long, or none yet.
type past struct {
	Change string `json:"change"`
	Kept   int    `json:"kept"`
	Packed int    `json:"packed"`
}

// seen is the object of a large file as it was at a time, so that none reads it each minute.
type seen struct {
	Modified time.Time `json:"modified"`
	Object   string    `json:"object"`
	Size     int       `json:"size"`
}

// Past is how many bytes a copy of all that was given holds, once that is more than it may, or
// none.
func (history *History) Past(ctx context.Context) (int, error) {
	shared, err := history.tip(ctx, Shared)
	if err != nil || shared == "" {
		return 0, err
	}
	known, err := history.holdsPast(ctx, shared)
	if err != nil || known.Kept <= pastBytes {
		return 0, err
	}
	packed, err := history.packed(ctx, known)
	if packed <= pastBytes {
		packed = 0
	}

	return packed, err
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

// larges is the object of each large file of the folder, which it keeps.
func (history *History) larges(
	ctx context.Context,
	sizes map[string]int,
) (map[string]string, error) {
	file := filepath.Join(history.place, heavyFile)
	known, now := make(map[string]seen), make(map[string]seen)
	content, err := os.ReadFile(file)
	if err == nil && json.Unmarshal(content, &known) != nil {
		known = make(map[string]seen)
	}
	objects := make(map[string]string)
	for name, size := range sizes {
		if size < heavyBytes {
			continue
		}
		one, oneErr := history.sees(ctx, name, size, known[name])
		if oneErr != nil {
			return nil, oneErr
		}
		now[name], objects[name] = one, one.Object
	}
	if maps.Equal(known, now) {
		return objects, nil
	}
	content, err = json.Marshal(now)
	if err != nil {
		return nil, err
	}

	return objects, place.Write(file, content, ours)
}

// outgrown is the files to leave out so that a copy of all that the folder ever held stays small
// enough, and why one that the others have cannot be: each version of it is kept. A small one is
// never of them, or a folder would take no edit any more.
func (history *History) outgrown(
	ctx context.Context,
	sizes map[string]int,
	given map[string]giving,
) (large []string, why, err error) {
	objects, err := history.larges(ctx, sizes)
	if err != nil {
		return nil, nil, err
	}
	maps.DeleteFunc(objects, func(file, object string) bool { return given[file].object == object })
	adds, room, err := history.adds(ctx, slices.Collect(maps.Values(objects)))
	if err != nil {
		return nil, nil, err
	}
	news := make(map[string]int)
	sum := 0
	for file, object := range objects {
		if adds[object] > 0 {
			news[file] = adds[object]
			sum += adds[object]
		}
	}
	large = larger(news, sum, room, given)
	for _, file := range large {
		if _, isGiven := given[file]; isGiven {
			return large, fmt.Errorf("%w: each version of %s stays", ErrPast, file), nil
		}
	}

	return large, nil, nil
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
	sizes, err := history.sizes(ctx, "objectsize", objects)
	if err != nil {
		return err
	}
	maps.DeleteFunc(sizes, func(_ string, size int) bool { return size < heavyBytes })
	adds, room, err := history.adds(ctx, slices.Collect(maps.Keys(sizes)))
	if sum, _ := total(adds); err == nil && sum > room && sum > 0 {
		return ErrPast
	}

	return err
}

// adds is how many bytes each of these objects would add to all that was given, none for one that
// is there already, and how many it has room for. Near the limit it counts again, by a true pack:
// Git keeps a file that changed a little many times larger than a copy holds it.
func (history *History) adds(
	ctx context.Context,
	objects []string,
) (adds map[string]int, room int, err error) {
	if len(objects) == 0 {
		return nil, 0, nil
	}
	adds, err = history.sizes(ctx, "objectsize:disk", objects)
	if err != nil {
		return nil, 0, err
	}
	shared, err := history.tip(ctx, Shared)
	if err != nil || shared == "" {
		return adds, pastBytes, err
	}
	known, err := history.holdsPast(ctx, shared)
	if err != nil {
		return nil, 0, err
	}
	if sum, _ := total(adds); known.Kept+sum <= pastBytes {
		return adds, pastBytes - known.Kept, nil
	}
	held, err := history.each(ctx, shared)
	if err != nil {
		return nil, 0, err
	}
	for _, object := range held {
		delete(adds, object)
	}
	packed, err := history.packed(ctx, known)

	return adds, pastBytes - packed, err
}

// packed is how large the one pack of a copy is. It is made once for each change.
func (history *History) packed(ctx context.Context, known *past) (int, error) {
	if known.Packed > 0 {
		return known.Packed, nil
	}
	folder, err := os.MkdirTemp(history.drafts, drafts)
	if err != nil {
		return 0, fmt.Errorf("a pack of the history: %w", err)
	}
	_, err = history.git.Output(ctx, []byte(known.Change+"\n"), "-c", "pack.windowMemory=256m",
		"pack-objects", quiet, "--revs", "--delta-base-offset", filepath.Join(folder, "all"))
	if err == nil {
		var made []string
		made, err = filepath.Glob(filepath.Join(folder, "*.pack"))
		for _, file := range made {
			state, stateErr := os.Stat(file)
			if stateErr != nil {
				err = stateErr

				break
			}
			known.Packed += int(state.Size())
		}
	}
	if err = errors.Join(err, os.RemoveAll(folder)); err != nil {
		return 0, fmt.Errorf("how large a copy of the history is: %w", err)
	}

	return known.Packed, history.knows(known)
}

// holdsPast is what is known of all that was given, worked out by what the last change added.
func (history *History) holdsPast(ctx context.Context, shared string) (*past, error) {
	known := &past{}
	content, err := os.ReadFile(filepath.Join(history.place, pastFile))
	if err == nil && json.Unmarshal(content, known) != nil {
		known = &past{}
	}
	if known.Change == shared {
		return known, nil
	}
	more, err := history.used(ctx, shared, "^"+known.Change)
	if known.Change == "" || err != nil {
		known.Kept = 0
		more, err = history.used(ctx, shared)
	}
	if err != nil {
		return nil, err
	}
	known = &past{Change: shared, Kept: known.Kept + more}

	return known, history.knows(known)
}

func (history *History) knows(known *past) error {
	content, err := json.Marshal(known)
	if err != nil {
		return err
	}

	return place.Write(filepath.Join(history.place, pastFile), content, ours)
}

// sees is a large file as it is, by what was known of it: one that did not change is not read.
func (history *History) sees(
	ctx context.Context,
	file string,
	size int,
	known seen,
) (seen, error) {
	const settled = 2 * time.Second

	state, err := os.Stat(filepath.Join(history.folder, file))
	if err != nil {
		return seen{}, err
	}
	if known.Size == size && known.Modified.Equal(state.ModTime()) &&
		time.Since(state.ModTime()) > settled {
		if has, hasErr := history.Has(ctx, known.Object); has || hasErr != nil {
			return known, hasErr
		}
	}
	object, err := history.git.Text(
		ctx,
		hashObject,
		"-w",
		"--",
		filepath.Join(history.folder, file),
	)
	if err != nil {
		return seen{}, fmt.Errorf(about, file, err)
	}

	return seen{Modified: state.ModTime(), Object: object, Size: size}, nil
}

// sizes is one size of each of these objects, as Git names it.
func (history *History) sizes(
	ctx context.Context,
	kind string,
	objects []string,
) (map[string]int, error) {
	told, err := history.git.Output(ctx, []byte(strings.Join(objects, "\n")+"\n"), show,
		"--batch-check=%(objectname) %("+kind+")")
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

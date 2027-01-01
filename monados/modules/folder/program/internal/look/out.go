// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

// Holds is the state that a device goes out of: the last change that the others are given
// or, in a folder with no history yet, what it holds now.
func (look *Look) Holds(ctx context.Context) (state string, begun bool, err error) {
	now, err := look.finds(ctx)
	if err != nil {
		return "", false, err
	}
	if now.tips.Shared == "" {
		return now.here, false, nil
	}

	return now.tips.Shared, true, nil
}

// PutsOut puts a device out, with what these files get, and none for one that goes. It is the
// change that says so, or none in a folder with no history yet: that one only loses them.
func (look *Look) PutsOut(
	ctx context.Context,
	name string,
	files map[string][]byte,
) (string, error) {
	now, err := look.finds(ctx)
	if err != nil {
		return "", err
	}
	if now.tips.Shared == "" {
		return "", look.clears(ctx, now.here, files)
	}
	if failed := look.Tells(ctx, files, look.Host+" puts "+name+" out"); failed != nil {
		return "", failed
	}
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return "", err
	}

	return tips.Shared, nil
}

// Went is the change that put a device out, or none for one that is in, or never was. One with
// no file in devices/ is known by its machine.
func (look *Look) Went(ctx context.Context, name string) (string, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" {
		return "", err
	}
	files, err := look.History.Files(ctx, tips.Shared)
	if err != nil {
		return "", err
	}
	for _, file := range []string{device.Place(name), "hosts/" + name + "/host.nix"} {
		if slices.Contains(files, file) {
			return "", nil
		}
		change, lostErr := look.lost(ctx, file, tips.Shared)
		if lostErr != nil || change != "" {
			return change, lostErr
		}
	}

	return "", nil
}

// Wrote says whether a device could ever sign changes: one that is stolen may say of itself that
// it never did.
func (look *Look) Wrote(ctx context.Context, name string) (bool, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" {
		return false, err
	}
	file := device.Place(name)
	written, _, err := look.History.Written(ctx, file, tips.Shared)
	if err != nil {
		return false, err
	}
	var versions []string
	for _, wrote := range written {
		if wrote[file] != "" {
			versions = append(versions, wrote[file])
		}
	}
	contents, err := look.History.Blobs(ctx, versions)
	for _, content := range contents {
		if device.Kind(content) == device.Writes {
			return true, err
		}
	}

	return false, err
}

// ours is the change by which this machine put a device out, or none when another did: that one may
// hold more.
func (look *Look) ours(ctx context.Context, name string) (string, error) {
	out, err := look.Went(ctx, name)
	if err != nil || out == "" {
		return "", err
	}
	signs, err := look.History.Signs(ctx, []string{out})
	if err != nil || signs[out] != rights.Fingerprint(look.Own.Signs) {
		return "", err
	}

	return out, nil
}

// Past is the folder as this machine shared it before a time.
type Past struct {
	// State is that, or none that it knows.
	State string
	// Files is each that is not as it was then. What the change that put a device out did is no
	// news.
	Files []string
	// IsWrong says that the clock of this machine went back before then, so there may be more files
	// than changed since.
	IsWrong bool
}

// Since is what changed in the folder since a time, when a device went out.
func (look *Look) Since(ctx context.Context, then time.Time, name string) (*Past, error) {
	state, isWrong, err := look.History.At(ctx, then)
	past := &Past{IsWrong: isWrong, State: state}
	if err != nil || state == "" {
		return past, err
	}
	here, err := look.History.Here(ctx)
	if err != nil {
		return nil, err
	}
	out, err := look.ours(ctx, name)
	if err != nil {
		return nil, err
	}
	past.Files, err = look.History.Changed(ctx, state, here)
	if err != nil || out == "" {
		return past, err
	}
	first, firstErr := look.History.Changed(ctx, state, out+"~1")
	later, laterErr := look.History.Changed(ctx, out, here)
	past.Files = slices.DeleteFunc(past.Files, func(file string) bool {
		isIts := file == device.Place(name) || strings.HasPrefix(file, "hosts/"+name+"/")

		return !slices.Contains(later, file) && (isIts || !slices.Contains(first, file))
	})

	return past, errors.Join(firstErr, laterErr)
}

// own adds the files that a change wrote: of a join, only the ones that none of its parents holds.
func (look *Look) own(
	ctx context.Context,
	line []string,
	wrote map[string]string,
	touched map[string]bool,
) error {
	const second = 2

	for _, parent := range line[min(second, len(line)):] {
		differs, err := look.History.Changed(ctx, parent, line[0])
		if err != nil {
			return err
		}
		maps.DeleteFunc(wrote, func(file, _ string) bool { return !slices.Contains(differs, file) })
	}
	for file := range wrote {
		touched[file] = true
	}

	return nil
}

// lost is the last of the changes that took a file away, or none. A join that one of its
// parents already lacks it by only carries that: what came before the join may be the work of
// the device itself.
func (look *Look) lost(ctx context.Context, file string, changes ...string) (string, error) {
	written, _, err := look.History.Written(ctx, file, changes...)
	if err != nil {
		return "", err
	}
	walk, err := look.History.Walk(ctx, changes...)
	for _, line := range slices.Backward(walk) {
		object, wrote := written[line[0]][file]
		if !wrote || object != "" {
			continue
		}
		took := make(map[string]bool)
		if err = look.own(ctx, line, written[line[0]], took); err != nil || took[file] {
			return line[0], err
		}
	}

	return "", err
}

// clears takes the files out of the folder itself. The one of the device goes last: after a
// cut the same word finds it, and ends the work.
func (look *Look) clears(ctx context.Context, here string, files map[string][]byte) error {
	seen, err := look.remember()
	if err != nil {
		return err
	}
	gets, err := look.History.With(ctx, here, files)
	if err != nil {
		return err
	}
	if err = look.fits(ctx, seen, look.Host, gets); err != nil {
		return explained(err)
	}
	written := maps.Clone(files)
	maps.DeleteFunc(written, func(_ string, content []byte) bool { return content == nil })
	if gets, err = look.History.With(ctx, here, written); err != nil {
		return err
	}
	if err = look.arrival().Alone(ctx, here, gets); err != nil {
		return explained(err)
	}
	maps.DeleteFunc(files, func(_ string, content []byte) bool { return content != nil })
	for _, file := range slices.Backward(slices.Sorted(maps.Keys(files))) {
		if failed := look.drops(file); failed != nil {
			return failed
		}
	}

	return place.Settle(look.Folder)
}

// drops takes away a file, and the folders that it leaves empty.
func (look *Look) drops(file string) error {
	if look.Step != nil {
		if err := look.Step(); err != nil {
			return err
		}
	}
	err := os.Remove(filepath.Join(look.Folder, file))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	folder := path.Dir(file)
	for folder != "." && os.Remove(filepath.Join(look.Folder, folder)) == nil {
		folder = path.Dir(folder)
	}

	return nil
}

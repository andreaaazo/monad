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

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

// Parting is the word of its owner that a device goes out.
type Parting struct {
	// Files are the ones that change then, with no content for one that goes.
	Files map[string][]byte
	Name  string
	// Anyway says that someone else may have had it. Then it goes whatever the folder makes without
	// it, as they may have written just that.
	Anyway bool
}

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

// PutsOut puts a device out. It is the change that says so, or none in a folder with no history
// yet: that one only loses its files. When it and another put each other out, and it went already,
// no change says it: what it gave last is let go, or the question on the two would never end.
func (look *Look) PutsOut(ctx context.Context, out *Parting) (string, error) {
	now, err := look.finds(ctx)
	if err != nil {
		return "", err
	}
	if now.tips.Shared == "" {
		return "", parted(look.putsOutAlone(ctx, now.here, out))
	}
	err = look.writes(ctx, now, out.Files, look.Host+" puts "+out.Name+" out", out.Anyway)
	if err != nil {
		return "", parted(err)
	}
	err = look.letsGo(ctx, now, out.Name)
	if err != nil {
		return "", err
	}
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return "", err
	}

	return tips.Shared, nil
}

// putsOutAlone is the same for a folder with no history yet.
func (look *Look) putsOutAlone(ctx context.Context, here string, out *Parting) error {
	if !out.Anyway {
		if err := look.stand(ctx, here, out.Files); err != nil {
			return err
		}
	}

	return look.clears(ctx, here, out.Files)
}

// parted is explained, for a put-out: a switch would build what the one that goes may have
// written.
func parted(err error) error {
	if clash, isClash := errors.AsType[*history.ClashError](err); isClash &&
		!slices.ContainsFunc(clash.Files, isDevice) {
		return &StayError{Why: "you are writing in " + strings.Join(clash.Files, ", ") +
			" too, and no switch before this may keep it, as it would build what is in your " +
			"folder now. Copy your words elsewhere, take them back with git restore, and type " +
			"this again"}
	}

	return explained(err)
}

// letsGo lets go of what a device gave last, when all that it leaves is the question on it and a
// rival. Else it may hold what others wrote, and nobody else brought here: that still comes in.
// What does not read, or is more than a look reads at once, stays too, and stops no put-out: a
// thief may have written it for that.
func (look *Look) letsGo(ctx context.Context, now *change, name string) error {
	given, err := look.History.Others(ctx)
	if err != nil || given[name] == "" {
		return err
	}
	last := &taking{from: name, now: now, some: look.Limits.Read, tip: given[name]}
	if _, isRival := errors.AsType[*rights.RivalError](look.asksOf(ctx, last)); !isRival {
		return ctx.Err()
	}

	return look.History.Forgets(ctx, name)
}

// asksOf is why the last change of a device is not taken, as the question on it and a rival, or
// none. It reads no more than a look does.
func (look *Look) asksOf(ctx context.Context, last *taking) error {
	if err := look.History.Weigh(ctx, last.tip); err != nil {
		return err
	}
	left, err := look.History.Reads(ctx, last.tip, last.now.tips.Shared, last.some)
	if err != nil || left > 0 {
		return err
	}
	count, err := look.History.Count(ctx, holds(last.now.tips, last)...)
	if err != nil || count > look.Limits.Hold {
		return err
	}
	held, err := look.read(ctx, last.now, last.tip)
	if err != nil {
		return err
	}
	_, err = held.Pick(ctx)

	return err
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

// Givers is each other device that signed what came in since a change, by its name.
func (look *Look) Givers(ctx context.Context, since, until string) ([]string, error) {
	if since == "" || since == until {
		return nil, nil
	}
	walk, err := look.History.Walk(ctx, until, "^"+since)
	if err != nil {
		return nil, err
	}
	changes := make([]string, 0, len(walk))
	for _, line := range walk {
		changes = append(changes, line[0])
	}
	signs, err := look.History.Signs(ctx, changes)
	if err != nil {
		return nil, err
	}
	now, then, err := look.keysOfBoth(ctx, until, since)
	givers := make(map[string]bool)
	for _, change := range changes {
		if signs[change] != rights.Fingerprint(look.Own.Signs) {
			givers[whose(signs[change], now, then)] = true
		}
	}

	return slices.Sorted(maps.Keys(givers)), err
}

// Versions is each one that the history holds of the file of a device: a stolen one may say of
// itself what it was not.
func (look *Look) Versions(ctx context.Context, name string) ([][]byte, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" {
		return nil, err
	}
	file := device.Place(name)
	written, _, err := look.History.Written(ctx, file, tips.Shared)
	if err != nil {
		return nil, err
	}
	var versions []string
	for _, wrote := range written {
		if wrote[file] != "" {
			versions = append(versions, wrote[file])
		}
	}
	contents, err := look.History.Blobs(ctx, versions)

	return slices.Collect(maps.Values(contents)), err
}

// Touched is each file of a state that the changes of these keys wrote, also by the word of
// another that quotes one.
func (look *Look) Touched(ctx context.Context, state string, keys []string) ([]string, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" || len(keys) == 0 {
		return nil, err
	}
	walk, err := look.signed(ctx, tips.Shared, keys)
	if err != nil {
		return nil, err
	}
	written, _, err := look.History.Written(ctx, ":/", tips.Shared)
	if err != nil {
		return nil, err
	}
	touched := make(map[string]bool)
	for _, line := range walk {
		if err == nil {
			err = look.own(ctx, line, written[line[0]], touched)
		}
	}
	if err != nil {
		return nil, err
	}
	files, err := look.History.Files(ctx, state)

	return slices.DeleteFunc(files, func(file string) bool { return !touched[file] }), err
}

// signed is each change up to a last one that one of these keys signed, or that quotes one of them,
// with its parents.
func (look *Look) signed(ctx context.Context, last string, keys []string) ([][]string, error) {
	names := make(map[string]bool)
	for _, key := range keys {
		names[rights.Fingerprint(key)] = true
	}
	delete(names, "")
	walk, err := look.History.Walk(ctx, last)
	if err != nil {
		return nil, err
	}
	changes := make([]string, 0, len(walk))
	for _, line := range walk {
		changes = append(changes, line[0])
	}
	signs, err := look.History.Signs(ctx, changes)
	if err != nil {
		return nil, err
	}
	_, quotes, err := look.History.Written(ctx, ":/", last)

	return slices.DeleteFunc(walk, func(line []string) bool {
		return !names[signs[line[0]]] && !names[quotes[line[0]].Key]
	}), err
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
	written := maps.Clone(files)
	maps.DeleteFunc(written, func(_ string, content []byte) bool { return content == nil })
	gets, err := look.History.With(ctx, here, written)
	if err == nil {
		err = look.arrival().Alone(ctx, here, gets)
	}
	if err != nil {
		return err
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

// stand is why a folder with no history cannot be one with these files, or nothing.
func (look *Look) stand(ctx context.Context, here string, files map[string][]byte) error {
	seen, err := look.remember()
	if err != nil {
		return err
	}
	gets, err := look.History.With(ctx, here, files)
	if err != nil {
		return err
	}

	return look.fits(ctx, seen, look.Host, gets)
}

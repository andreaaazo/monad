// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package arrival brings a change into the folder while its owner may be writing there. It
// writes over nothing: what stands in the place of a new file comes out whole, and an edit
// that comes out goes back in, joined.
//
//nolint:gosec,maintidx,wrapcheck // The history and the folder name what they are about.
package arrival

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	folders    = 0o755
	private    = 0o600
	plain      = 0o644
	executable = 0o755
	tries      = 9

	aFolder = "a folder"
)

var errEdit = errors.New("an edit writes the same lines")

// Arrival is the way of a change into a folder.
type Arrival struct {
	// History is the one of the folder.
	History *history.History
	// Step is told before each step that a power cut, or an edit, may meet. Only a test sets
	// it, to be both.
	Step func() error
	// Folder is the one of the owner.
	Folder string
	// State is where the program works.
	State string
}

// landing is one file on its way: the draft waits beside it, since a rename leaves neither
// the disk nor the folder. What was seen is the last content of the draft that somebody
// answers for, by its object, and the older edits are those that were joined: they are in the
// file alone.
type landing struct {
	*Arrival
	*history.Move

	file  string
	draft string
	seen  string
	older [][]byte
}

// Bring makes the folder hold what a change and the edit of the owner make together, then
// gives the change to the others. On a ClashError the owner wrote the same lines meanwhile:
// theirs stay, and the change is not taken.
func (arrival *Arrival) Bring(ctx context.Context, change, was, gets string) error {
	err := arrival.step()
	if err == nil {
		err = arrival.History.Arrive(ctx, change, was, gets)
	}
	if err != nil {
		return err
	}

	return arrival.End(ctx)
}

// End ends the arrival that a cut left half made, or does nothing. A stop waits for its end:
// the owner never finds half a change. One that meets an edit on its way is taken out again
// whole: half of it would pass for what the owner wrote.
func (arrival *Arrival) End(ctx context.Context) error {
	ctx = context.WithoutCancel(ctx)

	coming, err := arrival.History.Arriving(ctx)
	if err != nil || coming == nil {
		return err
	}
	clash, err := arrival.land(ctx, coming.Was, coming.Gets)
	if err != nil {
		return err
	}
	if len(clash) == 0 {
		return arrival.History.Arrived(ctx, coming.Change)
	}
	if _, err = arrival.land(ctx, coming.Gets, coming.Was); err != nil {
		return err
	}

	if failed := arrival.History.Leave(ctx); failed != nil {
		return failed
	}

	return &history.ClashError{Files: clash, Theirs: coming.Change}
}

// land brings each file from one state to another, and names those that the owner wrote
// meanwhile. What came out of each place goes at the end alone, read once more: a program that
// opened the file before may still be writing there. A folder that gives its place to a file
// goes before that one comes.
func (arrival *Arrival) land(ctx context.Context, from, until string) ([]string, error) {
	moves, err := arrival.History.Moves(ctx, from, until)
	if err != nil {
		return nil, err
	}

	landed := make([]*landing, 0, len(moves))
	for _, move := range moves {
		file := filepath.Join(arrival.Folder, move.File)
		landed = append(landed, &landing{
			Arrival: arrival, Move: &move, file: file,
			draft: place.Beside(file),
		})
	}
	var clash []string
	for _, part := range parted(landed) {
		for _, does := range []func(*landing, context.Context) error{
			(*landing).place, (*landing).close,
		} {
			met, failed := each(ctx, part, does)
			if failed != nil {
				return nil, failed
			}
			clash = append(clash, met...)
		}
	}

	return clash, arrival.step()
}

func (arrival *Arrival) step() error {
	if arrival.Step == nil {
		return nil
	}

	return arrival.Step()
}

// aside is what a cut left beside the file: it may be an edit that nobody has read.
func (one *landing) aside() ([][]byte, error) {
	content, err := os.ReadFile(one.draft)
	if isGone(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return [][]byte{content}, nil
}

// back gives the place again to what came out of it. When the owner wrote over what was put
// there, that stands: what came out is older, and is left to be joined.
func (one *landing) back(put, out []byte) ([][]byte, error) {
	if err := place.Swap(one.draft, one.file); err != nil {
		return nil, again(err)
	}
	stood, err := os.ReadFile(one.draft)
	if err != nil || bytes.Equal(stood, put) {
		return nil, err
	}

	return [][]byte{out}, again(place.Swap(one.draft, one.file))
}

// blend joins an edit with what comes, and with the older ones that came out of the place,
// as often as the owner writes again meanwhile: nothing is written over unread. When they
// meet, the older ones are kept for the owner: they are in no file.
func (one *landing) blend(ctx context.Context, older [][]byte) error {
	err := errEdit
	if one.joins() {
		older, err = one.turns(ctx, older)
	}
	if errors.Is(err, errEdit) {
		for _, edit := range older {
			if failed := one.keep(ctx, edit); failed != nil {
				return failed
			}
		}
	}

	return err
}

// came looks at what stood in the place of the new content: an edit goes back and is joined,
// and a folder that the owner put there goes back as it is. The rest waits for the end.
func (one *landing) came(ctx context.Context) error {
	if one.From == "" {
		return one.drop()
	}
	out, err := os.ReadFile(one.draft)
	switch {
	case isGone(err):
		return nil
	case errors.Is(err, syscall.EISDIR):
		gives := place.Swap
		if one.To == "" {
			gives = os.Rename
		}
		if err = gives(one.draft, one.file); err == nil {
			err = errEdit
		}

		return again(err)
	case err != nil:
		return err
	default:
	}
	one.seen = name(out)
	if one.seen != one.From && one.seen != one.To {
		return one.returns(ctx, out)
	}

	return nil
}

// close takes away what came out of the place, once nobody writes there any more. What was
// written since it was read is an edit that came out as well.
func (one *landing) close(ctx context.Context) error {
	for range tries {
		out, err := os.ReadFile(one.draft)
		if isGone(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if name(out) == one.seen {
			return errors.Join(one.holds(ctx), one.drop())
		}
		one.seen = name(out)
		if failed := one.returns(ctx, out); failed != nil {
			return failed
		}
	}

	return errEdit
}

// drop takes away what waits beside the file, and the folders that a file which goes leaves
// empty.
func (one *landing) drop() error {
	err := os.Remove(one.draft)
	if isGone(err) {
		err = nil
	}
	if err == nil && one.To == "" {
		one.prune()
	}

	return err
}

// empties takes away a folder in the place of the file that holds folders alone: no history has
// one,
// so nothing else tells of it. One with anything else in it stays whole.
func (one *landing) empties() error {
	var empty []string
	err := filepath.WalkDir(one.file, func(where string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			empty = nil

			return fs.SkipAll
		}
		empty = append(empty, where)

		return nil
	})
	if err != nil {
		return again(err)
	}
	for _, folder := range slices.Backward(empty) {
		if os.Remove(folder) != nil {
			break
		}
	}

	return nil
}

// holds keeps each edit that was joined and that the file no longer has: a program that still
// had the old content wrote over it, and nobody has seen it.
func (one *landing) holds(ctx context.Context) error {
	if len(one.older) == 0 {
		return nil
	}
	base, err := one.History.Blob(ctx, one.From)
	if err != nil {
		return err
	}
	now, err := os.ReadFile(one.file)
	if err != nil {
		now, err = nil, nil
	}
	for _, edit := range one.older {
		both, meetErr := one.meet(ctx, history.Neither, now, base, edit)
		if errors.Is(meetErr, errEdit) || meetErr == nil && !bytes.Equal(both, now) {
			meetErr = one.keep(ctx, edit)
		}
		err = errors.Join(err, meetErr)
	}

	return err
}

// join is an edit with what comes, or errEdit when they meet, and with the lines of older
// edits. An older one that it wrote over is kept for the owner: they may have seen neither.
func (one *landing) join(ctx context.Context, mine []byte, older [][]byte) ([]byte, error) {
	base, err := one.History.Blob(ctx, one.From)
	if err != nil {
		return nil, err
	}
	comes, err := one.History.Blob(ctx, one.To)
	if err != nil {
		return nil, err
	}
	joined, err := one.meet(ctx, history.Neither, mine, base, comes)
	if err != nil {
		return nil, err
	}
	for _, edit := range older {
		both, meetErr := one.meet(ctx, history.Neither, joined, base, edit)
		if errors.Is(meetErr, errEdit) {
			meetErr = one.keep(ctx, edit)
			both = joined
		}
		if meetErr != nil {
			return nil, meetErr
		}
		joined = both
	}

	return joined, nil
}

// joins says whether an edit of this file can be joined with what comes: a file that is new,
// that goes, or that a program writes whole, cannot.
func (one *landing) joins() bool {
	return one.From != "" && one.To != "" && path.Ext(one.file) != ".json" &&
		one.File != history.Lock
}

// keep holds an edit that is nowhere else for its owner.
func (one *landing) keep(ctx context.Context, edit []byte) error {
	now, err := object(one.file)
	if err != nil || slices.Contains([]string{one.From, one.To, now}, name(edit)) {
		return err
	}

	_, err = one.History.Keep(ctx, history.Aside, one.File, edit)

	return err
}

// leave takes away what waits beside a file that stays as the owner wrote it.
func (one *landing) leave(ctx context.Context) error {
	left, err := one.aside()
	if err != nil {
		return err
	}
	for _, edit := range left {
		err = errors.Join(err, one.keep(ctx, edit))
	}
	if err != nil {
		return err
	}

	return one.drop()
}

// meet is two contents that come from one base, together.
func (one *landing) meet(
	ctx context.Context,
	side history.Side,
	mine, base, theirs []byte,
) (joined []byte, err error) {
	folder, err := os.MkdirTemp(one.State, "index-*")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(folder)) }()

	files := make([]string, 0, tries)
	for version, content := range [][]byte{mine, base, theirs} {
		file := filepath.Join(folder, strconv.Itoa(version))
		if failed := os.WriteFile(file, content, private); failed != nil {
			return nil, failed
		}
		files = append(files, file)
	}
	joined, whole, err := one.History.Blend(ctx, side, files[0], files[1], files[2])
	if err == nil && !whole {
		err = errEdit
	}

	return joined, err
}

// meets does one part of the way of a file, and says whether an edit stands in it.
func (one *landing) meets(
	ctx context.Context,
	does func(*landing, context.Context) error,
) (met bool, err error) {
	err = one.step()
	if err == nil {
		err = does(one, ctx)
	}
	if errors.Is(err, errEdit) {
		return true, one.leave(ctx)
	}

	return false, err
}

func (one *landing) mode() fs.FileMode {
	if strings.HasSuffix(one.Mode, "755") {
		return executable
	}

	return plain
}

// place gives the file its new content, or takes it away.
func (one *landing) place(ctx context.Context) error {
	now, err := one.stands()
	if err != nil {
		return err
	}
	switch now {
	case one.To:
		if one.From == one.To {
			return os.Chmod(one.file, one.mode())
		}
	case one.From:
		if failed := one.put(ctx); failed != nil {
			return failed
		}
	default:
		older, failed := one.aside()
		if failed != nil {
			return failed
		}

		return one.blend(ctx, older)
	}

	return one.came(ctx)
}

// prune takes away the folders that a file left empty: a machine is a folder, and an empty
// one is a machine that does not evaluate.
func (one *landing) prune() {
	for folder := path.Dir(one.File); folder != "."; folder = path.Dir(folder) {
		if os.Remove(filepath.Join(one.Folder, folder)) != nil {
			return
		}
	}
}

// put prepares the new content beside the file, whole on the disk, then gives it the place.
// With no new content, the file goes there itself. What a cut left there is read first.
func (one *landing) put(ctx context.Context) error {
	if err := one.leave(ctx); err != nil {
		return err
	}
	gives := place.Swap
	if one.From == "" {
		gives = os.Link
	}
	if one.To == "" {
		gives = func(draft, file string) error { return os.Rename(file, draft) }
	} else {
		content, err := one.History.Blob(ctx, one.To)
		if err != nil {
			return err
		}
		if err = os.MkdirAll(filepath.Dir(one.file), folders); err != nil {
			return again(err)
		}
		if failed := place.Write(one.draft, content, one.mode()); failed != nil {
			return failed
		}
	}

	return one.steps(func() error { return again(gives(one.draft, one.file)) })
}

// returns gives the place again to an edit that came out of it, joined with what comes.
func (one *landing) returns(ctx context.Context, edit []byte) error {
	if one.To == "" {
		if err := again(os.Link(one.draft, one.file)); err != nil {
			return err
		}

		return errEdit
	}
	put, err := one.History.Blob(ctx, one.To)
	if err != nil {
		return err
	}
	older, err := one.back(put, edit)
	if err != nil {
		return err
	}

	return one.blend(ctx, older)
}

// stands is the object of what is in the place of the file, or none.
func (one *landing) stands() (string, error) {
	now, err := object(one.file)
	if now != aFolder || one.To == "" {
		return now, err
	}
	err = one.empties()
	if err != nil {
		return "", err
	}

	return object(one.file)
}

// steps does one step between two moments at which a test may cut, or write.
func (one *landing) steps(does func() error) error {
	err := one.step()
	if err == nil {
		err = does()
	}
	if err == nil {
		err = one.step()
	}

	return err
}

// trade puts a content in the place of the file, and is what came out of it.
func (one *landing) trade(content []byte) ([]byte, error) {
	err := place.Write(one.draft, content, one.mode())
	if err == nil {
		err = one.steps(func() error { return again(place.Swap(one.draft, one.file)) })
	}
	if err != nil {
		return nil, err
	}

	return os.ReadFile(one.draft)
}

// turn puts the edit of now in its place, joined, and says whether that stands. When the
// owner wrote again it does not, and an edit may have come out.
func (one *landing) turn(
	ctx context.Context,
	older [][]byte,
) (stands bool, out [][]byte, err error) {
	mine, err := os.ReadFile(one.file)
	if err != nil {
		return false, nil, errEdit
	}
	joined, err := one.join(ctx, mine, older)
	if err != nil {
		return false, nil, err
	}
	came, err := one.trade(joined)
	if err != nil {
		return false, nil, err
	}
	one.seen = name(came)
	if bytes.Equal(came, mine) {
		return true, nil, nil
	}
	out, err = one.back(joined, came)

	return false, out, err
}

// turns joins the edit of now until it stands. It gives back the older edits that were not
// joined, those that came out on the way with them.
func (one *landing) turns(ctx context.Context, older [][]byte) ([][]byte, error) {
	for range tries {
		stands, out, err := one.turn(ctx, older)
		if err != nil {
			return older, err
		}
		if stands {
			one.older = append(one.older, older...)

			return nil, nil
		}
		older = append(older, out...)
	}

	return older, errEdit
}

// again says that the owner made, moved or took away the file at this very moment.
func again(err error) error {
	for _, moved := range []error{fs.ErrExist, fs.ErrNotExist, syscall.EISDIR, syscall.ENOTDIR} {
		if errors.Is(err, moved) {
			return errEdit
		}
	}

	return err
}

// each does one part of the way of every file, and names those in which an edit stands.
func each(
	ctx context.Context,
	landed []*landing,
	does func(*landing, context.Context) error,
) ([]string, error) {
	var clash []string
	for _, one := range landed {
		met, err := one.meets(ctx, does)
		if err != nil {
			return nil, fmt.Errorf("%s does not come into the folder: %w", one.File, err)
		}
		if met {
			clash = append(clash, one.File)
		}
	}

	return clash, nil
}

// parted is the files of a folder whose place another file takes, then all the others.
func parted(landed []*landing) [][]*landing {
	comes := make(map[string]bool)
	for _, one := range landed {
		comes[one.File] = one.To != ""
	}
	var first, others []*landing
	for _, one := range landed {
		folder := path.Dir(one.File)
		for folder != "." && !comes[folder] {
			folder = path.Dir(folder)
		}
		if one.To == "" && folder != "." {
			first = append(first, one)
		} else {
			others = append(others, one)
		}
	}

	return [][]*landing{first, others}
}

// name is the object that Git makes of a content.
func name(content []byte) string {
	sum := sha256.Sum256(append(fmt.Appendf(nil, "blob %d\x00", len(content)), content...))

	return hex.EncodeToString(sum[:])
}

// object is the name of what a file holds, or none when there is no file.
func object(file string) (string, error) {
	content, err := os.ReadFile(file)
	switch {
	case err == nil:
		return name(content), nil
	case isGone(err):
		return "", nil
	case errors.Is(err, syscall.EISDIR):
		return aFolder, nil
	default:
		return "", err
	}
}

// isGone says that there is no file, nor the folder that it was in.
func isGone(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

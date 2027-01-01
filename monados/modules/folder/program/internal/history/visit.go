// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in history.go.
package history

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Held is the file that a look, and a command that changes the folder, keeps to itself beside the
// history.
const Held = "held"

// ErrFull says that a history takes no more: what a device sends, joined or not, stays.
var ErrFull = errors.New("the history of the folder holds 1 GiB: it takes no more")

// Give becomes the program that gives another device what is under Shared, and nothing
// else that the history holds. Its environment names no protocol, so it speaks the first
// one, that refuses what is not shown even to who knows its name.
func (history *History) Give() error {
	git, err := exec.LookPath(history.git.Name)
	if err != nil {
		return fmt.Errorf("git: %w", err)
	}
	words := slices.Concat([]string{history.git.Name}, history.git.Words, []string{
		"-c", "uploadpack.hideRefs=HEAD", "-c", "uploadpack.hideRefs=refs",
		"-c", "uploadpack.hideRefs=!" + Shared, "upload-pack", "--strict", "--timeout=20",
		history.place,
	})

	return syscall.Exec(git, words, history.git.Environment)
}

// Given is the last change that is under a name, or none.
func (history *History) Given(ctx context.Context, name string) (string, error) {
	return history.tip(ctx, name)
}

// Has says whether the history holds a change, joined or not.
func (history *History) Has(ctx context.Context, change string) (bool, error) {
	return history.git.Answers(ctx, show, "-e", change)
}

// Take keeps, under the name of another device, what it gives at an address. The ssh is
// the words that reach it. Cut in the middle, it changes nothing: the next one clears the
// half that came. One runs at a time.
func (history *History) Take(ctx context.Context, name, address, ssh string) (err error) {
	err = errors.Join(history.halves(), history.Takes(ctx))
	if err != nil {
		return err
	}
	release, err := place.Hold(filepath.Join(history.place, taking))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()

	_, err = history.git.With("GIT_SSH_COMMAND="+ssh, "GIT_SSH_VARIANT=ssh").
		Text(ctx, fetches("ssh", address, Shared, Met+name)...)

	return err
}

// fetches is the words that take a name of another history, by one way alone, into this one.
func fetches(way, from, name, into string) []string {
	return []string{
		"-c", "protocol.version=0", "-c", "fetch.fsckObjects=true", "-c", "protocol.allow=never",
		"-c", "protocol." + way + ".allow=always", fetch, quiet, "--no-auto-maintenance",
		noTags, noTrace, from, "+" + name + ":" + into,
	}
}

// Forgets lets go of the last change that a device gave.
func (history *History) Forgets(ctx context.Context, name string) error {
	return history.move(ctx, "delete "+Met+name)
}

// Full is ErrFull once the history may take no more, also without what nothing names. One that
// cannot be cleared, as with a name that does not read, is full all the same, and says why. Who
// asks
// holds the folder.
func (history *History) Full(ctx context.Context) error {
	return history.fills(ctx, history.clears)
}

// Takes is Full for who does not hold the folder. While another program does, as a look that names
// at
// its end what it made, nothing goes: that one clears it.
func (history *History) Takes(ctx context.Context) error {
	return history.fills(ctx, func(ctx context.Context) error {
		release, err := place.Alone(filepath.Join(history.drafts, Held))
		if errors.Is(err, place.ErrHeld) {
			return nil
		}
		if err != nil {
			return err
		}

		return errors.Join(history.clears(ctx), release())
	})
}

func (history *History) fills(ctx context.Context, clears func(ctx context.Context) error) error {
	const most = 1 << 30

	held, err := history.weighs()
	if err != nil || held < most {
		return err
	}
	failed := clears(ctx)
	held, err = history.weighs()
	if err != nil || held < most {
		return err
	}

	return errors.Join(ErrFull, failed)
}

// clears takes away what no name, log or index holds, as each state of a file that grew while the
// looks went by. What is younger than an hour stays: a program may be about to name it. So does all
// of it while the owner types a commit, or is amid a merge, and while a device gives something.
//
// A stop leaves half of it: a change that is there may lack its files. Who makes one again writes
// them too, but not remade, which trusts what it finds: so that goes first.
func (history *History) clears(ctx context.Context) (err error) {
	release, err := place.Alone(filepath.Join(history.place, taking))
	if errors.Is(err, place.ErrHeld) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()

	isAtWork, err := history.isAtWork()
	if err != nil || isAtWork {
		return err
	}
	err = os.Remove(filepath.Join(history.place, again))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	err = history.unpacks(ctx)
	if err == nil {
		_, err = history.git.Text(ctx, "prune", "--expire="+hourAgo)
	}
	if err != nil {
		return fmt.Errorf("what nothing names in the history: %w", err)
	}

	return nil
}

// halves takes away what each visit left that was cut in the middle, once none is at work.
func (history *History) halves() error {
	release, err := place.Hold(filepath.Join(history.place, taking))
	if err != nil {
		return err
	}
	halves, err := filepath.Glob(filepath.Join(history.place, objects, packs, "tmp_pack_*"))
	for _, half := range halves {
		err = errors.Join(err, os.Remove(half))
	}
	if err = errors.Join(err, release()); err != nil {
		return fmt.Errorf("the half of a visit: %w", err)
	}

	return nil
}

// isAtWork says whether the owner types a commit, or is amid a merge or the like, here or in a
// worktree of theirs.
func (history *History) isAtWork() (bool, error) {
	for _, mark := range append(midways(), "*"+locked, "MERGE_AUTOSTASH", "rebase-apply") {
		here, err := filepath.Glob(filepath.Join(history.place, mark))
		elsewhere, otherErr := filepath.Glob(filepath.Join(history.place, "worktrees", "*", mark))
		if err = errors.Join(err, otherErr); err != nil || len(here)+len(elsewhere) > 0 {
			return err == nil, err
		}
	}

	return false, nil
}

// unpacks takes apart the pack in which Git puts what nothing names, as after many commits by hand:
// a prune leaves each pack as it is. A large file goes into the new one as it is, as a look has not
// the memory to compare two.
func (history *History) unpacks(ctx context.Context) error {
	apart, err := filepath.Glob(filepath.Join(history.place, objects, packs, "*.mtimes"))
	if err != nil || len(apart) == 0 {
		return err
	}
	_, err = history.git.Text(ctx, "-c", "core.bigFileThreshold=1m", "repack", quiet, "-A", "-d",
		"--unpack-unreachable="+hourAgo)

	return err
}

// weighs is how many bytes the history holds. What goes meanwhile, as a draft of Git, weighs
// nothing.
func (history *History) weighs() (held int64, err error) {
	err = filepath.WalkDir(history.place, func(_ string, entry fs.DirEntry, walkErr error) error {
		if walkErr == nil && entry.Type().IsRegular() {
			var state fs.FileInfo
			if state, walkErr = entry.Info(); walkErr == nil {
				held += state.Size()
			}
		}
		if errors.Is(walkErr, fs.ErrNotExist) {
			return nil
		}

		return walkErr
	})

	return held, err
}

// midways is what Git leaves in a history amid a merge, or the like.
func midways() []string {
	return []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge"}
}

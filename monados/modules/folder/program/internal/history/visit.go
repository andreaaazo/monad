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
	release, err := place.Hold(filepath.Join(history.place, taking))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()

	halves, err := filepath.Glob(filepath.Join(history.place, objects, "pack", "tmp_pack_*"))
	for _, half := range halves {
		err = errors.Join(err, os.Remove(half))
	}
	if err != nil {
		return fmt.Errorf("the half of a visit: %w", err)
	}
	if fullErr := history.Full(); fullErr != nil {
		return fullErr
	}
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

// Full is ErrFull once the history may take no more.
func (history *History) Full() error {
	const most = 1 << 30

	var held int64

	err := filepath.WalkDir(history.place, func(_ string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || !entry.Type().IsRegular() {
			return walkErr
		}
		state, stateErr := entry.Info()
		if stateErr == nil {
			held += state.Size()
		}

		return stateErr
	})
	if err == nil && held >= most {
		return ErrFull
	}

	return err
}

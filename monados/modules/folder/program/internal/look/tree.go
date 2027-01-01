// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const apart = 0o700

var (
	errInput = errors.New("flake.nix takes no input named " + history.Monad)
	errLine  = errors.New("this machine has no network, or GitHub does not answer")
)

// Ground is what a tree that the owner approves is made from.
type Ground struct {
	// Last is the last change that the others are given, or none in a folder with no history yet.
	Last string `json:"last"`
	// Here is all that the folder holds: what the owner is writing, and what a look leaves out of
	// it by its name when the others have it.
	Here string `json:"here"`
}

// Renewed is a state with a lock that nobody else wrote.
type Renewed struct {
	// State is that state, or none when no such lock is known.
	State string `json:"state"`
	// Release is the monadOS of its lock.
	Release *history.Release `json:"release"`
	// Late is why that is not the newest one, or nothing.
	Late string `json:"late"`
}

// Ground is where the folder stands now.
func (look *Look) Ground(ctx context.Context) (*Ground, error) {
	now, err := look.finds(ctx)
	if err != nil {
		return nil, err
	}
	ground := &Ground{Here: now.here, Last: now.tips.Shared}
	if ground.Last == "" {
		return ground, nil
	}
	here, err := look.History.Files(ctx, now.here)
	if err != nil {
		return nil, err
	}
	ground.Here, err = look.History.Over(ctx, now.here, ground.Last,
		func(string) bool { return false },
		func(file, _ string) bool {
			_, missing := os.Lstat(filepath.Join(look.Folder, file))

			return missing == nil && !slices.Contains(here, file)
		})

	return ground, err
}

// Refuses is why the folder cannot become a state, or nothing.
func (look *Look) Refuses(ctx context.Context, state string) (string, error) {
	seen, err := look.remember()
	if err != nil {
		return "", err
	}
	err = look.fits(ctx, seen, look.Host, state)
	if stays, isStay := errors.AsType[*stayError](err); isStay {
		return stays.why, nil
	}

	return "", err
}

// Renews gives a state the newest monadOS, on a lock that the owner had before someone else could
// write one, or on none. What the state says in its own lock counts for nothing. When the newest
// does not come, or a machine cannot be made with it, the lock is that one as it was.
func (look *Look) Renews(ctx context.Context, state string, trusted []byte) (*Renewed, error) {
	old, _ := history.Released(trusted)
	if old == nil {
		trusted = nil
	}
	newest, err := look.newest(ctx, state, trusted)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil && old == nil {
		return &Renewed{Late: err.Error()}, nil
	}
	if old == nil {
		return newest, nil
	}
	late := ""
	if err != nil {
		late = err.Error()
	} else if late, err = look.Refuses(ctx, newest.State); err != nil || late == "" {
		return newest, err
	}
	state, err = look.History.With(ctx, state, map[string][]byte{history.Lock: trusted})

	return &Renewed{Late: late, Release: old, State: state}, err
}

// Becomes makes the folder a state that its owner approved, and gives it to the others. With
// whole, the state holds what the owner is writing as well: else that stays on top of it.
func (look *Look) Becomes(
	ctx context.Context,
	ground *Ground,
	state, subject string,
	whole bool,
) error {
	files, err := look.History.Changed(ctx, ground.Here, state)
	if err != nil {
		return err
	}
	if ground.Last == "" && len(files) == 0 {
		return nil
	}
	if ground.Last == "" {
		contents := make(map[string][]byte, len(files))
		for _, file := range files {
			if contents[file], err = look.History.Content(ctx, state, file); err != nil {
				return err
			}
		}

		return look.clears(ctx, ground.Here, contents)
	}
	news, err := look.History.Changed(ctx, ground.Last, state)
	if err != nil || len(news) == 0 && (!whole || len(files) == 0) {
		return err
	}
	now, err := look.now(ctx)
	if err != nil {
		return err
	}
	if whole {
		now.here = ground.Here
	}

	return explained(look.bring(ctx, &taking{from: look.Host, now: now}, &gift{
		parents: []string{ground.Last}, state: state, whole: whole,
		signs: func(ctx context.Context) (string, error) {
			if len(news) == 0 {
				return ground.Last, nil
			}

			return look.History.Record(ctx, state, subject, ground.Last)
		},
	}))
}

// newest is a state with the newest monadOS at the address of its flake.nix, on that lock.
func (look *Look) newest(
	ctx context.Context,
	state string,
	lock []byte,
) (newest *Renewed, err error) {
	state, err = look.History.With(ctx, state, map[string][]byte{history.Lock: lock})
	if err != nil {
		return nil, err
	}
	copied, err := os.MkdirTemp(look.State, "judged-*")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(copied)) }()

	err = look.History.Export(ctx, state, copied)
	if err == nil {
		err = look.Judge.Renews(ctx, copied, history.Monad)
	}
	if errors.Is(err, judge.ErrFetch) {
		err = errLine
	}
	if err != nil {
		return nil, err
	}
	written, err := os.ReadFile(filepath.Join(copied, history.Lock))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	release, _ := history.Released(written)
	if release == nil {
		return nil, errInput
	}
	state, err = look.History.With(ctx, state, map[string][]byte{history.Lock: written})

	return &Renewed{Release: release, State: state}, err
}

// Copy writes a state in a folder of its own, in place of what that held.
func (look *Look) Copy(ctx context.Context, state, into string) error {
	err := os.RemoveAll(into)
	if err == nil {
		err = os.Mkdir(into, apart)
	}
	if err == nil {
		err = look.History.Export(ctx, state, into)
	}
	if err == nil {
		err = place.Settle(into)
	}

	return err
}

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
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const apart = 0o700

var (
	errInput = errors.New("flake.nix takes no input named " + history.Monad)
	errLine  = errors.New("this machine has no network, or GitHub does not answer")
)

// Ground is what a tree that the owner approves is made from.
type Ground struct {
	// Last is the last change that the others are given, or none in a folder with no history
	// yet.
	Last string `json:"last"`
	// Here is all that the folder holds: what the owner is writing, and what a look leaves out
	// of it by its name when the others have it.
	Here string `json:"here"`
}

// Approval is a state that the owner said yes to.
type Approval struct {
	Ground

	// State is that one, and Subject what the history says of it.
	State   string
	Subject string
	// Whole says that the state holds what the owner is writing as well: else that stays on top.
	Whole bool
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
func (look *Look) Refuses(ctx context.Context, state string) (*StayError, error) {
	seen, err := look.remember()
	if err != nil {
		return nil, err
	}
	err = explained(look.fits(ctx, seen, look.Host, state))
	if stays, isStay := errors.AsType[*StayError](err); isStay {
		return stays, nil
	}

	return nil, err
}

// Renews gives a state the newest monadOS, on a lock that the owner had before someone else
// could write one, or on none. What the state says in its own lock counts for nothing. When the
// newest does not come, or a machine cannot be made with it, the lock is that one as it was.
func (look *Look) Renews(ctx context.Context, state string, trusted []byte) (*Renewed, error) {
	old, _ := history.Released(trusted)
	if old == nil {
		trusted = nil
	}
	newest, err := look.newest(ctx, state, trusted)
	late := reason(err)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if old == nil && late != "" {
		return &Renewed{Late: late}, nil
	}
	if old != nil && late == "" {
		stays, failed := look.Refuses(ctx, newest.State)
		if err = failed; stays != nil {
			late = notice.Quoted(stays.Why)
		}
	}
	if late == "" {
		return newest, err
	}
	state, err = look.History.With(ctx, state, map[string][]byte{history.Lock: trusted})

	return &Renewed{Late: late, Release: old, State: state}, err
}

// Becomes makes the folder a state that its owner approved, and gives it to the others.
func (look *Look) Becomes(ctx context.Context, yes *Approval) error {
	files, err := look.History.Changed(ctx, yes.Here, yes.State)
	if err != nil {
		return err
	}
	if yes.Last == "" {
		return look.becomesAlone(ctx, yes, files)
	}
	news, err := look.History.Changed(ctx, yes.Last, yes.State)
	if err != nil || len(news) == 0 && (!yes.Whole || len(files) == 0) {
		return err
	}
	now, err := look.now(ctx)
	if err != nil {
		return err
	}
	if yes.Whole {
		now.here = yes.Here
	}

	return explained(look.bring(ctx, &taking{from: look.Host, now: now}, &gift{
		parents: []string{yes.Last}, state: yes.State, whole: yes.Whole,
		signs: func(ctx context.Context) (string, error) {
			if len(news) == 0 {
				return yes.Last, nil
			}

			return look.History.Record(ctx, yes.State, yes.Subject, yes.Last)
		},
	}))
}

// becomesAlone is the same for a folder with no history yet.
func (look *Look) becomesAlone(ctx context.Context, yes *Approval, files []string) error {
	if len(files) == 0 {
		return nil
	}
	contents := make(map[string][]byte, len(files))
	for _, file := range files {
		content, err := look.History.Content(ctx, yes.State, file)
		if err != nil {
			return err
		}
		contents[file] = content
	}

	err := look.stand(ctx, yes.Here, contents)
	if err == nil {
		err = look.clears(ctx, yes.Here, contents)
	}

	return explained(err)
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
	copied, err := os.MkdirTemp(look.State, copies)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(copied)) }()

	err = look.History.Export(ctx, state, copied)
	if err == nil {
		err = look.Within(ctx, func(ctx context.Context) error {
			return look.Judge.Renews(ctx, copied, history.Monad)
		})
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

// reason is what an error says, or nothing for none. What is no word of ours is a quote.
func reason(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, errInput), errors.Is(err, errLine):
		return err.Error()
	default:
		return notice.Quoted(err.Error())
	}
}

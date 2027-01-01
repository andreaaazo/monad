// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

// StayError is why the folder takes no word of its owner now, as they read it.
type StayError struct {
	Why string
	// IsWrong says that it is for what Nix makes of the folder, or for what it did not end with,
	// and
	// IsLater that Nix could not say, as with no network.
	IsWrong, IsLater bool
}

// Error is why, as the owner reads it.
func (stays *StayError) Error() string { return stays.Why }

// Stands is the last change that the others are given, when the folder may take a word of its
// owner, and else a StayError.
func (look *Look) Stands(ctx context.Context) (string, error) {
	now, err := look.now(ctx)
	if err != nil {
		return "", err
	}

	return now.tips.Shared, nil
}

// Tells gives the others at once what a command changes in some files, whatever the owner is
// writing: their edits stay in the folder, on top, and wait as before. A file with no content
// goes. When it cannot be, nothing changes, and a StayError says why.
func (look *Look) Tells(ctx context.Context, files map[string][]byte, subject string) error {
	now, err := look.now(ctx)
	if err != nil {
		return err
	}

	return explained(look.writes(ctx, now, files, subject, false))
}

// writes is Tells in a folder that is found, and anyway is that of a gift.
func (look *Look) writes(
	ctx context.Context,
	now *change,
	files map[string][]byte,
	subject string,
	anyway bool,
) error {
	tree, err := look.History.With(ctx, now.tips.Shared, files)
	if err != nil {
		return err
	}
	changed, err := look.History.Changed(ctx, now.tips.Shared, tree)
	if err != nil || len(changed) == 0 {
		return err
	}

	return look.bring(ctx, &taking{from: look.Host, now: now}, &gift{
		anyway: anyway, parents: []string{now.tips.Shared}, state: tree,
		signs: func(ctx context.Context) (string, error) {
			return look.History.Record(ctx, tree, subject, now.tips.Shared)
		},
	})
}

// clashed says what to do of an edit in the files that a word of the owner writes too. The
// file of a device is written by nobody by hand: one that is there waits for a word itself.
func clashed(files []string) string {
	if slices.ContainsFunc(files, isDevice) {
		return "the folder holds " + strings.Join(files, ", ") + " with other keys, which nobody " +
			"let in: delete it, and type this again"
	}

	return "you are writing in " + strings.Join(files, ", ") +
		" too: keep that edit by nh os switch, or take it back, and type this again"
}

func isDevice(file string) bool { return device.Name(file) != "" }

// now is the folder as a word of its owner finds it, once the others are given it.
func (look *Look) now(ctx context.Context) (*change, error) {
	now, err := look.finds(ctx)
	if err != nil || now.tips.Shared != "" {
		return now, err
	}

	return nil, look.unborn(ctx, now)
}

// finds is the folder as a word of its owner finds it, with a history or none yet. What a cut
// left ends first.
func (look *Look) finds(ctx context.Context) (*change, error) {
	tips, err := look.settled(ctx)
	if err != nil {
		return nil, err
	}
	here, err := look.History.Here(ctx)
	if errors.Is(err, history.ErrFile) {
		return nil, stayed([]notice.Notice{strange(err)})
	}
	if err != nil {
		return nil, err
	}

	return look.compare(ctx, tips, here)
}

// settled is where the history stands, once it is on its branch and holds no key.
func (look *Look) settled(ctx context.Context) (*history.Tips, error) {
	branch, err := look.History.On(ctx)
	if err != nil {
		return nil, err
	}
	midway, err := look.History.Midway()
	if err != nil {
		return nil, err
	}
	if midway || branch != history.Branch {
		return nil, stayed(aside(branch, midway))
	}
	tips, err := look.History.Tips(ctx)
	if err == nil {
		err = look.end(ctx, tips)
	}
	if err != nil {
		return nil, err
	}
	held, err := look.keys(ctx)
	if err != nil {
		return nil, err
	}
	if len(held) > 0 {
		return nil, stayed(held)
	}

	return tips, nil
}

// unborn is why a folder with no history takes no word.
func (look *Look) unborn(ctx context.Context, now *change) error {
	names, err := look.awaited(ctx, now)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return &StayError{Why: "this machine is not in your folder yet: type it on " +
			strings.Join(names, orElse)}
	}

	return &StayError{
		Why: "the folder has no history yet: type it again in two minutes",
	}
}

// explained is why a word changes nothing, as the owner reads it.
func explained(err error) error {
	if stays, isStay := errors.AsType[*stayError](err); isStay {
		kind := stays.notice.Kind

		return &StayError{
			IsLater: kind == notice.Unjudged && !stays.ended,
			IsWrong: kind == notice.Broken || stays.ended, Why: stays.why,
		}
	}
	if clash, isClash := errors.AsType[*history.ClashError](err); isClash {
		return &StayError{Why: clashed(clash.Files)}
	}

	return err
}

func stayed(said []notice.Notice) error { return &StayError{Why: said[0].Text} }

// Lets lets a new device in, or gives one that is in its new keys.
func (look *Look) Lets(ctx context.Context, comes *device.Named) error {
	content, err := comes.Content()
	if err != nil {
		return err
	}

	return look.Tells(ctx, map[string][]byte{device.Place(comes.Name): content},
		look.Host+" lets "+comes.Name+" in")
}

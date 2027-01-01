// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	copies = "judged-*"
	memory = "looked.json"
)

var errKey = errors.New("it holds a private key")

// Judge says which machines a folder makes, and which one this machine keeps.
type Judge interface {
	Builds(ctx context.Context, folder, name string) (string, error)
	Keeps() (string, error)
	Makes(ctx context.Context, folder string) (map[string]string, error)
	Renews(ctx context.Context, folder, input string) error
}

// looked is what the last look saw, and what it worked out.
type looked struct {
	Judged map[string]*verdict `json:"judged"`
	Told   *tale               `json:"told,omitempty"`
	Seen   string              `json:"seen"`
}

// verdict is what a state of the folder makes, or what is wrong with it.
type verdict struct {
	// At is when Nix said it of the folder itself.
	At    time.Time         `json:"at,omitzero"`
	Makes map[string]string `json:"makes"`
	Wrong string            `json:"wrong"`
}

// behind says whether the folder, which waits for nothing, makes of this machine
// another system than the one it keeps. Before the first visit of one of the names there is
// nothing to compare.
func (look *Look) behind(ctx context.Context, names []string) ([]notice.Notice, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return nil, err
	}
	if tips.Shared == "" {
		return alone(names), nil
	}
	seen, err := look.remember()
	if err != nil {
		return nil, err
	}
	now, err := look.built(ctx, seen)
	if judge.IsLater(err) {
		return look.unsure(ctx, seen, err, tips.Shared)
	}
	if err != nil {
		return nil, err
	}
	keeps, err := look.Judge.Keeps()
	if err != nil {
		return nil, err
	}
	if now.Wrong != "" {
		return look.falls(ctx, seen, now.Wrong, tips.Shared)
	}
	if now.Makes[look.Host] == keeps {
		return nil, look.keeps(ctx, keeps, tips.Shared)
	}
	ends, err := look.ends(ctx, seen, now.Makes[look.Host], tips.Shared)

	return []notice.Notice{{
		Kind: notice.Behind,
		Text: "The folder holds a change that this machine does not run yet. " + ends,
	}}, err
}

// judged is the verdict on a state of the folder, worked out once. Without the network
// that it needs there is none, and the next look tries again.
func (look *Look) judged(ctx context.Context, seen *looked, state string) (*verdict, error) {
	if known := seen.Judged[state]; known != nil {
		return known, nil
	}
	copied, err := os.MkdirTemp(look.State, copies)
	if err != nil {
		return nil, fmt.Errorf("a copy of the folder: %w", err)
	}

	found := &verdict{}
	if err = look.History.Export(ctx, state, copied); err == nil {
		found.Makes, err = look.makes(ctx, copied)
	}
	if errors.Is(err, judge.ErrMachine) || errors.Is(err, errKey) || errors.Is(err, fs.ErrInvalid) {
		found.Wrong, err = err.Error(), nil
	}
	if failed := errors.Join(err, os.RemoveAll(copied)); failed != nil {
		return nil, failed
	}
	seen.Judged[state] = found

	return found, look.keep(seen)
}

// soon is the verdict on a state, in time for the owner who waits for it at a command of this
// machine. Someone else may have written what never ends, or what takes all the memory until the
// kernel ends Nix: that is a reason which the owner reads, as each other one.
func (look *Look) soon(
	ctx context.Context,
	seen *looked,
	from, state string,
) (made *verdict, err error) {
	if from != look.Host {
		return look.judged(ctx, seen, state)
	}
	err = look.Within(ctx, func(ctx context.Context) (failed error) {
		made, failed = look.judged(ctx, seen, state)

		return failed
	})
	if err != nil && ctx.Err() == nil && !judge.IsLater(err) {
		err = fmt.Errorf("the folder %w: %w", judge.ErrLater, err)
	}

	return made, err
}

// Within does something that Nix may never end, and says so once it took too long.
func (look *Look) Within(ctx context.Context, does func(ctx context.Context) error) error {
	if look.Limits.Wait == 0 {
		return does(ctx)
	}
	limited, end := context.WithTimeout(ctx, look.Limits.Wait)
	defer end()

	err := does(limited)
	if err != nil && ctx.Err() == nil && limited.Err() != nil {
		return fmt.Errorf("the folder %w: Nix did not end in %s", judge.ErrLater, look.Limits.Wait)
	}

	return err
}

// makes is what a copy of the folder makes. One with a private key makes nothing.
func (look *Look) makes(ctx context.Context, copied string) (map[string]string, error) {
	held, err := privates(copied, nil)
	if err != nil {
		return nil, err
	}
	if len(held) > 0 {
		return nil, fmt.Errorf("%w: %s", errKey, strings.Join(held, ", "))
	}

	return look.Judge.Makes(ctx, copied)
}

// broken is what the owner reads of a change that makes no machine of this one.
func (look *Look) broken(
	ctx context.Context,
	seen *looked,
	change *change,
	wrong string,
) ([]notice.Notice, error) {
	if wrong == "" {
		wrong = "it has no hosts/" + look.Host + ", which is this machine"
	}
	if strings.HasSuffix(wrong, judge.Unlocked) {
		ends, err := look.switches(ctx, seen, change.tips.Shared)
		if err != nil {
			return nil, err
		}
		wrong += ". " + ends
	}

	return []notice.Notice{{
		Files: change.files, Kind: notice.Broken,
		Text: "The change of " + change.subject() + " stays here: " + wrong,
	}}, nil
}

func (look *Look) keep(seen *looked) error {
	content, err := json.Marshal(seen)
	if err != nil {
		return fmt.Errorf("what this look saw: %w", err)
	}

	return place.Write(filepath.Join(look.State, memory), content, readable)
}

// leaves says whether the change is ready: this machine keeps what the folder makes of
// it, or the change makes no other machine of this one. The first state has nothing to
// differ from: it is the one that the machine was made of.
func (look *Look) leaves(
	ctx context.Context,
	seen *looked,
	change *change,
	made string,
) (bool, error) {
	keeps, err := look.Judge.Keeps()
	if err != nil || made == keeps || change.tips.Shared == "" {
		return err == nil, err
	}
	before, err := look.judged(ctx, seen, change.tips.Shared)
	if err != nil {
		return false, err
	}

	return before.Makes[look.Host] == made, nil
}

// remember is what the last look saw. One that does not read counts as none: it only
// costs a look more.
func (look *Look) remember() (*looked, error) {
	content, err := os.ReadFile(filepath.Join(look.State, memory))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("what the last look saw: %w", err)
	}

	seen := &looked{}
	if json.Unmarshal(content, seen) != nil || seen.Judged == nil {
		seen.Judged = make(map[string]*verdict)
	}

	return seen, nil
}

// still says whether the last look saw the same state, and remembers this one.
func (look *Look) still(change *change) (bool, error) {
	seen, err := look.remember()
	if err != nil || seen.Seen == change.here {
		return err == nil, err
	}
	shared := change.tips.Shared

	return false, look.keep(&looked{
		Judged: map[string]*verdict{shared: seen.Judged[shared]}, Seen: change.here,
	})
}

func (look *Look) waits(
	ctx context.Context,
	seen *looked,
	change *change,
) ([]notice.Notice, error) {
	now, err := look.judged(ctx, seen, change.here)
	if judge.IsLater(err) {
		return []notice.Notice{{
			Files: change.files, Kind: notice.Unjudged,
			Text: "The change of " + change.subject() + " waits here until it can be judged: " +
				err.Error(),
		}}, nil
	}
	if err != nil {
		return nil, err
	}
	made := now.Makes[look.Host]
	if made == "" {
		return look.broken(ctx, seen, change, now.Wrong)
	}
	leaves, err := look.leaves(ctx, seen, change, made)
	if err != nil || leaves {
		return nil, err
	}
	ends, err := look.ends(ctx, seen, made, change.tips.Shared)

	return []notice.Notice{{
		Files: change.files, Kind: notice.Waits,
		Text: "The change of " + change.subject() + " waits here until this machine keeps it. " +
			ends,
	}}, err
}

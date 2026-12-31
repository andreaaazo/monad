// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package look is what the unit of the folder does each minute: it gives the others
// what changed here, once it is ready, or says what it waits for.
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

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	lock     = "flake.lock"
	memory   = "looked.json"
	notices  = "notices.json"
	readable = 0o644
	shown    = 3
)

// Judge says which machines a folder makes, and which one this machine keeps.
type Judge interface {
	Keeps() (string, error)
	Makes(ctx context.Context, folder string) (map[string]string, error)
}

// Look is one look at the folder.
type Look struct {
	// History is the one of the folder.
	History *history.History
	// Judge evaluates it.
	Judge Judge
	// Folder is the one of the owner.
	Folder string
	// State is where the program keeps what it saw and has to say.
	State string
	// Host is this machine.
	Host string
	// Key is the public half of the key that signs.
	Key string
}

type looked struct {
	Judged map[string]*verdict `json:"judged"`
	Seen   string              `json:"seen"`
}

// verdict is what a state of the folder makes, or what is wrong with it.
type verdict struct {
	Makes map[string]string `json:"makes"`
	Wrong string            `json:"wrong"`
}

// Once looks, and writes what the owner has to know.
func (look *Look) Once(ctx context.Context) error {
	said, err := look.once(ctx)
	if err != nil {
		return err
	}
	if said == nil {
		said = []notice.Notice{}
	}

	//nolint:wrapcheck // It names the file.
	return notice.Write(filepath.Join(look.State, notices), said)
}

func (look *Look) once(ctx context.Context) ([]notice.Notice, error) {
	branch, err := look.History.On(ctx)
	if err != nil || branch != history.Branch {
		return aside(branch), err //nolint:wrapcheck // It says what it did.
	}
	if err = look.prepare(ctx); err != nil {
		return nil, err
	}
	if held, keyErr := look.keys(); keyErr != nil || len(held) > 0 {
		return held, keyErr
	}
	here, err := look.History.Here(ctx)
	if errors.Is(err, history.ErrFile) {
		return []notice.Notice{{Kind: notice.Refused, Text: "Nothing leaves this folder: " +
			err.Error()}}, nil
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // As above.
	}

	return look.weigh(ctx, here)
}

// prepare writes what a look finds missing: the lock that a power cut left empty, and
// the file of this device.
func (look *Look) prepare(ctx context.Context) error {
	file := filepath.Join(look.Folder, lock)
	last, err := look.History.Last(ctx)
	if err != nil {
		return err //nolint:wrapcheck // It says what it did.
	}
	if state, statErr := os.Stat(file); last != "" && statErr == nil && state.Size() == 0 {
		content, there, readErr := look.History.Content(ctx, last, lock)
		if readErr != nil {
			return readErr //nolint:wrapcheck // As above.
		}
		if there {
			if err = place.Write(file, content, readable); err != nil {
				return err //nolint:wrapcheck // As above.
			}
		}
	}

	return look.present()
}

// present writes the file of this device, unless it is there with this key.
func (look *Look) present() error {
	at := device.Place(look.Host)
	file := filepath.Join(look.Folder, at)

	content, err := os.ReadFile(file) //nolint:gosec // The folder is the one of the settings.
	if err == nil {
		own, readErr := device.Read(at, content)
		if readErr == nil && own.Signs == look.Key {
			return nil
		}
		if errors.Is(readErr, device.ErrVersion) {
			return readErr //nolint:wrapcheck // As above.
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("the file of this device: %w", err)
	}
	if content, err = device.New(look.Key).Content(); err != nil {
		return err //nolint:wrapcheck // As above.
	}
	if err = os.MkdirAll(filepath.Dir(file), 0o755); err != nil { //nolint:gosec,mnd // As its siblings.
		return fmt.Errorf("the folder of the devices: %w", err)
	}

	return place.Write(file, content, readable) //nolint:wrapcheck // As above.
}

// weigh decides on the state of the folder: it leaves, or it waits for something.
func (look *Look) weigh(ctx context.Context, here string) ([]notice.Notice, error) {
	last, err := look.History.Last(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // It says what it did.
	}
	changed, err := look.changed(ctx, last, here)
	if err != nil {
		return nil, err
	}
	own, err := look.History.Own(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // As above.
	}
	if len(changed) == 0 && own == last {
		return nil, look.History.Settle(ctx) //nolint:wrapcheck // As above.
	}

	kept, err := look.remember()
	if err != nil {
		return nil, err
	}
	if kept.Seen != here {
		return nil, look.keep(&looked{Judged: map[string]*verdict{last: kept.Judged[last]}, Seen: here})
	}
	if asked, askErr := look.asks(ctx, last, own, here); askErr != nil || len(asked) > 0 {
		return asked, askErr
	}
	waits, err := look.waits(ctx, kept, last, here, changed)
	if err != nil || len(waits) > 0 {
		return waits, err
	}
	_, err = look.History.Sign(ctx, here, subject(changed))

	return nil, err //nolint:wrapcheck // As above.
}

func (look *Look) changed(ctx context.Context, last, here string) ([]string, error) {
	if last == "" {
		return look.History.Files(ctx, here) //nolint:wrapcheck // It says what it did.
	}

	return look.History.Changed(ctx, last, here) //nolint:wrapcheck // As above.
}

// judged is the verdict on a state of the folder, worked out once. Without the network
// that it needs there is none, and the next look tries again.
func (look *Look) judged(ctx context.Context, kept *looked, state string) (*verdict, error) {
	if known := kept.Judged[state]; known != nil {
		return known, nil
	}
	copied, err := os.MkdirTemp(look.State, "judged-*")
	if err != nil {
		return nil, fmt.Errorf("a copy of the folder: %w", err)
	}
	defer os.RemoveAll(copied) //nolint:errcheck // The unit empties it at its start.

	if err = look.History.Export(ctx, state, copied); err != nil {
		return nil, err //nolint:wrapcheck // It says what it did.
	}
	found := &verdict{}
	if found.Makes, err = look.Judge.Makes(ctx, copied); errors.Is(err, judge.ErrMachine) {
		found.Wrong = err.Error()
	} else if err != nil {
		return nil, err //nolint:wrapcheck // As above.
	}
	kept.Judged[state] = found

	return found, look.keep(kept)
}

func (look *Look) keep(what *looked) error {
	content, err := json.Marshal(what)
	if err != nil {
		return fmt.Errorf("what this look saw: %w", err)
	}

	//nolint:wrapcheck // It names the file.
	return place.Write(filepath.Join(look.State, memory), content, readable)
}

// remember is what the last look saw. One that does not read counts as none: it only
// costs a look more.
func (look *Look) remember() (*looked, error) {
	what := &looked{}

	content, err := os.ReadFile(filepath.Join(look.State, memory))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("what the last look saw: %w", err)
	}
	if json.Unmarshal(content, what) != nil {
		what = &looked{}
	}
	if what.Judged == nil {
		what.Judged = make(map[string]*verdict)
	}

	return what, nil
}

// waits says why the change stays here: a machine that does not evaluate, or one that
// is this machine and that it does not keep yet.
func (look *Look) waits(
	ctx context.Context,
	kept *looked,
	last, here string,
	changed []string,
) ([]notice.Notice, error) {
	now, err := look.judged(ctx, kept, here)
	if err != nil {
		return nil, err
	}
	if now.Wrong != "" {
		return []notice.Notice{{
			Files: changed, Kind: notice.Broken, Text: "A change of the folder stays here: " + now.Wrong,
		}}, nil
	}
	keeps, err := look.Judge.Keeps()
	if err != nil {
		return nil, err //nolint:wrapcheck // It says what it did.
	}
	leaves := now.Makes[look.Host] == keeps
	if !leaves && last != "" {
		before, beforeErr := look.judged(ctx, kept, last)
		if beforeErr != nil {
			return nil, beforeErr
		}
		leaves = before.Wrong == "" && before.Makes[look.Host] == now.Makes[look.Host]
	}
	if leaves {
		return nil, nil
	}

	return []notice.Notice{{
		Files: changed, Kind: notice.Waits,
		Text: "A change of the folder waits here until this machine keeps it. Type: nh os switch",
	}}, nil
}

func aside(branch string) []notice.Notice {
	where := "an older state"
	if branch != "" {
		where = "the branch " + branch
	}

	return []notice.Notice{{Kind: notice.Aside, Text: "The folder is on " + where +
		": nothing leaves it. To go back, type in it: git switch " + history.Branch}}
}

func subject(changed []string) string {
	if len(changed) <= shown {
		return strings.Join(changed, ", ")
	}

	return fmt.Sprintf("%s and %d more", strings.Join(changed[:shown], ", "), len(changed)-shown)
}

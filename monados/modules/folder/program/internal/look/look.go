// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package look is what the unit of the folder does each minute: it gives the others
// what changed here, once it is ready, or says what it waits for.
//
//nolint:cyclop,gosec,maintidx,wrapcheck // Each part says what it did.
package look

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	folders  = 0o755
	lock     = "flake.lock"
	notices  = "notices.json"
	readable = 0o644
	shown    = 3
)

// change is what the folder holds beyond the last state that the others are given.
type change struct {
	tips  *history.Tips
	here  string
	files []string
}

func (change *change) subject() string {
	if len(change.files) <= shown {
		return strings.Join(change.files, ", ")
	}

	return fmt.Sprintf("%s and %d more",
		strings.Join(change.files[:shown], ", "), len(change.files)-shown)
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

// Once looks, and writes what the owner has to know.
func (look *Look) Once(ctx context.Context) error {
	said, err := look.decide(ctx)
	if err != nil {
		return err
	}

	return notice.Write(filepath.Join(look.State, notices), said)
}

func (look *Look) compare(
	ctx context.Context,
	tips *history.Tips,
	here string,
) (*change, error) {
	var (
		files []string
		err   error
	)
	if tips.Shared == "" {
		files, err = look.History.Files(ctx, here)
	} else {
		files, err = look.History.Changed(ctx, tips.Shared, here)
	}

	return &change{files: files, here: here, tips: tips}, err
}

func (look *Look) decide(ctx context.Context) ([]notice.Notice, error) {
	branch, err := look.History.On(ctx)
	if err != nil {
		return nil, err
	}
	midway, err := look.History.Midway()
	if err != nil {
		return nil, err
	}
	if midway || branch != history.Branch {
		return aside(branch, midway), nil
	}
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return nil, err
	}
	if failed := errors.Join(look.heal(ctx, tips), look.present()); failed != nil {
		return nil, failed
	}
	held, err := look.keys()
	if err != nil || len(held) > 0 {
		return held, err
	}
	here, err := look.History.Here(ctx)
	if errors.Is(err, history.ErrFile) {
		return []notice.Notice{{
			Kind: notice.Refused, Text: "Nothing leaves the folder. In it, " + err.Error(),
		}}, nil
	}
	if err != nil {
		return nil, err
	}

	return look.weigh(ctx, tips, here)
}

// heal gives back the lock that a power cut left empty: Nix writes it in place.
func (look *Look) heal(ctx context.Context, tips *history.Tips) error {
	file := filepath.Join(look.Folder, lock)
	state, err := os.Stat(file)
	if err != nil || state.Size() > 0 {
		return nil //nolint:nilerr // Without a lock, the evaluation says it.
	}
	if tips.Shared == "" {
		return nil
	}
	content, err := look.History.Content(ctx, tips.Shared, lock)
	if err != nil || len(content) == 0 {
		return err
	}

	return place.Write(file, content, readable)
}

// present writes the file of this device, unless it is there with this key.
func (look *Look) present() error {
	file := filepath.Join(look.Folder, device.Place(look.Host))

	content, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("the file of this device: %w", err)
	}
	own, err := device.Read(device.Place(look.Host), content)
	if errors.Is(err, device.ErrVersion) || err == nil && own.Signs == look.Key {
		return err
	}
	content, err = device.New(look.Key).Content()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(file), folders); err != nil {
		return fmt.Errorf("the folder of the devices: %w", err)
	}

	return place.Write(file, content, readable)
}

// ready says why the change stays here, or nothing: whether the owner means it, then
// whether the machines evaluate and this one keeps what the folder makes of it.
func (look *Look) ready(ctx context.Context, change *change) ([]notice.Notice, error) {
	seen, err := look.remember()
	if err != nil {
		return nil, err
	}
	asked, err := look.asks(ctx, change)
	if err != nil || len(asked) > 0 {
		return asked, err
	}

	return look.waits(ctx, seen, change)
}

// weigh decides on the state of the folder: it leaves, or it waits for something. A
// state that the last look did not see may still be on its way, and a commit that the
// owner typed meanwhile is for the next one to judge.
func (look *Look) weigh(
	ctx context.Context,
	tips *history.Tips,
	here string,
) ([]notice.Notice, error) {
	change, err := look.compare(ctx, tips, here)
	if err != nil {
		return nil, err
	}
	still, err := look.still(change)
	if err != nil {
		return nil, err
	}
	if len(change.files) == 0 && change.tips.Own == change.tips.Shared {
		return look.behind(ctx, change)
	}
	if !still {
		return nil, nil
	}
	waits, err := look.ready(ctx, change)
	if err != nil || len(waits) > 0 {
		return waits, err
	}
	if _, err = look.History.Sign(ctx, change.tips, here, change.subject()); err == nil {
		return nil, nil
	}
	if now, readErr := look.History.Tips(ctx); readErr == nil && *now != *change.tips {
		return nil, nil
	}

	return nil, err
}

// Fail says, in place of what the last look had to say, that this one failed.
func Fail(state string, why error) error {
	return errors.Join(why, notice.Write(filepath.Join(state, notices), []notice.Notice{{
		Kind: notice.Failed, Text: "The folder could not be looked at: " + why.Error(),
	}}))
}

func aside(branch string, midway bool) []notice.Notice {
	text := "The folder is on an older state: nothing leaves it. To go back, type in it: "
	back := "git switch " + history.Branch
	switch {
	case midway:
		text = "The folder is in the middle of a merge, or of the like: nothing leaves it. " +
			"To see how to end it, type in it: "
		back = "git status"
	case branch != "":
		text = "The folder is on the branch " + branch +
			": nothing leaves it. To go back, type in it: "
	default:
	}

	return []notice.Notice{{Kind: notice.Aside, Text: text + back}}
}

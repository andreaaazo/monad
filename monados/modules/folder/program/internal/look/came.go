// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	entrants = "came.json"

	// A day of looks, one a minute: it is counted in looks since a clock may be wrong.
	told = 24 * 60
)

// newcomer is a device that came in lately, or went out.
type newcomer struct {
	// By is who said so.
	By string `json:"by"`
	// Back is what brings back one that went.
	Back string `json:"back,omitempty"`
	// In says that it came.
	In bool `json:"in"`
	// Looks are the ones that still say it.
	Looks int `json:"looks"`
}

// came notes each device that is in by a change and was not before, and each that no more is,
// with who said so: a program of the owner could do it too, or who stole one of their devices.
func (look *Look) came(ctx context.Context, before, next string) error {
	if before == "" {
		return nil
	}
	files, err := look.devicesChanged(ctx, before, next)
	if err != nil || len(files) == 0 {
		return err
	}
	now, then, err := look.keysOfBoth(ctx, next, before)
	if err != nil {
		return err
	}
	late := look.lately()
	for _, file := range files {
		name := device.Name(file)
		if now[name] == then[name] {
			continue
		}
		who, whoErr := look.saidBy(ctx, before, next, file, func(key string) string {
			return whose(key, now, then)
		})
		if whoErr != nil {
			return whoErr
		}
		late[name] = &newcomer{By: who, In: now[name] != "", Looks: told}
	}

	return errors.Join(look.ways(ctx, before, late), look.keepsLate(late))
}

// ways notes how each that went comes back.
func (look *Look) ways(ctx context.Context, state string, late map[string]*newcomer) error {
	for name, one := range late {
		if one.In || one.Back != "" {
			continue
		}
		back, err := look.back(ctx, state, name)
		if err != nil {
			return err
		}
		one.Back = back
	}

	return nil
}

// devicesChanged are the files of the other devices that differ between the two states.
func (look *Look) devicesChanged(ctx context.Context, before, next string) ([]string, error) {
	files, err := look.History.Changed(ctx, before, next)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(files, func(file string) bool {
		return device.Name(file) == "" || device.Name(file) == look.Host
	}), nil
}

// keysOfBoth is the keys of the two states.
func (look *Look) keysOfBoth(
	ctx context.Context,
	next, before string,
) (now, then map[string]string, err error) {
	if now, err = look.keysOf(ctx, next); err != nil {
		return nil, nil, err
	}
	then, err = look.keysOf(ctx, before)

	return now, then, err
}

// lately is each device that came in and is still told. What does not read is nothing.
func (look *Look) lately() map[string]*newcomer {
	late := make(map[string]*newcomer)

	content, err := os.ReadFile(filepath.Join(look.State, entrants))
	if err != nil || json.Unmarshal(content, &late) != nil {
		return make(map[string]*newcomer)
	}

	return late
}

func (look *Look) keepsLate(late map[string]*newcomer) error {
	file := filepath.Join(look.State, entrants)
	if len(late) == 0 {
		err := os.Remove(file)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	}
	content, err := json.Marshal(late)
	if err != nil {
		return err
	}

	return place.Write(file, content, readable)
}

// saidBy is whose word made a file of a device what it now is, since the change of before, as
// names says it.
func (look *Look) saidBy(
	ctx context.Context,
	before, next, file string,
	names func(key string) string,
) (string, error) {
	gave, quotes, err := look.gave(ctx, next, "^"+before)
	if err != nil {
		return "", err
	}
	change := gave[file]
	if change == "" {
		if change, err = look.lost(ctx, file, next, "^"+before); err != nil || change == "" {
			return names(""), err
		}
	}

	return look.word(ctx, change, quotes, names)
}

// word is whose word a change is: of who signed it, or of whom it quotes. Who signed it may
// have made that up, but this machine.
func (look *Look) word(
	ctx context.Context,
	change string,
	quotes history.Quotes,
	names func(key string) string,
) (string, error) {
	signs, err := look.History.Signs(ctx, []string{change})
	signer, quote := signs[change], quotes[change]
	switch {
	case quote.Key == "":
		return names(signer), err
	case signer == rights.Fingerprint(look.Own.Signs):
		return names(quote.Key), err
	default:
		return names(quote.Key) + " (as " + names(signer) + " says)", err
	}
}

// gave is the first of the changes that gave each file of a device what it last held, and what
// each change of those files quotes.
func (look *Look) gave(
	ctx context.Context,
	changes ...string,
) (first map[string]string, quotes history.Quotes, err error) {
	walk, err := look.History.Walk(ctx, changes...)
	if err != nil {
		return nil, nil, err
	}
	written, quotes, err := look.History.Written(ctx, device.Folder, changes...)
	if err != nil {
		return nil, nil, err
	}
	last, first := make(map[string]string), make(map[string]string)
	for _, line := range walk {
		maps.Copy(last, written[line[0]])
	}
	for _, line := range slices.Backward(walk) {
		for file, object := range written[line[0]] {
			if object != "" && object == last[file] {
				first[file] = line[0]
			}
		}
	}

	return first, quotes, nil
}

// newcomers says who came in lately and who went, once less at each look, and no more once it
// is so no more.
func (look *Look) newcomers() ([]notice.Notice, error) {
	late := look.lately()
	if len(late) == 0 {
		return nil, nil
	}

	var said []notice.Notice
	for _, name := range slices.Sorted(maps.Keys(late)) {
		file := device.Place(name)
		_, err := os.Stat(filepath.Join(look.Folder, file))
		late[name].Looks--
		if late[name].Looks < 0 || errors.Is(err, fs.ErrNotExist) == late[name].In {
			delete(late, name)

			continue
		}
		said = append(said, notice.Notice{
			Files: []string{file}, Kind: notice.Came, Text: late[name].says(name),
		})
	}

	return said, look.keepsLate(late)
}

// says is what the owner reads of it. What they may type stands at the end.
func (newcomer *newcomer) says(name string) string {
	if newcomer.In {
		return name + " came into your folder, let in by " + newcomer.By + ". If you do not mean " +
			"it, type: sudo monad-folder put-out " + notice.Typed(name)
	}

	return name + " went out of your folder, put out by " + newcomer.By + ". If you do not mean " +
		"it, do \"If It Was Not Lost\" of installer/README.md, which begins with this, in the " +
		"folder: " + newcomer.Back
}

// keysOf is the key of each device of a state, as a signature names it.
func (look *Look) keysOf(ctx context.Context, state string) (map[string]string, error) {
	files, err := look.History.Files(ctx, state)
	if err != nil {
		return nil, err
	}
	keys := make(map[string]string)
	for _, file := range files {
		name := device.Name(file)
		if name == "" {
			continue
		}
		content, contentErr := look.History.Content(ctx, state, file)
		if contentErr != nil {
			return nil, contentErr
		}
		if one, readErr := device.Read(file, content); readErr == nil {
			keys[name] = rights.Fingerprint(one.Signs)
		}
	}

	return keys, nil
}

// whose is the device of a key, by the first of the states that has it.
func whose(key string, states ...map[string]string) string {
	for _, state := range states {
		for _, name := range slices.Sorted(maps.Keys(state)) {
			if key != "" && state[name] == key {
				return name
			}
		}
	}

	return "a device that is out since"
}

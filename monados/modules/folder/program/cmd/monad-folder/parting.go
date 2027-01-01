// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in main.go.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/data"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
)

const (
	about       = "%s: %w"
	leavesWord  = "leaves"
	putsWord    = "puts"
	readersWord = "readers"

	hosts   = "hosts/"
	machine = "/host.nix"
	people  = "people/"
	person  = "/person.nix"
	sshKeys = "sshKeys"
)

// parting is what root knows of a device that goes out. A key of SSH is named by its person,
// a slash, and its own name.
type parting struct {
	// Devices is what each device of the folder is.
	Devices map[string]string `json:"devices"`
	// Servers is each server that stays, by its name.
	Servers map[string]*server `json:"servers"`
	// Came are the servers that this machine did not know before the day that was asked. The others
	// are as they were then.
	Came []string `json:"came"`
	// Lost are the ones of then that are no more servers in the folder.
	Lost []string `json:"lost"`
	// Host is this machine.
	Host string `json:"host"`
	// Change is the one by which the device went out already, or none.
	Change string `json:"change"`
	// Files are the ones of the device that are still there.
	Files []string `json:"files"`
	// Keys are the ones of every person.
	Keys []string `json:"keys"`
	// Went are the keys that are no more since that change.
	Went []string `json:"went"`
	// Before is the folder before the day that was asked, or none that this machine knows.
	Before string `json:"before"`
	// Changed are the files that are no more as they were then, but by the change of the exit.
	Changed []string `json:"changed"`
	// WentBack says that the clock of this machine did, before that day.
	WentBack bool `json:"wentBack"`
	// Begun says whether the folder has a history.
	Begun bool `json:"begun"`
	// Wrote says whether the device could ever sign changes: each server gave it a door for them.
	Wrote bool `json:"wrote"`
}

// leaving is the word of the owner: a device, and the keys of SSH that go with it.
type leaving struct {
	Name string   `json:"name"`
	Keys []string `json:"keys"`
	// Since is when someone else may have had it, in seconds, or none to ask nothing of then.
	Since int64 `json:"since"`
}

// reader is a file of secrets that a key of no reader still opens.
type reader struct {
	File string `json:"file"`
	// Owner is the public half of the key that takes the other one off.
	Owner string `json:"owner"`
	// Values are the names of what the file holds.
	Values []string `json:"values"`
}

// state is one of the folder, and what reads the data in it.
type state struct {
	*look.Look

	nix *data.Nix
	of  string
}

// each gives a program every file with that place and end, by what stands between the two.
func (state *state) each(
	ctx context.Context,
	place, ends string,
	does func(name string, content []byte) error,
) error {
	files, err := state.History.Files(ctx, state.of)
	if err != nil {
		return err
	}
	for _, file := range files {
		name, isThere := strings.CutPrefix(file, place)
		name, isOne := strings.CutSuffix(name, ends)
		if !isThere || !isOne || strings.Contains(name, "/") {
			continue
		}
		content, readErr := state.History.Content(ctx, state.of, file)
		if readErr == nil {
			readErr = does(name, content)
		}
		if readErr != nil {
			return fmt.Errorf(about, file, readErr)
		}
	}

	return nil
}

// goes is each file of a device: its own, and those of its machine.
func (state *state) goes(ctx context.Context, name string) ([]string, error) {
	files, err := state.History.Files(ctx, state.of)

	return slices.DeleteFunc(files, func(file string) bool {
		return file != device.Place(name) && !strings.HasPrefix(file, hosts+name+"/")
	}), err
}

// keys is each key of SSH.
func (state *state) keys(ctx context.Context) ([]string, error) {
	var keys []string

	err := state.each(ctx, people, person, func(name string, content []byte) error {
		var says struct {
			Keys map[string]string `json:"sshKeys"`
		}
		err := state.nix.Read(ctx, content, &says)
		for _, key := range slices.Sorted(maps.Keys(says.Keys)) {
			keys = append(keys, name+"/"+key)
		}

		return err
	})

	return keys, err
}

// loses is the file of each person who has one of the keys, written again without it.
func (state *state) loses(ctx context.Context, keys []string) (map[string][]byte, error) {
	files := make(map[string][]byte)

	err := state.each(ctx, people, person, func(name string, content []byte) error {
		if !slices.ContainsFunc(keys, func(key string) bool { return owner(key) == name }) {
			return nil
		}
		says, held := make(map[string]any), make(map[string]any)
		if err := state.nix.Read(ctx, content, &says); err != nil {
			return err
		}
		if all, isSet := says[sshKeys].(map[string]any); isSet {
			held = all
		}
		maps.DeleteFunc(held, func(key string, _ any) bool {
			return slices.Contains(keys, name+"/"+key)
		})
		written, err := state.nix.Write(ctx, says)
		files[people+name+person] = written

		return err
	})

	return files, err
}

// machines adds each machine that has no file of its own in devices/, as one installed before
// it could have any, but the one whose file went already.
func (state *state) machines(ctx context.Context, goes string, found *parting) error {
	return state.each(ctx, hosts, machine, func(name string, _ []byte) error {
		if found.Devices[name] == "" && (name != goes || found.Change == "") {
			found.Devices[name] = "a machine that never wrote the folder"
		}

		return nil
	})
}

// parts is what the folder says of a device that goes out.
func (state *state) parts(ctx context.Context, name string) (*parting, error) {
	found := &parting{Devices: make(map[string]string), Host: state.Host}
	err := state.each(ctx, device.Folder, ".json", func(name string, content []byte) error {
		found.Devices[name] = device.Kind(content)

		return nil
	})
	if err == nil {
		found.Files, err = state.goes(ctx, name)
	}
	if err == nil {
		found.Keys, err = state.keys(ctx)
	}
	if err == nil {
		found.Servers, err = state.servers(ctx, name)
	}
	found.Wrote = found.Devices[name] == device.Writes
	if err == nil && found.Devices[name] == "" {
		err = state.past(ctx, name, found)
	}
	if err == nil {
		err = state.machines(ctx, name, found)
	}
	if err == nil && !found.Wrote {
		found.Wrote, err = state.Wrote(ctx, name)
	}

	return found, err
}

// past is when a device went out, and the keys that are no more since then.
func (state *state) past(ctx context.Context, name string, found *parting) error {
	change, err := state.Went(ctx, name)
	if err != nil || change == "" {
		return err
	}
	before := *state
	before.of = change + "~1"
	found.Change = change
	found.Went, err = before.keys(ctx)
	found.Went = slices.DeleteFunc(found.Went, func(key string) bool {
		return slices.Contains(found.Keys, key)
	})

	return err
}

// servers is each server but one. A file that does not read gives no address.
func (state *state) servers(ctx context.Context, but string) (map[string]*server, error) {
	servers := make(map[string]*server)

	err := state.each(ctx, hosts, machine, func(name string, content []byte) error {
		var says struct {
			Role map[string]any `json:"role"`
			User string         `json:"user"`
		}
		err := state.nix.Read(ctx, content, &says)
		if says.Role["workstation"] != nil || name == but {
			return err
		}
		file, fileErr := state.History.Content(ctx, state.of, device.Place(name))
		found := &server{}
		if json.Unmarshal(file, found) != nil {
			found = &server{}
		}
		found.Name, found.User, found.Cloud = name, says.User, says.Role["cloud"] != nil
		servers[name] = found

		return errors.Join(err, fileErr)
	})

	return servers, err
}

// then takes the servers as they were before the day that was asked.
func (state *state) then(ctx context.Context, but string, found *parting) error {
	then, before := make(map[string]*server), *state
	if before.of = found.Before; before.of != "" {
		var err error
		if then, err = before.servers(ctx, but); err != nil {
			return err
		}
	}
	for name := range found.Servers {
		if then[name] == nil {
			found.Came = append(found.Came, name)
		}
	}
	for name := range then {
		if found.Servers[name] == nil {
			found.Lost = append(found.Lost, name)
			delete(then, name)
		}
	}
	slices.Sort(found.Came)
	slices.Sort(found.Lost)
	found.Servers = then

	return nil
}

// hearing reads what root says, and does it in the state that a device goes out of.
func (given *settings) hearing(
	ctx context.Context,
	does func(state *state, begun bool, word *leaving) error,
) error {
	word := &leaving{}
	if err := json.NewDecoder(os.Stdin).Decode(word); err != nil {
		return err
	}

	return given.holding(ctx, func(one *look.Look) error {
		held, begun, err := one.Holds(ctx)
		if err != nil {
			return err
		}

		return does(&state{Look: one, nix: given.nix(), of: held}, begun, word)
	})
}

func (given *settings) nix() *data.Nix { return &data.Nix{Home: given.Cache, Lib: given.Lib} }

// leaves says what goes with a device.
func leaves(ctx context.Context, given *settings) error {
	return given.hearing(ctx, func(state *state, begun bool, word *leaving) error {
		found, err := state.parts(ctx, word.Name)
		if err != nil {
			return err
		}
		found.Begun = begun
		if begun && word.Since != 0 {
			past, pastErr := state.Since(ctx, time.Unix(word.Since, 0), word.Name)
			if pastErr != nil {
				return pastErr
			}
			found.Before, found.Changed, found.WentBack = past.State, past.Files, past.IsWrong
			err = state.then(ctx, word.Name, found)
		}
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(found)
	})
}

// owner is the person of a key.
func owner(key string) string {
	return strings.SplitN(key, "/", 2)[0]
}

// puts is the word by which a device goes out: it says by which change.
func puts(ctx context.Context, given *settings) error {
	return given.hearing(ctx, func(state *state, _ bool, word *leaving) error {
		files, err := state.loses(ctx, word.Keys)
		if err != nil {
			return err
		}
		goes, err := state.goes(ctx, word.Name)
		if err != nil {
			return err
		}
		for _, file := range goes {
			files[file] = nil
		}
		change, err := state.PutsOut(ctx, word.Name, files)
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(change)
	})
}

// readers says which secrets of the folder a key of no reader still opens.
func readers(ctx context.Context, given *settings) error {
	return given.holding(ctx, func(*look.Look) error {
		unread, err := given.nix().Unread(ctx, given.Folder)
		if err != nil {
			return fmt.Errorf("the folder does not say who reads its secrets: %w", err)
		}
		found := make([]reader, 0, len(unread))
		for _, file := range slices.Sorted(maps.Keys(unread)) {
			if len(unread[file].Remove) == 0 {
				continue
			}
			values, valuesErr := valuesOf(filepath.Join(given.Folder, file))
			if valuesErr != nil {
				return valuesErr
			}
			found = append(found, reader{
				File: file, Owner: unread[file].Owner.File, Values: values,
			})
		}

		return json.NewEncoder(os.Stdout).Encode(found)
	})
}

// valuesOf is the name of each value of a file of secrets: sops leaves the names in clear.
func valuesOf(file string) ([]string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	values := make(map[string]json.RawMessage)
	if err = json.Unmarshal(content, &values); err != nil {
		return nil, fmt.Errorf(about, file, err)
	}
	delete(values, "sops")

	return slices.Sorted(maps.Keys(values)), nil
}

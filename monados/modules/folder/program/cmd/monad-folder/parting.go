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

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/data"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
)

const (
	about       = "%s: %w"
	leavesWord  = "leaves"
	putsWord    = "puts"
	readersWord = "readers"

	hosts   = "hosts/"
	inJSON  = ".json"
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
	// Host is this machine.
	Host string `json:"host"`
	// Change is the one by which the device went out already, or none.
	Change string `json:"change"`
	// Wrong is why a file of data does not read, or nothing: who has the device may have written
	// it.
	Wrong string `json:"wrong"`
	// Files are the ones of the device that are still there.
	Files []string `json:"files"`
	// Keys are the ones of every person.
	Keys []string `json:"keys"`
	// Went are the keys that are no more since that change.
	Went []string `json:"went"`
	// Begun says whether the folder has a history.
	Begun bool `json:"begun"`
	// Wrote says whether the device could ever sign changes: each server gave it a door for
	// them.
	Wrote bool `json:"wrote"`
}

// leaving is the word of the owner: a device, and the keys of SSH that go with it.
type leaving struct {
	Name string   `json:"name"`
	Keys []string `json:"keys"`
}

// going is that word as the folder gets it.
type going struct {
	leaving

	// Anyway says that the device goes whatever the folder makes without it.
	Anyway bool `json:"anyway"`
}

// left is what became of that word: the change by which the device is out, or why the folder
// makes nothing without it.
type left struct {
	Change string `json:"change"`
	Wrong  string `json:"wrong"`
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
	// Read is what the data of each state say: a put-out asks the same ones again and again.
	read map[string]*data.Said
	of   string
}

// data gives a program what each file with that place and end says, by what stands between the
// two. One that does not read says nothing: no state with such a one is approved.
func (state *state) data(
	ctx context.Context,
	place, ends string,
	does func(name string, content []byte) error,
) error {
	said, err := state.says(ctx)
	if err != nil {
		return err
	}
	for _, file := range slices.Sorted(maps.Keys(said.Says)) {
		name, isOne := strings.CutPrefix(file, place)
		if !isOne {
			continue
		}
		if err = does(strings.TrimSuffix(name, ends), said.Says[file]); err != nil {
			return fmt.Errorf(about, file, err)
		}
	}

	return nil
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

// keys is each key of SSH, by its name.
func (state *state) keys(ctx context.Context) (map[string]string, error) {
	keys := make(map[string]string)

	err := state.data(ctx, people, person, func(name string, content []byte) error {
		var says struct {
			Keys map[string]string `json:"sshKeys"`
		}
		err := json.Unmarshal(content, &says)
		for key, public := range says.Keys {
			keys[name+"/"+key] = public
		}

		return err
	})

	return keys, err
}

// lacks is what changes in a state once a device is out of it with its keys: its files go, and
// the person of each key gets another one.
func (state *state) lacks(
	ctx context.Context,
	name string,
	keys, publics []string,
) (map[string][]byte, error) {
	files, err := state.loses(ctx, keys, publics)
	if err != nil {
		return nil, err
	}
	gone, err := state.goes(ctx, name)
	for _, file := range gone {
		files[file] = nil
	}

	return files, err
}

// loses is the file of each person who has one of the keys, written again without it. One is
// known by its name and by what it is: under another name it would still let in who holds it.
func (state *state) loses(
	ctx context.Context,
	names, publics []string,
) (map[string][]byte, error) {
	files := make(map[string][]byte)

	err := state.data(ctx, people, person, func(name string, content []byte) error {
		says := make(map[string]any)
		if err := json.Unmarshal(content, &says); err != nil {
			return err
		}
		held, isSet := says[sshKeys].(map[string]any)
		if !isSet {
			return nil
		}
		count := len(held)
		maps.DeleteFunc(held, func(key string, public any) bool {
			is, isText := public.(string)

			return slices.Contains(names, name+"/"+key) ||
				isText && slices.Contains(publics, bare(is))
		})
		if len(held) == count {
			return nil
		}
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
	err := state.each(ctx, device.Folder, inJSON, func(name string, content []byte) error {
		found.Devices[name] = device.Kind(content)

		return nil
	})
	if err == nil {
		found.Files, err = state.goes(ctx, name)
	}
	if err == nil {
		keys, keysErr := state.keys(ctx)
		found.Keys, err = slices.Sorted(maps.Keys(keys)), keysErr
	}
	if err == nil {
		found.Servers, err = state.servers(ctx, name)
	}
	if err == nil {
		found.Wrong, err = state.unread(ctx)
	}
	found.Wrote = found.Devices[name] == device.Writes
	if err == nil && found.Devices[name] == "" {
		err = state.past(ctx, name, found)
	}
	if err == nil {
		err = state.machines(ctx, name, found)
	}
	if err == nil && !found.Wrote {
		said, saidErr := state.Versions(ctx, name)
		found.Wrote, err = slices.ContainsFunc(said, func(content []byte) bool {
			return device.Kind(content) == device.Writes
		}), saidErr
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
	keys, err := before.keys(ctx)
	found.Went = slices.DeleteFunc(slices.Sorted(maps.Keys(keys)), func(key string) bool {
		return slices.Contains(found.Keys, key)
	})

	return err
}

// says is what the files of data of the state say.
func (state *state) says(ctx context.Context) (said *data.Said, err error) {
	known := state.read[state.of]
	if known != nil {
		return known, nil
	}
	copied, err := os.MkdirTemp(state.State, "reads-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(copied)) }()

	err = state.History.Export(ctx, state.of, copied)
	if err != nil {
		return nil, err
	}
	err = state.Within(ctx, func(ctx context.Context) (failed error) {
		said, failed = state.nix.Read(ctx, copied)

		return failed
	})
	if err != nil {
		return nil, err
	}
	state.read[state.of] = said

	return said, nil
}

// servers is each server but one. A file that does not read gives no address.
func (state *state) servers(ctx context.Context, but string) (map[string]*server, error) {
	servers := make(map[string]*server)

	err := state.data(ctx, hosts, machine, func(name string, content []byte) error {
		var says struct {
			Role map[string]any `json:"role"`
			User string         `json:"user"`
		}
		err := json.Unmarshal(content, &says)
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

// unread is why a file of data of the state does not read, or nothing.
func (state *state) unread(ctx context.Context) (string, error) {
	said, err := state.says(ctx)
	if err != nil {
		return "", err
	}
	for _, file := range slices.Sorted(maps.Keys(said.Unread)) {
		return judge.Wrong(file, data.Spoken(said.Unread[file]).Error()).Error(), nil
	}

	return "", nil
}

// hearing reads what root says, and does it in the state that a device goes out of.
func (given *settings) hearing(
	ctx context.Context,
	word any,
	does func(state *state, begun bool) error,
) error {
	if err := json.NewDecoder(os.Stdin).Decode(word); err != nil {
		return err
	}

	return given.holding(ctx, func(one *look.Look) error {
		held, begun, err := one.Holds(ctx)
		if err != nil {
			return err
		}

		return does(&state{
			Look: one, nix: given.nix(), of: held, read: make(map[string]*data.Said),
		}, begun)
	})
}

// tree is where the state that the owner approved is: the secrets and the servers work on that,
// and not on what the folder holds by then.
func (given *settings) tree() string { return filepath.Join(given.Cache, "tree") }

func (given *settings) nix() *data.Nix { return &data.Nix{Home: given.Cache, Lib: given.Lib} }

// leaves says what goes with a device.
func leaves(ctx context.Context, given *settings) error {
	word := &leaving{}

	return given.hearing(ctx, word, func(state *state, begun bool) error {
		found, err := state.parts(ctx, word.Name)
		if err != nil {
			return err
		}
		found.Begun = begun

		return json.NewEncoder(os.Stdout).Encode(found)
	})
}

// owner is the person of a key.
func owner(key string) string {
	return strings.SplitN(key, "/", 2)[0]
}

// puts is the word by which a device goes out: it says by which change.
func puts(ctx context.Context, given *settings) error {
	word := &going{}

	return given.hearing(ctx, word, func(state *state, _ bool) error {
		files, err := state.lacks(ctx, word.Name, word.Keys, nil)
		if err != nil {
			return err
		}
		found := &left{}
		found.Change, err = state.PutsOut(ctx, &look.Parting{
			Anyway: word.Anyway, Files: files, Name: word.Name,
		})
		if stays, isStay := errors.AsType[*look.StayError](err); isStay && stays.IsWrong {
			found.Wrong, err = stays.Why, nil
		}
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(found)
	})
}

// readers says which secrets of the folder a key of no reader still opens.
func readers(ctx context.Context, given *settings) error {
	return given.holding(ctx, func(*look.Look) error {
		unread, err := given.nix().Unread(ctx, given.tree())
		if err != nil {
			return fmt.Errorf("the folder does not say who reads its secrets: %w", err)
		}
		found := make([]reader, 0, len(unread))
		for _, file := range slices.Sorted(maps.Keys(unread)) {
			if len(unread[file].Remove) == 0 {
				continue
			}
			values, valuesErr := valuesOf(filepath.Join(given.tree(), file))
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

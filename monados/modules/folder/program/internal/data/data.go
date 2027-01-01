// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package data reads and writes the files of the folder that hold data in Nix, and asks the
// folder who reads its secrets. It is Nix that does each: no text is put together by hand.
//
// A file is read as a machine reads it, by its place and with what it imports: what a machine is
// made of, and nobody else can read, would hide who enters it.
//
//nolint:maintidx,wrapcheck // Nix is the pinned one, and says what fails.
package data

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	each        = "f"
	evaluates   = "--eval"
	expression  = "--expr"
	instantiate = "nix-instantiate"
	inJSON      = "--json"
	named       = "--argstr"
	ours        = 0o600
	strictly    = "--strict"
)

var (
	//go:embed read.nix
	reads string
	//go:embed write.nix
	writes string
)

// Nix is the one of this machine.
type Nix struct {
	// Home is where it keeps what it fetched.
	Home string
	// Lib is the library of nixpkgs.
	Lib string
	// Name is the program, or none for the one that is found.
	Name string
}

// Owner is whose key opens a file of secrets.
type Owner struct {
	// File is the public half of that key.
	File string `json:"file"`
}

// Change is a file of secrets that is not encrypted for its readers.
type Change struct {
	Owner Owner `json:"owner"`
	// Remove is each key that still opens it and is of no reader.
	Remove []string `json:"remove"`
}

// Said is what the files of data of a folder say, by their places.
type Said struct {
	// Says is in JSON, of a machine only who it is for.
	Says map[string]json.RawMessage
	// Unread is why the others do not read.
	Unread map[string]error
}

// Read is what the files of data of a folder say. Nix reads that folder and nothing else, as it
// does for a machine, and never what its flake.nix says.
func (nix *Nix) Read(ctx context.Context, folder string) (said *Said, err error) {
	held, err := files(os.DirFS(folder))
	if err != nil || len(held) == 0 {
		return &Said{}, err
	}
	places := make(map[string]string, len(held))
	for place, file := range held {
		places[each+strconv.Itoa(place)] = file
	}
	beside, err := os.MkdirTemp(folder, "reads-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(beside)) }()

	listed, err := json.Marshal(places)
	if err == nil {
		err = os.WriteFile(filepath.Join(beside, "files.json"), listed, ours)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(beside, "flake.nix"), []byte(reads), ours)
	}
	if err != nil {
		return nil, err
	}

	return nix.reads(ctx, "path:"+folder+"?dir="+filepath.Base(beside)+"#data", places)
}

// Unread is each file of secrets of a folder that is not encrypted for its readers.
func (nix *Nix) Unread(ctx context.Context, folder string) (map[string]*Change, error) {
	unread := make(map[string]*Change)
	if err := nix.says(ctx, "path:"+folder+"#lib.secrets.plan", &unread); err != nil {
		return nil, Spoken(err)
	}

	return unread, nil
}

// Write is the file of data that says a value.
func (nix *Nix) Write(ctx context.Context, value any) (written []byte, err error) {
	content, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("no file says it: %w", err)
	}
	beside, err := os.MkdirTemp("", "writes-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(beside)) }()

	file := filepath.Join(beside, "value.json")
	err = os.WriteFile(file, content, ours)
	if err != nil {
		return nil, err
	}
	written, err = nix.runs(instantiate).Output(ctx, nil, evaluates, strictly, "--raw",
		expression, writes, named, "lib", nix.Lib, named, "value", file)
	if err != nil {
		return nil, Spoken(err)
	}

	return written, nil
}

// reads is what each of these files says by its name in an output. Only when one of them does
// not read they are asked one by one: which one it is, Nix says in many ways.
func (nix *Nix) reads(
	ctx context.Context,
	output string,
	places map[string]string,
) (*Said, error) {
	said := &Said{Says: make(map[string]json.RawMessage), Unread: make(map[string]error)}
	all := make(map[string]json.RawMessage)
	isWhole := nix.says(ctx, output, &all) == nil
	for name, file := range places {
		one, err := all[name], error(nil)
		if !isWhole {
			err = nix.says(ctx, output+"."+name, &one)
		}
		if err != nil {
			said.Unread[file] = err
		} else {
			said.Says[file] = one
		}
	}

	return said, ctx.Err()
}

func (nix *Nix) runs(name string) *command.Command {
	return &command.Command{
		Environment: []string{"HOME=" + nix.Home, "LC_ALL=C", "PATH=" + os.Getenv("PATH")},
		Name:        name,
	}
}

// says is what an output of a flake is. Nix writes nothing, and builds nothing to know it.
func (nix *Nix) says(ctx context.Context, output string, into any) error {
	said, err := nix.runs(cmp.Or(nix.Name, "nix")).Output(ctx, nil, "--extra-experimental-features",
		"nix-command flakes", "eval", "--read-only", "--no-update-lock-file", "--no-eval-cache",
		"--option", "allow-import-from-derivation", "false", inJSON, output)
	if err != nil {
		return err
	}

	return json.Unmarshal(said, into)
}

// Spoken is an error in the words of Nix alone.
func Spoken(err error) error {
	if ended, failed := errors.AsType[*command.EndError](err); failed {
		return errors.New(ended.Said) //nolint:err113 // The words are of Nix.
	}

	return err
}

// files are the ones of data of a folder: one for each machine, and one for each person.
func files(folder fs.FS) ([]string, error) {
	hosts, failed := fs.Glob(folder, "hosts/*/host.nix")
	people, err := fs.Glob(folder, "people/*/person.nix")

	return slices.Concat(hosts, people), errors.Join(failed, err)
}

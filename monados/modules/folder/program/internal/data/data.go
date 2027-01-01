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
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	letter      = "f"
	hosts       = "hosts/"
	evaluates   = "--eval"
	expression  = "--expr"
	instantiate = "nix-instantiate"
	inJSON      = "--json"
	ours        = 0o600
	strictly    = "--strict"
)

var (
	// ErrForm says that a file reads, and is not what its place says.
	ErrForm = errors.New("it is no data of a machine or of a person")
	// ErrSlow says that Nix did not end in time.
	ErrSlow = errors.New("Nix did not end with it in time")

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
	// Wait is how long it may read all the files of a folder, then again as long for each by
	// itself once one of them does not read, or none for as long as it takes.
	Wait time.Duration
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

// Read is what the files of data of a folder say. Nix reads that folder and nothing else, as it
// does for a machine, and never what its flake.nix says.
func (nix *Nix) Read(ctx context.Context, folder string) (said *Said, err error) {
	held, err := files(os.DirFS(folder))
	if err != nil || len(held) == 0 {
		return &Said{}, err
	}
	places := make(map[string]string, len(held))
	for place, file := range held {
		places[letter+strconv.Itoa(place)] = file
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
		return nil, spoken(err)
	}

	return unread, nil
}

// Write is the file of data that says a value. Nix reads the value as its input: a word of a
// command holds no long one.
func (nix *Nix) Write(ctx context.Context, value any) ([]byte, error) {
	content, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("no file says it: %w", err)
	}
	written, err := nix.runs(instantiate).Output(ctx, content, evaluates, strictly, "--raw",
		expression, writes, "--argstr", "lib", nix.Lib, "--arg-from-stdin", "value")
	if err != nil {
		return nil, spoken(err)
	}

	return written, nil
}

// each asks these files one by one, and is why some of them do not read. Each has a short time
// first, and the ones that did not end twice as long then: some that never end take no time from
// the others, whatever their names.
func (nix *Nix) each(
	ctx context.Context,
	output string,
	names []string,
	all map[string]json.RawMessage,
) map[string]error {
	const first = 32

	failed := make(map[string]error)
	apart, end := nix.within(ctx, nix.Wait)
	defer end()

	for wait := nix.Wait / first; len(names) > 0; wait *= 2 {
		names = slices.DeleteFunc(names, func(name string) bool {
			var says json.RawMessage
			failed[name] = nix.soon(apart, wait, output+"."+name, &says)
			all[name] = says

			return !errors.Is(failed[name], ErrSlow)
		})
		if apart.Err() != nil {
			break
		}
	}

	return failed
}

// reads is what each of these files says by its name in an output. Only when one of them does
// not read they are asked one by one: which one it is, Nix says in many ways, or never.
func (nix *Nix) reads(
	ctx context.Context,
	output string,
	places map[string]string,
) (*Said, error) {
	said := &Said{
		Hosts: make(map[string]*Host), People: make(map[string]*Person),
		Unread: make(map[string]error),
	}
	all := make(map[string]json.RawMessage)
	failed := make(map[string]error)
	if nix.soon(ctx, nix.Wait, output, &all) != nil {
		failed = nix.each(ctx, output, slices.Sorted(maps.Keys(places)), all)
	}
	for name, file := range places {
		err := failed[name]
		if err == nil {
			err = said.takes(file, all[name])
		}
		if err != nil {
			said.Unread[file] = err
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

// soon is says, or ErrSlow once that took too long.
func (nix *Nix) soon(ctx context.Context, wait time.Duration, output string, into any) error {
	limited, end := nix.within(ctx, wait)
	defer end()

	err := nix.says(limited, output, into)
	if err != nil && errors.Is(limited.Err(), context.DeadlineExceeded) {
		return ErrSlow
	}

	return err
}

// within is a while that ends, when this Nix has to be quick.
func (nix *Nix) within(
	ctx context.Context,
	wait time.Duration,
) (limited context.Context, end context.CancelFunc) {
	if nix.Wait == 0 {
		return context.WithCancel(ctx)
	}

	return context.WithTimeout(ctx, wait)
}

// spoken is an error in the words of Nix alone.
func spoken(err error) error {
	if ended, failed := errors.AsType[*command.EndError](err); failed {
		return errors.New(ended.Said) //nolint:err113 // The words are of Nix.
	}

	return err
}

// files are the ones of data of a folder: one for each machine, and one for each person.
func files(folder fs.FS) ([]string, error) {
	machines, failed := fs.Glob(folder, hosts+"*/host.nix")
	people, err := fs.Glob(folder, "people/*/person.nix")

	return slices.Concat(machines, people), errors.Join(failed, err)
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package data reads and writes the files of the folder that hold data in Nix, and asks the
// folder who reads its secrets. It is Nix that does each: no text is put together by hand.
//
//nolint:maintidx,wrapcheck // Nix is the pinned one, and says what fails.
package data

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	evaluates   = "--eval"
	expression  = "--expr"
	instantiate = "nix-instantiate"
	inJSON      = "--json"
	named       = "--argstr"
	strictly    = "--strict"
)

//go:embed write.nix
var writes string

// Nix is the one of this machine.
type Nix struct {
	// Home is where it keeps what it fetched.
	Home string
	// Lib is the library of nixpkgs.
	Lib string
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

// Read is what a file of data says. It reads nothing beside it.
func (nix *Nix) Read(ctx context.Context, content []byte, into any) error {
	said, err := nix.runs(instantiate).Output(ctx, nil, evaluates, strictly, inJSON,
		"--option", "pure-eval", "true", expression, string(content))
	if err != nil {
		return spoken(err)
	}

	return json.Unmarshal(said, into)
}

// Unread is each file of secrets of a folder that is not encrypted for its readers.
func (nix *Nix) Unread(ctx context.Context, folder string) (map[string]*Change, error) {
	said, err := nix.runs("nix").Output(ctx, nil, "--extra-experimental-features",
		"nix-command flakes", "eval", "--read-only", "--no-update-lock-file", "--no-eval-cache",
		inJSON, "path:"+folder+"#lib.secrets.plan")
	if err != nil {
		return nil, spoken(err)
	}
	unread := make(map[string]*Change)
	err = json.Unmarshal(said, &unread)

	return unread, err
}

// Write is the file of data that says a value.
func (nix *Nix) Write(ctx context.Context, value any) ([]byte, error) {
	content, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("no file says it: %w", err)
	}
	written, err := nix.runs(instantiate).Output(ctx, nil, evaluates, strictly, "--raw",
		expression, writes, named, "lib", nix.Lib, named, "value", string(content))
	if err != nil {
		return nil, spoken(err)
	}

	return written, nil
}

func (nix *Nix) runs(name string) *command.Command {
	return &command.Command{
		Environment: []string{"HOME=" + nix.Home, "LC_ALL=C", "PATH=" + os.Getenv("PATH")},
		Name:        name,
	}
}

// spoken is an error in the words of Nix alone.
func spoken(err error) error {
	if ended, failed := errors.AsType[*command.EndError](err); failed {
		return errors.New(ended.Said) //nolint:err113 // The words are of Nix.
	}

	return err
}

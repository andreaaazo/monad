// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package judge says which machines a folder makes, by the same evaluation that an
// update does, and which one this machine keeps.
package judge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	output = "nixosConfigurations"
	system = ".config.system.build.toplevel.outPath"
)

var (
	// ErrFetch says that Nix lacks what the folder names, and cannot fetch it now.
	ErrFetch = errors.New("cannot be judged without a network")
	// ErrMachine says that a machine does not evaluate.
	ErrMachine = errors.New("does not evaluate")

	unreachable = []string{"unable to download", "Could not resolve host", "Couldn't connect"}
)

// Judge evaluates folders.
type Judge struct {
	// Nix is the program.
	Nix string
	// Kept is the profile that holds the system this machine starts.
	Kept string
	// Home is where Nix keeps what it fetched.
	Home string
}

// Keeps is the system that this machine keeps: the one of its last nh os switch.
func (judge *Judge) Keeps() (string, error) {
	kept, err := filepath.EvalSymlinks(judge.Kept)
	if err != nil {
		return "", fmt.Errorf("the system that this machine keeps: %w", err)
	}

	return kept, nil
}

// Makes is the system of each machine of a folder. They are evaluated one at a time, as
// each takes hundreds of MiB.
func (judge *Judge) Makes(ctx context.Context, folder string) (map[string]string, error) {
	nix := command.Command{
		Environment: []string{"HOME=" + judge.Home, "PATH=" + os.Getenv("PATH"), "LC_ALL=C"},
		Name:        judge.Nix,
		Words: []string{
			"--extra-experimental-features", "nix-command flakes", "eval", "--read-only",
			"--no-write-lock-file", "--no-eval-cache",
		},
	}
	flake := "path:" + folder + "#" + output

	listed, err := nix.Output(ctx, nil, "--json", flake, "--apply", "builtins.attrNames")
	if err != nil {
		return nil, wrong("the folder", err)
	}

	var names []string
	if err = json.Unmarshal(listed, &names); err != nil {
		return nil, fmt.Errorf("the machines of the folder: %w", err)
	}

	systems := make(map[string]string, len(names))
	for _, name := range names {
		made, evalErr := nix.Text(ctx, "--raw", flake+"."+name+system)
		if evalErr != nil {
			return nil, wrong(name, evalErr)
		}
		systems[name] = made
	}

	return systems, nil
}

// wrong keeps the last line that Nix said, which is the error itself.
func wrong(what string, err error) error {
	failure, failed := errors.AsType[*command.Failure](err)
	if !failed {
		return fmt.Errorf("%s: %w", what, err)
	}
	for _, words := range unreachable {
		if strings.Contains(failure.Said, words) {
			return fmt.Errorf("%s %w", what, ErrFetch)
		}
	}
	lines := strings.Split(failure.Said, "\n")

	return fmt.Errorf("%s %w: %s", what, ErrMachine, strings.TrimSpace(lines[len(lines)-1]))
}

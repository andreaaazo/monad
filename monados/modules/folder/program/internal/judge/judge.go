// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package judge says which machines a folder makes, by the same evaluation that an
// update does, and which one this machine keeps.
//
//nolint:maintidx,wrapcheck // Nix is the pinned one, and names what fails.
package judge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	because = "%s %w: %s"
	inJSON  = "--json"
	never   = "false"
	option  = "--option"
	output  = "nixosConfigurations"
	system  = ".config.system.build.toplevel"
	whole   = "the folder"
)

// Unlocked is why a folder whose inputs are not those of its lock does not evaluate.
const Unlocked = "flake.lock does not match flake.nix"

var (
	// ErrFetch says that Nix lacks what the folder names, and cannot fetch it now.
	ErrFetch = errors.New("cannot be judged without a network")
	// ErrLater says that Nix itself could not work: no word on the folder.
	ErrLater = errors.New("cannot be judged now")
	// ErrMachine says that a machine does not evaluate.
	ErrMachine = errors.New("does not evaluate")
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

// Builds is the system that nh would build of a machine of a folder. What that machine says of
// itself is what a flake.nix wrote, which may name one system and build another: so Nix gets the
// words of nh, and says what it would build, and builds nothing, for the evaluation neither.
func (judge *Judge) Builds(ctx context.Context, folder, name string) (string, error) {
	printed, err := judge.asks("build", "--dry-run", "--no-link",
		option, "allow-import-from-derivation", never, option, "substitute", never,
	).Output(ctx, nil, inJSON, "path:"+folder+"#"+output+"."+name+system)
	if err != nil {
		return "", explain(name, err)
	}
	var (
		paths []string
		built []struct {
			Outputs map[string]string `json:"outputs"`
		}
	)
	if json.Unmarshal(printed, &paths) == nil && len(paths) == 1 {
		return paths[0], nil
	}
	if json.Unmarshal(printed, &built) == nil && len(built) == 1 && len(built[0].Outputs) == 1 &&
		built[0].Outputs["out"] != "" {
		return built[0].Outputs["out"], nil
	}

	return "", Wrong(name, "it is no one system")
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
// each takes hundreds of MiB. Nix reads what the lock of the folder holds and nothing more: an
// input that it lacks may be any place of this machine.
func (judge *Judge) Makes(ctx context.Context, folder string) (map[string]string, error) {
	nix := judge.asks("eval", "--read-only")
	flake := "path:" + folder + "#" + output

	listed, err := nix.Output(ctx, nil, inJSON, flake, "--apply", "builtins.attrNames")
	if err != nil {
		return nil, explain(whole, err)
	}

	var names []string
	if err = json.Unmarshal(listed, &names); err != nil {
		return nil, fmt.Errorf("the machines of the folder: %w", err)
	}

	systems := make(map[string]string, len(names))
	for _, name := range names {
		made, evalErr := nix.Text(ctx, "--raw", flake+"."+name+system)
		if evalErr != nil {
			return nil, explain(name, evalErr)
		}
		systems[name] = made
	}

	return systems, nil
}

// asks is Nix for a word, with what it always gets.
func (judge *Judge) asks(words ...string) *command.Command {
	return &command.Command{
		Environment: []string{"HOME=" + judge.Home, "PATH=" + os.Getenv("PATH"), "LC_ALL=C"},
		Name:        judge.Nix,
		Words: slices.Concat([]string{"--extra-experimental-features", "nix-command flakes"},
			words, []string{"--no-update-lock-file", "--no-eval-cache"}),
	}
}

// IsLater says whether an error is no word on the folder, so that it is asked again. A flake.nix
// may say the same by itself: then it is not taken, and stops nothing else.
func IsLater(err error) bool { return errors.Is(err, ErrFetch) || errors.Is(err, ErrLater) }

// Wrong is a machine, or the folder, that does not evaluate, and why.
func Wrong(what, why string) error {
	return fmt.Errorf(because, what, ErrMachine, why)
}

// explain tells a fault of the folder from what says nothing of it: a fetch with no
// network, or a Nix that was stopped, or that ran out of memory. It looks at the last error alone:
// what Nix says before it may be a word of the folder.
func explain(what string, err error) error {
	ended, failed := errors.AsType[*command.EndError](err)
	if !failed || ended.Code != 1 {
		return fmt.Errorf("%s: %w", what, err)
	}
	why := reason(ended.Said)
	for _, words := range []string{
		"cannot connect to socket", "No space left on device", "Too many open files",
		"Cannot allocate memory",
	} {
		if strings.Contains(why, words) {
			return fmt.Errorf(because, what, ErrLater, why)
		}
	}
	for _, words := range []string{
		"unable to download", "Could not resolve host", "Couldn't connect",
	} {
		if strings.Contains(why, words) {
			return fmt.Errorf("%s %w", what, ErrFetch)
		}
	}

	if strings.Contains(ended.Said, "requires lock file changes") {
		return Wrong(whole, Unlocked)
	}

	return Wrong(what, why)
}

// reason is the error that Nix says last, on one line, without the lines of source below it.
func reason(said string) string {
	const longest = 400

	lines := strings.Split(said, "\n")
	from := 0
	for number, line := range lines {
		lines[number] = strings.TrimSpace(line)
		if strings.HasPrefix(lines[number], "error:") {
			from = number
		}
	}
	source := regexp.MustCompile(`^\d*\|`)
	lines = slices.DeleteFunc(lines[from:], func(line string) bool {
		return line == "" || source.MatchString(line)
	})
	text := regexp.MustCompile(`/nix/store/[^/]+/`).ReplaceAllString(strings.Join(lines, " "), "")
	if letters := []rune(text); len(letters) > longest {
		return string(letters[:longest])
	}

	return text
}

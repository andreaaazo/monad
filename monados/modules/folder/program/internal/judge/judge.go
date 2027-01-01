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
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/data"
)

const (
	apply   = "--apply"
	because = "%s %w: %s"
	inJSON  = "--json"
	never   = "false"
	option  = "--option"
	output  = "nixosConfigurations"
	enters  = "builtins.mapAttrs (_: user: user.openssh.authorizedKeys.keys " +
		"++ map builtins.readFile user.openssh.authorizedKeys.keyFiles)"
	system = ".config.system.build.toplevel"
	users  = ".config.users.users"
	whole  = "the folder"
)

// Unlocked is why a folder whose inputs are not those of its lock does not evaluate.
const Unlocked = "flake.lock does not match flake.nix"

var (
	// ErrFetch says that Nix lacks what the folder names, and cannot fetch it now.
	ErrFetch = errors.New("cannot be judged without a network")
	// ErrLater says that Nix itself could not work: no word on the folder.
	ErrLater = errors.New("cannot be judged now")
	// ErrStopped says the same of a Nix that did not come to its end: what the folder says may be
	// why.
	ErrStopped = fmt.Errorf("%w", ErrLater)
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
	// Wait is how long Nix may take for each answer, as on one machine, or none for as long as it
	// takes: somebody else may have written what never ends, while an owner waits.
	Wait time.Duration
}

// Builds is the system that nh would build of a machine of a folder. What that machine says of
// itself is what a flake.nix wrote, which may name one system and build another: so Nix gets the
// words of nh, and says what it would build, and builds nothing, for the evaluation neither.
func (judge *Judge) Builds(ctx context.Context, folder, name string) (string, error) {
	printed, err := judge.says(ctx, name, judge.asks("build", "--dry-run", "--no-link",
		option, "allow-import-from-derivation", never, option, "substitute", never,
	), inJSON, "path:"+folder+"#"+output+"."+name+system)
	if err != nil {
		return "", err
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

// Enters is each public key of SSH that a machine of a folder lets in, by the account that it
// enters.
func (judge *Judge) Enters(
	ctx context.Context,
	folder, machine string,
) (map[string][]string, error) {
	told, err := judge.says(ctx, machine, judge.evaluates(), inJSON,
		"path:"+folder+"#"+output+"."+machine+users, apply, enters)
	if err != nil {
		return nil, err
	}

	keys := make(map[string][]string)
	if err = json.Unmarshal(told, &keys); err != nil {
		return nil, fmt.Errorf("who enters %s: %w", machine, err)
	}

	return keys, nil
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
// input that it lacks may be any place of this machine. The data of each machine and person must
// read by themselves too: a put-out asks them who enters.
func (judge *Judge) Makes(ctx context.Context, folder string) (map[string]string, error) {
	if err := judge.reads(ctx, folder); err != nil {
		return nil, err
	}
	nix := judge.evaluates()
	flake := "path:" + folder + "#" + output

	listed, err := judge.says(ctx, whole, nix, inJSON, flake, apply, "builtins.attrNames")
	if err != nil {
		return nil, err
	}

	var names []string
	if err = json.Unmarshal(listed, &names); err != nil {
		return nil, fmt.Errorf("the machines of the folder: %w", err)
	}

	systems := make(map[string]string, len(names))
	for _, name := range names {
		made, evalErr := judge.says(ctx, name, nix, "--raw", flake+"."+name+system)
		if evalErr != nil {
			return nil, evalErr
		}
		systems[name] = strings.TrimSpace(string(made))
	}

	return systems, nil
}

// Renews moves an input of a folder, with all that it brings, to the newest at its address. Nix
// gets a home for this alone: with no network it would give the newest that it heard of there
// before, and call it the newest.
func (judge *Judge) Renews(ctx context.Context, folder, input string) (err error) {
	home, err := os.MkdirTemp("", "renews-*")
	if err != nil {
		return fmt.Errorf("a home for Nix: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(home)) }()

	_, err = judge.says(ctx, whole, judge.at(home, "flake", "update", input),
		"--flake", "path:"+folder)

	return err
}

// asks is Nix for a word on a folder as it is: it changes no lock.
func (judge *Judge) asks(words ...string) *command.Command {
	return judge.at(judge.Home, append(words, "--no-update-lock-file", "--no-eval-cache")...)
}

// at is Nix with a home, and with nothing of the shell that started this program.
func (judge *Judge) at(home string, words ...string) *command.Command {
	return &command.Command{
		Environment: []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "LC_ALL=C"},
		Name:        judge.Nix,
		Words: slices.Concat(
			[]string{"--extra-experimental-features", "nix-command flakes"}, words,
		),
	}
}

// evaluates is Nix that says what a folder makes, and writes nothing.
func (judge *Judge) evaluates() *command.Command { return judge.asks("eval", "--read-only") }

// reads is why a file of data of a folder does not read, or nothing.
func (judge *Judge) reads(ctx context.Context, folder string) error {
	const quick = 6

	said, err := (&data.Nix{Home: judge.Home, Name: judge.Nix, Wait: judge.Wait / quick}).
		Read(ctx, folder)
	if err != nil {
		return err
	}
	for _, file := range slices.Sorted(maps.Keys(said.Unread)) {
		return Unread(file, said.Unread[file])
	}

	return nil
}

// says is what Nix says of a machine, or of the folder, in time.
func (judge *Judge) says(
	ctx context.Context,
	what string,
	nix *command.Command,
	words ...string,
) ([]byte, error) {
	limited, end := context.WithCancel(ctx)
	if judge.Wait > 0 {
		limited, end = context.WithTimeout(ctx, judge.Wait)
	}
	defer end()

	said, err := nix.Output(limited, nil, words...)
	if err != nil && ctx.Err() == nil && limited.Err() != nil {
		return nil, fmt.Errorf("%s %w: Nix did not end in %s", what, ErrStopped, judge.Wait)
	}
	if err != nil {
		return nil, explain(what, err)
	}

	return said, nil
}

// IsLater says whether an error is no word on the folder, so that it is asked again. A flake.nix
// may say the same by itself: then it is not taken, and stops nothing else.
func IsLater(err error) bool { return errors.Is(err, ErrFetch) || errors.Is(err, ErrLater) }

// Unread is a file of data that does not read by itself, and why.
func Unread(file string, err error) error {
	if errors.Is(err, data.ErrForm) {
		return Wrong(file, err.Error())
	}

	return explain(file, err)
}

// Wrong is a machine, or the folder, that does not evaluate, and why.
func Wrong(what, why string) error {
	return fmt.Errorf(because, what, ErrMachine, why)
}

// explain tells a fault of the folder from what says nothing of it: a fetch with no
// network, or a Nix that was stopped, or that ran out of memory. It looks at the last error alone:
// what Nix says before it may be a word of the folder.
func explain(what string, err error) error {
	ended, failed := errors.AsType[*command.EndError](err)
	if !failed {
		return fmt.Errorf("%s: %w", what, err)
	}
	if ended.Code != 1 {
		return fmt.Errorf(because, what, ErrStopped, "Nix was stopped, as when the memory is full")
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

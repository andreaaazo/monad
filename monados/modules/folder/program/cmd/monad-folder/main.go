// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main keeps the history of the folder of an owner's machines and people.
//
//nolint:gosec,maintidx,wrapcheck // The names are of this program, and each error says them.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	exitFailure = 1
	exitUsage   = 64
	files       = 0o600
	holds       = 300_000
	longest     = 9 * time.Minute
	looks       = "look"
	nix         = "nix"
	reads       = 10_000
	stops       = "stopped"
)

var (
	errKey = errors.New("the agent holds no key of this device, or more than one. " +
		"To see why, type: journalctl --unit monad-folder-key")
	errStopped = errors.New("it was stopped before its end")
	errUsage   = errors.New("usage: monad-folder <settings> look|stopped")
)

type settings struct {
	Agent  string `json:"agent"`
	Cache  string `json:"cache"`
	Folder string `json:"folder"`
	Host   string `json:"host"`
	Kept   string `json:"kept"`
	Run    string `json:"run"`
	State  string `json:"state"`
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("monad-folder: ")

	stopped, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ctx, end := context.WithTimeout(stopped, longest)
	err := run(ctx, os.Args[1:])

	end()
	stop()

	switch {
	case errors.Is(err, errUsage):
		log.Print(err)
		os.Exit(exitUsage)
	case err != nil:
		log.Print(err)
		os.Exit(exitFailure)
	default:
	}
}

func run(ctx context.Context, words []string) error {
	const count = 2

	if len(words) != count || words[1] != looks && words[1] != stops {
		return errUsage
	}
	content, err := os.ReadFile(words[0])
	if err != nil {
		return fmt.Errorf("the settings: %w", err)
	}

	var given settings
	if err = json.Unmarshal(content, &given); err != nil {
		return fmt.Errorf("the settings do not read: %w", err)
	}

	if words[1] == stops {
		err = stopped(os.Getenv("EXIT_CODE"), os.Getenv("EXIT_STATUS"))
	} else if err = once(ctx, &given); errors.Is(ctx.Err(), context.Canceled) {
		return err
	}
	if err != nil {
		return look.Fail(given.State, err)
	}

	return nil
}

// stopped is what systemd says of a look that could not say it: one that was killed, as
// past its memory, or that a fault of its own ended.
func stopped(code, status string) error {
	if code == "exited" && (status == "0" || status == strconv.Itoa(exitFailure)) {
		return nil
	}

	return fmt.Errorf("%w: %s, %s", errStopped, code, status)
}

func key(ctx context.Context, agent string) (string, error) {
	adds := command.Command{Environment: []string{"SSH_AUTH_SOCK=" + agent}, Name: "ssh-add"}
	held, err := adds.Text(ctx, "-L")
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code == 1 {
		return "", errKey
	}
	if err != nil {
		return "", err
	}
	words := strings.Fields(held)
	if strings.Contains(held, "\n") || len(words) < 2 {
		return "", errKey
	}

	return words[0] + " " + words[1], nil
}

func once(ctx context.Context, given *settings) (err error) {
	release, err := place.Hold(filepath.Join(given.State, "held"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()

	signs, err := key(ctx, given.Agent)
	if err != nil {
		return err
	}
	kept, err := history.Open(ctx, &history.Settings{
		Agent: given.Agent, Folder: given.Folder, Git: "git", Key: signs, Keygen: "ssh-keygen",
		Name: given.Host, Place: filepath.Join(given.State, "history"),
	})
	if err != nil {
		return err
	}
	if failed := unlock(ctx, kept, given.Run); failed != nil {
		return failed
	}

	return (&look.Look{
		Folder: given.Folder, History: kept, Host: given.Host, Key: signs, State: given.State,
		Judge:  &judge.Judge{Home: given.Cache, Kept: given.Kept, Nix: nix},
		Limits: look.Limits{Hold: holds, Read: reads}, Run: given.Run,
	}).Once(ctx)
}

// unlock clears what a power cut left, at the first look after a start: run is empty then.
func unlock(ctx context.Context, kept *history.History, run string) error {
	mark := filepath.Join(run, "unlocked")
	if _, err := os.Stat(mark); err == nil {
		return nil
	}
	if err := kept.Unlock(ctx); err != nil {
		return err
	}
	if err := os.WriteFile(mark, nil, files); err != nil {
		return fmt.Errorf("the mark of the first look: %w", err)
	}

	return nil
}

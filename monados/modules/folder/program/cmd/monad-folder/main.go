// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main keeps the history of the folder of an owner's machines and people.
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
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
)

const (
	exitFailure = 1
	exitUsage   = 64
	folders     = 0o700
)

var (
	errKey   = errors.New("the agent holds no key of this device, or more than one")
	errUsage = errors.New("usage: monad-folder <settings> look")
)

type settings struct {
	Agent  string `json:"agent"`
	Folder string `json:"folder"`
	Host   string `json:"host"`
	Kept   string `json:"kept"`
	State  string `json:"state"`
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("monad-folder: ")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])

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

	if len(words) != count || words[1] != "look" {
		return errUsage
	}
	content, err := os.ReadFile(words[0]) //nolint:gosec // The unit gives its settings.
	if err != nil {
		return fmt.Errorf("the settings: %w", err)
	}

	var given settings
	if err = json.Unmarshal(content, &given); err != nil {
		return fmt.Errorf("the settings do not read: %w", err)
	}

	return once(ctx, &given)
}

func key(ctx context.Context, agent string) (string, error) {
	adds := command.Command{Environment: []string{"SSH_AUTH_SOCK=" + agent}, Name: "ssh-add"}
	held, err := adds.Text(ctx, "-L")
	if err != nil {
		return "", err //nolint:wrapcheck // It names the program.
	}
	words := strings.Fields(held)
	if strings.Contains(held, "\n") || len(words) < 2 {
		return "", errKey
	}

	return words[0] + " " + words[1], nil
}

func once(ctx context.Context, given *settings) error {
	signs, err := key(ctx, given.Agent)
	if err != nil {
		return err
	}
	cache := filepath.Join(given.State, "nix")
	if err = os.MkdirAll(cache, folders); err != nil {
		return fmt.Errorf("the folder of Nix: %w", err)
	}
	kept, err := history.Open(ctx, &history.Settings{
		Agent:  given.Agent,
		Folder: given.Folder,
		Git:    "git",
		Key:    signs,
		Keygen: "ssh-keygen",
		Name:   given.Host,
		Place:  filepath.Join(given.State, "history"),
	})
	if err != nil {
		return err //nolint:wrapcheck // It says what it did.
	}
	one := look.Look{
		Folder:  given.Folder,
		History: kept,
		Host:    given.Host,
		Judge:   &judge.Judge{Home: cache, Kept: given.Kept, Nix: "nix"},
		Key:     signs,
		State:   given.State,
	}

	return one.Once(ctx) //nolint:wrapcheck // As above.
}

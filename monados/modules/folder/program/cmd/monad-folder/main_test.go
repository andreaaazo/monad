// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,maintidx // Names and fixtures are the specification.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestTheWholeProgram is the command as its unit runs it, with a stand-in for Nix alone.
func TestTheWholeProgram(t *testing.T) {
	device := trial.New(t)
	device.Write("flake.nix", "{ }\n")
	system := filepath.Join(device.State, "system")
	err := errors.Join(os.WriteFile(system, nil, files),
		os.Mkdir(filepath.Join(device.State, "index-1"), 0o700))
	if err != nil {
		t.Fatal(err)
	}
	stand := trial.Stand(t, nix, "../../internal/trial/testdata/stand",
		"case \"$*\" in *attrNames*) echo '[\"desk\"]' ;; *) echo "+system+" ;; esac\n")
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))

	given := settings{
		Agent: device.Agent, Cache: t.TempDir(), Folder: device.Folder, Host: "desk", Kept: system,
		Run: t.TempDir(), State: device.State,
	}
	for range 2 {
		if err = run(t.Context(), []string{write(t, &given), "look"}); err != nil {
			t.Fatal(err)
		}
	}
	subject := device.Git("log", "--format=%an: %s")
	if subject != "desk: devices/desk.json, flake.nix" {
		t.Fatalf("the history says %q", subject)
	}
	if _, statErr := os.Stat(filepath.Join(device.State, "index-1")); statErr == nil {
		t.Fatal("what a power cut left is still there")
	}
	held := filepath.Join(device.State, "history", "index.lock")
	if err = os.WriteFile(held, nil, files); err != nil {
		t.Fatal(err)
	}
	if err = run(t.Context(), []string{write(t, &given), "look"}); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(held); err != nil {
		t.Fatalf("a later look took the lock of the owner's Git away: %v", err)
	}

	given.Agent = filepath.Join(device.State, "none")
	if err = run(t.Context(), []string{write(t, &given), "look"}); err == nil {
		t.Fatal("without its key it says nothing")
	}
	said, err := notice.Read(filepath.Join(device.State, "notices.json"))
	if err != nil || len(said) != 1 || !strings.HasPrefix(said[0].Text,
		"The folder could not be looked at: ssh-add") {
		t.Fatalf("the owner reads %v: %v", said, err)
	}
}

// TestSignsWithTheOneKeyItHolds is an agent that holds none, or more than its own.
func TestSignsWithTheOneKeyItHolds(t *testing.T) {
	t.Parallel()

	device := trial.New(t)
	if held, err := key(t.Context(), device.Agent); err != nil || held != device.Key {
		t.Fatalf("it signs with %q: %v", held, err)
	}
	device.Holds(trial.New(t))
	if held, err := key(t.Context(), device.Agent); !errors.Is(err, errKey) {
		t.Fatalf("of two keys it takes %q: %v", held, err)
	}
}

// TestRefusesOtherWords is what no unit types.
func TestRefusesOtherWords(t *testing.T) {
	t.Parallel()

	for _, words := range [][]string{
		nil, {"look"}, {"settings", "other"}, {"settings", "look", "more"},
	} {
		if err := run(t.Context(), words); !errors.Is(err, errUsage) {
			t.Errorf("%v: %v", words, err)
		}
	}
	if err := run(t.Context(), []string{filepath.Join(t.TempDir(), "none"), "look"}); err == nil {
		t.Error("with no settings it goes on")
	}
}

func write(t *testing.T, given *settings) string {
	t.Helper()

	content, err := json.Marshal(given)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "settings.json")
	if err = os.WriteFile(file, content, files); err != nil {
		t.Fatal(err)
	}

	return file
}

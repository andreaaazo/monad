// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,maintidx // Names and fixtures are the specification.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestTheWholeProgram is the command as its unit runs it, with a stand-in for Nix alone.
func TestTheWholeProgram(t *testing.T) {
	if !apart(t) {
		return
	}

	device := trial.New(t)
	device.Write("flake.nix", "{ }\n")
	system := filepath.Join(device.State, "system")
	err := errors.Join(os.WriteFile(system, nil, files),
		os.WriteFile(filepath.Join(device.State, "meets"), []byte(meets+"\n"), files),
		os.WriteFile(filepath.Join(device.State, "opens"), []byte(opening+"\n"), files),
		os.Mkdir(filepath.Join(device.State, "index-1"), 0o700))
	if err != nil {
		t.Fatal(err)
	}
	stand := trial.Stand(t, nix, "../../internal/trial/testdata/stand",
		"case \"$*\" in *attrNames*) echo '[\"desk\"]' ;; *) echo "+system+" ;; esac\n")
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))

	given := settings{
		Agent: device.Agent, Cache: t.TempDir(), Folder: device.Folder, Host: "desk", Kept: system,
		Meets: filepath.Join(device.State, "meets"), Opens: filepath.Join(device.State, "opens"),
		Person: "alice", Run: t.TempDir(), State: device.State,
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
	if own := device.Read("devices/desk.json"); !strings.Contains(own, `"meets": "`+meets+`"`) ||
		!strings.Contains(own, `"opens": "`+opening+`"`) {
		t.Fatalf("the device says %s", own)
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

	failsWithNoKey(t, &given)
}

// TestSaysThatALookWasStopped is the last word of the unit, whatever ended the look.
//
//nolint:paralleltest // Each case has an environment of its own.
func TestSaysThatALookWasStopped(t *testing.T) {
	if !apart(t) {
		return
	}

	const before = "It waits"

	given := settings{Agent: "none", Folder: t.TempDir(), State: t.TempDir()}
	file := filepath.Join(given.State, "notices.json")
	for _, ended := range []struct {
		word, code, status, said string
		fails                    bool
	}{
		{stoppedWord, "exited", "0", before, false},
		{stoppedWord, "exited", "1", before, false},
		{stoppedWord, "exited", "2", "The folder could not be looked at: " +
			"it was stopped before its end: exited, 2", true},
		{stoppedWord, "killed", "KILL", "The folder could not be looked at: " +
			"it was stopped before its end: killed, KILL", true},
		{lookWord, "", "", before, true},
	} {
		t.Setenv("EXIT_STATUS", ended.status)
		t.Setenv("EXIT_CODE", ended.code)
		if err := notice.Write(file, []notice.Notice{{Text: before}}); err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		if ended.word == lookWord {
			stop()
		}
		err := run(ctx, []string{write(t, &given), ended.word})
		stop()

		said, readErr := notice.Read(file)
		if readErr != nil || len(said) != 1 || said[0].Text != ended.said ||
			(err != nil) != ended.fails {
			t.Errorf("after %s %s the owner reads %v: %v", ended.word, ended.code, said, err)
		}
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
	device.Forgets()
	if held, err := key(t.Context(), device.Agent); !errors.Is(err, errKey) {
		t.Fatalf("with no key it takes %q: %v", held, err)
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

// TestWhatFailsObeysNoTerminal is a name with letters that a terminal obeys, in why a word fails.
func TestWhatFailsObeysNoTerminal(t *testing.T) {
	t.Parallel()

	//nolint:gosec // It is this test, as the program.
	runs := exec.CommandContext(t.Context(), os.Args[0], "/none\x1b]52;c;eA==\a", admitWord)
	said, err := runs.CombinedOutput()
	if err == nil || bytes.ContainsAny(said, "\x1b\a") ||
		!strings.Contains(string(said), "/none?]52;c;eA==?: no such file") {
		t.Fatalf("%v: it says %q", err, said)
	}
}

// failsWithNoKey is a look whose agent is not there.
func failsWithNoKey(t *testing.T, given *settings) {
	t.Helper()

	given.Agent = filepath.Join(given.State, "none")
	if err := run(t.Context(), []string{write(t, given), "look"}); err == nil {
		t.Fatal("without its key it says nothing")
	}
	said, err := notice.Read(filepath.Join(given.State, "notices.json"))
	if err != nil || len(said) != 1 || !strings.HasPrefix(said[0].Text,
		"The folder could not be looked at: ssh-add") {
		t.Fatalf("the owner reads %v: %v", said, err)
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

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	aStick      = "a stick, which nobody asks a day of"
	heldAtDay   = "at the day of one that something holds"
	heldAtYes   = "at the yes of one that something holds"
	longAgo     = "a day since which nothing changed"
	newLock     = "a day since which the lock changed"
	noHistory   = "no history"
	nowThese    = "\nNow the servers that may still let it in: vader.\n"
	saidToNone  = "nobody read this, which it said:\n"
	othersKnow  = "systemctl start --no-block monad-folder.service\nit is in: false\n"
	secrets     = "secrets"
	unreadStory = "MONAD_FOLDER_UNREAD"
	unseen      = othersKnow + "the tree is approved: false\n"
	updateIt    = "a server that is not updated may still let lap in. Once it answers, type " +
		"again: sudo monad-folder put-out lap\n"
)

// unreadEnd is one such story: the owner says yes, then that to which day it asks, also when they
// type it ahead of a question that nobody reads.
type unreadEnd struct {
	story, want, then string
	asks              []string
}

// TestWhatNobodyReadIsTheLastWord is put-out with its output in a pipe whose reader goes, at each
// place where it can: it ends by an error, which says on the other output what is left to do.
//
//nolint:paralleltest // It sets PATH.
func TestWhatNobodyReadIsTheLastWord(t *testing.T) {
	if !apart(t) {
		return
	}

	if story := os.Getenv(unreadStory); story != "" {
		goesUnread(t, story)

		return
	}
	for _, test := range slices.Concat(unreadEnds(), datedEnds()) {
		if said := leavesAfter(t, test.story, test.asks, test.then); said != test.want {
			t.Errorf("%s: it says\n%s\nand not\n%s", test.story, said, test.want)
		}
	}
}

// datedEnds are the stories of an owner who types a day.
func datedEnds() []unreadEnd {
	const (
		ages    = "2026-12-30"
		changed = "changed since 2026-12-30.\n\n" + stays + "\n" + unseen
	)

	return []unreadEnd{
		{
			longAgo, saidToNone + looking + "\nNothing in your folder " + changed,
			ages,
			[]string{yesNow, day},
		},
		{
			heldAtYes, saidToNone + cannotGo + neededBy + "\n" + day[1:] + "\n\nnothing is " +
				"changed\nit is in: true\nthe tree is approved: false\n",
			ages,
			[]string{yesNow},
		},
		{
			heldAtDay, saidToNone + outNow + "To bring its machine back, type in FOLDER: git " +
				"restore --source=CHANGE~1 --staged --worktree hosts/lap\n" + looking +
				"\nNothing in your folder changed since 2026-12-30.\n\nnothing can be made of " +
				"it: " + neededBy + ". Your key stays closed, and no server is updated. Mend it " +
				"in FOLDER, then type again: sudo monad-folder put-out lap\n" + unseen,
			ages,
			[]string{yesNow, day},
		},
		{
			newLock, saidToNone + looking + lockNew + ".\n\nNothing else in your folder " + changed,
			ages,
			[]string{yesNow, day},
		},
	}
}

// unreadEnds are the others, each with the questions until the one where the reader goes.
func unreadEnds() []unreadEnd {
	const approved = othersKnow + "the tree is approved: true\n"

	return []unreadEnd{
		{
			"before the yes", saidToNone + yesNow + "\n\nstopped: nothing is changed\nit is in: " +
				"true\nthe tree is approved: false\n", never, []string{""},
		},
		{
			"at the yes", saidToNone + outNow + "To bring its machine back, type in FOLDER: git " +
				"restore --source=CHANGE~1 --staged --worktree hosts/lap\n" + day[1:] + "\n\n" +
				stays + "\n" + unseen, never, []string{yesNow},
		},
		{
			aStick, saidToNone + "\nstick-1 is out. These take it by themselves as they meet " +
				"this machine: lap.\n\n" + strings.ReplaceAll(stays, "lap", "stick-1") +
				"\n" + unseen,
			never,
			[]string{yesNow},
		},
		{
			"at the day", saidToNone + nowThese + "\n" + updateIt + approved,
			never,
			[]string{yesNow, day},
		},
		{
			noHistory, saidToNone + "\nIt may still enter vader, until you do \"Update a " +
				"Server\" of README.md for each.\n\n" + approved,
			never,
			[]string{yesNow, day},
		},
		{
			secrets, saidToNone + "\nA key that is out still opens these secrets. Whoever has it " +
				"keeps what it could read, so once it is off write a new value for each:\n  " +
				secret + ": home, work\nTo take it off, type where your copy of the key of " +
				"people/alice/owner.pub is, as /run/media/you/KEYS/owner.age, or nothing to do " +
				"it later: \n" + nowThese + "\na key that is out still opens the secrets of " +
				"people/alice/owner.pub. To take it off, type in FOLDER: nix run path:.#secrets " +
				"-- sync <copy of the key>\n" + updateIt + approved, never, []string{yesNow, day},
		},
	}
}

// leavesUnread is the folder of each of these stories, and the device that goes out of it.
func leavesUnread(t *testing.T, story string) (one *departure, name string) {
	t.Helper()

	const lock = "flake.lock"

	switch story {
	case aStick:
		return departs(t, map[string]string{alice: `{ }`, bob: `{ }`, stick: ofStick}), "stick-1"
	case longAgo:
		one = departs(t, nil)
		one.desk.Ages()
	case heldAtDay, heldAtYes:
		one = departs(t, map[string]string{"flake.nix": "WITHLAP\n"})
		one.desk.Ages()
	case newLock:
		one, _ = robbed(t, map[string]string{lock: trial.Lock(older, 1798027200)},
			map[string]string{lock: trial.Lock("eeeeeeeeeeeeeeeeeeee", 1798886400)})
	case noHistory:
		one = departs(t, nil)
		err := errors.Join(os.RemoveAll(filepath.Join(one.desk.State, "history")),
			os.Remove(filepath.Join(one.desk.State, "looked.json")))
		if err != nil {
			t.Fatal(err)
		}
	case secrets:
		one = departs(t, map[string]string{
			secret: `{"work":"ENC[1]","home":"ENC[2]","sops":{"mac":"ENC[3]"}}`,
		})
		one.reads(`{"` + secret + `":{"add":{},"owner":{"file":"people/alice/owner.pub",` +
			`"key":"age1"},"remove":["age1pq1lap"]}}`)
	default:
		one = departs(t, nil)
	}

	return one, "lap"
}

// goesUnread is that put-out, and what came of it.
func goesUnread(t *testing.T, story string) {
	t.Helper()

	one, name := leavesUnread(t, story)
	if err := os.WriteFile(one.log, nil, files); err != nil {
		t.Fatal(err)
	}
	one.given.names = []string{name}
	err := one.given.expels(t.Context(), bufio.NewReader(os.Stdin), os.Stdout)
	change := "none"
	if story != noHistory {
		change = one.desk.Git("rev-parse", given)[:12]
	}
	_, isOut := os.Stat(filepath.Join(one.desk.Folder, device.Place(name)))
	says := strings.NewReplacer(one.desk.Folder, "FOLDER", change, "CHANGE")
	_, sayErr := fmt.Fprintf(os.Stderr, "%s\n%s%sit is in: %t\nthe tree is approved: %t\n",
		says.Replace(fmt.Sprint(err)), one.told("systemctl "),
		one.told("systemd-run --quiet --collect --wait --pty"), isOut == nil,
		strings.Contains(one.told("systemd-run "), " "+approvesWord+"\n"))
	if sayErr != nil {
		t.Fatal(sayErr)
	}
}

// leavesAfter answers each question, and leaves at the last one, with all that is left to answer
// typed ahead: it is what comes on the other output.
func leavesAfter(t *testing.T, story string, asks []string, then string) string {
	t.Helper()

	var said bytes.Buffer

	again := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	again.Env, again.Stderr = append(os.Environ(), unreadStory+"="+story), &said
	types, typeErr := again.StdinPipe()
	shows, showErr := again.StdoutPipe()
	if err := errors.Join(typeErr, showErr, again.Start()); err != nil {
		t.Fatal(err)
	}
	answers := []string{yes + "\n", then + "\n"}
	for place, question := range asks {
		reachesQuestion(t, shows, question)
		if place == len(asks)-1 {
			if err := shows.Close(); err != nil {
				t.Fatal(err)
			}
			answers[place] = strings.Join(answers[place:], "")
		}
		if _, err := io.WriteString(types, answers[place]); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(types.Close(), again.Wait()); err != nil {
		t.Errorf("%s: it ends by %v", story, err)
	}

	return said.String()
}

func reachesQuestion(t *testing.T, shows io.Reader, question string) {
	t.Helper()

	piece, seen := make([]byte, 1), ""
	for !strings.HasSuffix(seen, question) {
		if _, err := io.ReadFull(shows, piece); err != nil {
			t.Fatalf("after %q: %v", seen, err)
		}
		seen += string(piece)
	}
}

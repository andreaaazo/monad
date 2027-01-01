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
	"strings"
	"testing"
)

const (
	longAgo     = "a day since which nothing changed"
	noHistory   = "no history"
	saidToNone  = "nobody read this, which it said:\n"
	nowThese    = "\nNow the servers that may still let it in: vader.\n"
	secrets     = "secrets"
	unreadStory = "MONAD_FOLDER_UNREAD"
	updateIt    = "a server that is not updated may still let lap in. Once it answers, type " +
		"again: sudo monad-folder put-out lap\n"
)

// TestWhatNobodyReadIsTheLastWord is put-out with its output in a pipe whose reader goes, at each
// place where it can: it ends by an error, which says on the other output what is left to do.
//
//nolint:paralleltest // It sets PATH.
func TestWhatNobodyReadIsTheLastWord(t *testing.T) {
	if story := os.Getenv(unreadStory); story != "" {
		goesUnread(t, story)

		return
	}
	const (
		told     = "systemctl start --no-block monad-folder.service\nlap is in: false\n"
		approved = told + "the tree is approved: true\n"
		unseen   = told + "the tree is approved: false\n"
	)
	for _, test := range []struct {
		story, want string
		asks, types []string
	}{
		{
			"before the yes", "stopped: nothing is changed\nlap is in: true\n" +
				"the tree is approved: false\n", []string{""}, []string{yes},
		},
		{
			"at the yes", saidToNone + outNow + "To bring its machine back, type in FOLDER: git " +
				"restore --source=CHANGE~1 --staged --worktree hosts/lap\n\n" + stays + "\n" +
				unseen, []string{yesNow}, []string{yes},
		},
		{
			"at the day", saidToNone + nowThese + "\n" + updateIt + approved,
			[]string{yesNow, day}, []string{yes, "never"},
		},
		{
			longAgo, saidToNone + looking + "\nNothing in your folder changed since " +
				"2026-12-30.\n\n" + stays + "\n" + unseen,
			[]string{yesNow, day}, []string{yes, "2026-12-30"},
		},
		{
			noHistory, saidToNone + "\nIt may still enter vader, until you do \"Update a " +
				"Server\" of README.md for each.\n\n" + approved,
			[]string{yesNow, day}, []string{yes, "never"},
		},
		{
			secrets, saidToNone + "\nA key that is out still opens these secrets. Whoever has it " +
				"keeps what it could read, so once it is off write a new value for each:\n  " +
				secret + ": home, work\n" + nowThese + "\na key that is out still opens the " +
				"secrets of people/alice/owner.pub. To take it off, type in FOLDER: nix run " +
				"path:.#secrets -- sync <copy of the key>\n" + updateIt + approved,
			[]string{yesNow, day}, []string{yes, "never"},
		},
	} {
		if said := leavesAfter(t, test.story, test.asks, test.types); said != test.want {
			t.Errorf("%s: it says\n%s\nand not\n%s", test.story, said, test.want)
		}
	}
}

// goesUnread is that put-out, and what came of it.
func goesUnread(t *testing.T, story string) {
	t.Helper()

	changed := make(map[string]string)
	if story == secrets {
		changed = map[string]string{
			alice: `{ }`, bob: `{ }`,
			secret: `{"work":"ENC[1]","home":"ENC[2]","sops":{"mac":"ENC[3]"}}`,
		}
	}
	one := departs(t, changed)
	if story == secrets {
		one.reads(`{"` + secret + `":{"add":{},"owner":{"file":"people/alice/owner.pub",` +
			`"key":"age1"},"remove":["age1pq1lap"]}}`)
	}
	if story == longAgo {
		one.desk.Ages()
	}
	if story == noHistory {
		err := errors.Join(os.RemoveAll(filepath.Join(one.desk.State, "history")),
			os.Remove(filepath.Join(one.desk.State, "looked.json")))
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(one.log, nil, files); err != nil {
		t.Fatal(err)
	}
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReader(os.Stdin), os.Stdout)
	change := "none"
	if story != noHistory {
		change = one.desk.Git("rev-parse", given)[:12]
	}
	_, isOut := os.Stat(filepath.Join(one.desk.Folder, came))
	says := strings.NewReplacer(one.desk.Folder, "FOLDER", change, "CHANGE")
	_, sayErr := fmt.Fprintf(os.Stderr, "%s\n%s%slap is in: %t\nthe tree is approved: %t\n",
		says.Replace(fmt.Sprint(err)), one.told("systemctl "),
		one.told("systemd-run --quiet --collect --wait --pty"), isOut == nil,
		strings.Contains(one.told("systemd-run "), " "+approvesWord+"\n"))
	if sayErr != nil {
		t.Fatal(sayErr)
	}
}

// leavesAfter answers each question, and leaves at the last one: it is what comes on the other
// output.
func leavesAfter(t *testing.T, story string, asks, answers []string) string {
	t.Helper()

	var said bytes.Buffer

	again := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	again.Env, again.Stderr = append(os.Environ(), unreadStory+"="+story), &said
	types, typeErr := again.StdinPipe()
	shows, showErr := again.StdoutPipe()
	if err := errors.Join(typeErr, showErr, again.Start()); err != nil {
		t.Fatal(err)
	}
	for place, question := range asks {
		reachesQuestion(t, shows, question)
		if place == len(asks)-1 {
			if err := shows.Close(); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := io.WriteString(types, answers[place]+"\n"); err != nil {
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

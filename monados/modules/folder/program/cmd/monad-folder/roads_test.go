// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,dupword,funlen,gocognit,goconst,gosec,maintidx // Names, fixtures, and each yes.
package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	older    = "aaaaaaaaaaaaaaaaaaaa"
	vaderPub = "hosts/vader/key.pub"

	lockOf = "\nflake.lock says whose code your machines run. It may have changed since " +
		"2026-12-30, " +
		"and nobody can judge it by eye, so it is made again: "
	lockNew = lockOf + "it holds the newest monadOS, bbbbbbbbbbbb of 2027-01-01, and all else " +
		"as it " +
		"was"
	lockOld = lockOf + "it is the one of before, with the monadOS aaaaaaaaaaaa of 2026-12-23, as " +
		"the " +
		"newest does not come: "
	goesBack = ". A machine that has a newer one goes back to that, until you update it.\n"

	makesNone = "without lap nothing can be made of your folder"
	cannotGo  = "\nIt cannot just go: " + makesNone + ". Who has lap may have done that.\n"
	neededBy  = "Nix says of it: \"desk does not evaluate: error: lap is needed\""
	notMade   = "Nix says of it: \"desk does not evaluate: error: why\""
	ghost     = "people/ghost/person.nix"
)

// TestEachRoadOutOfAPutOut is every way through the command after a theft. Whatever the owner
// types, the device and its keys are in nothing that another gets, what the servers are made of is
// what the
// other devices have, and its lock is one that the thief did not write. Short of a yes nothing is
// opened and no server is touched.
//
//nolint:paralleltest,tparallel // Each road sets PATH, in a process of its own.
func TestEachRoadOutOfAPutOut(t *testing.T) {
	const (
		ages    = "2026-12-30\n"
		unknown = "1969-12-30\n"
		opens   = `{"` + secret + `":{"add":{},"owner":{"file":"people/alice/owner.pub",` +
			`"key":"age1"},"remove":["age1pq1lap"]}}`
		key = "/keys/owner.age\n"
	)

	for name, story := range map[string]struct {
		// Before is more that the folder held, and files what the thief wrote.
		before, files map[string]string
		types         string
		// Lock is the release that the servers get, or none when none is made.
		lock string
		ends string
		// Holds are words that the servers get, and lacks ones that they do not.
		holds, lacks []string
		says         []string
		offline      bool
		// Strict says that one of the files reads no more, or says what it TURNS to, once this
		// machine has it.
		strict bool
		opened bool
		// Stays says that its key is there by another name: short of a yes nobody took it out.
		stays bool
	}{
		"no at once": {types: "no\n", ends: "nothing is changed"},
		"no, later":  {types: "yes\n" + ages + "no\n", ends: stays},
		"never, no":  {types: "yes\nnever\nno\n", ends: stays},
		"no day":     {types: "yes\nsome day\n", ends: stays},
		"nothing":    {types: "yes\n", ends: stays},
		"never, yes": {
			types: "yes\nnever\nyes\n" + key, lock: "eeeeeeeeeeeeeeeeeeee", opened: true,
			holds: []string{"thiefT"}, says: []string{
				"\nlap wrote these itself, and they stay. If one may be of someone else, type " +
					"no, " +
					"then this again with the day:\n   1  flake.lock: whose code your machines " +
					"run\n" +
					"   2  " + vaderPub + ": opens secrets\n   3  " + alice + ": comes in\n" +
					wanted,
			},
		},
		"a day, yes": {
			types: "yes\n" + ages + "yes\n" + key + "yes\n", lock: newest, opened: true,
			holds: []string{"thiefT"}, says: []string{lockNew + ".\n"},
		},
		"a day, one back": {
			types: "yes\n" + ages + "2\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"thiefT"}, holds: []string{"age1pq1thief", "secondB", `"author":"Al"`},
		},
		"a day, all back": {
			types: "yes\n" + ages + "1, 2\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"thief"}, holds: []string{"age1pq1vader"},
			says: []string{"\nNothing else in your folder changed since 2026-12-30.\n"},
		},
		"a day, one back, no": {types: "yes\n" + ages + "2\nno\n", ends: stays},
		"a day, no network": {
			types: "yes\n" + ages + "yes\n" + key + "yes\n", lock: older, opened: true,
			offline: true,
			says: []string{lockOld + "this machine has no network, or GitHub does not answer" +
				goesBack},
		},
		"a day, and flake.nix": {
			files: map[string]string{"flake.nix": "{ evil = 1; }\n"}, lock: newest, opened: true,
			types: "yes\n" + ages + "1\nyes\n" + key + "yes\n", lacks: []string{"evil"},
			says: []string{lockNew + ". It takes that from where flake.nix says, which changed " +
				"too: " +
				"look at that one first.\n", lockNew + ".\n"},
		},
		"a day before its history": {
			types: "yes\n" + unknown + "yes\n" + key + "yes\n", opened: true,
			ends: "this machine does not know which servers you had before 1969-12-30, so none " +
				"is " +
				"updated, and lap may still enter them. For each of yours, once it started " +
				"again, do " +
				"\"Update a Server\" of README.md, to its last line",
			says: []string{"\n   2  " + vaderPub + ": opens secrets\n   3  " + secret +
				": holds secrets\n"},
		},
		"a day before its history, a number": {types: "yes\n" + unknown + "1\n", ends: stays},
		"a day before its history, no network": {
			types: "yes\n" + unknown + "yes\n" + key, offline: true,
			ends: "flake.lock says whose code your machines run, and who had lap may have " +
				"written it. " +
				"This machine knows none of before 1969-12-30, and the newest monadOS does not " +
				"come: " +
				"this machine has no network, or GitHub does not answer. Your key stays closed, " +
				"and no " +
				"server is updated. Once that is mended, type again: sudo monad-folder put-out lap",
		},
		"nothing can be made of it": {
			files: map[string]string{"hosts/vader/BROKEN": "BROKEN\n"},
			types: "yes\n" + ages + "yes\n",
			ends: "nothing can be made of it: " + notMade + ". Your key stays " +
				"closed, and no server is updated. Mend it in FOLDER, then type again: sudo " +
				"monad-folder put-out lap",
			says: []string{
				lockOld + notMade + goesBack,
				"\nNothing can be made of it so: " + notMade + "\nTo see how, ",
			},
		},
		"what breaks it goes back": {
			files: map[string]string{"hosts/vader/BROKEN": "BROKEN\n"},
			types: "yes\n" + ages + "3\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"BROKEN"},
		},
		"its key in a file of a server": {
			files: map[string]string{"hosts/vader/door.nix": "{ keys = \"ssh lapA lost\"; }\n"},
			types: "yes\n" + ages + "yes\n",
			ends: "nothing can be made of it: vader would still let lap in, by what its files " +
				"say. Your " +
				"key stays closed, and no server is updated. Mend it in FOLDER, then type " +
				"again: sudo " +
				"monad-folder put-out lap",
		},
		"a stick that opens the copies": {
			files: map[string]string{"devices/stick-9.json": `{"opens":"age1pq1evil","version":1}`},
			types: "yes\n" + ages + "3\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"stick-9", "age1pq1evil"},
			says:  []string{"\n   3  devices/stick-9.json: comes in\n"},
		},
		"the key of its owner beside its name": {
			files: map[string]string{
				alice: `{"git":{"author":"Al"},"sshKeys":{"lap":"ssh secondB",` +
					`"second":"ssh secondB"}}`,
			},
			types: "yes\n" + ages + "1\n" + key + "yes\n", lock: newest, opened: true,
			holds: []string{"secondB"}, lacks: []string{"lapA"},
		},
		"the names of two keys changed": {
			before: map[string]string{
				alice: `{"sshKeys":{"lap":"ssh lapA","second":"ssh secondB","third":"ssh thirdD"}}`,
			},
			files: map[string]string{
				alice: `{"sshKeys":{"lap":"ssh secondB","second":"ssh lapA","third":"ssh thirdD"}}`,
			},
			types: "yes\n" + ages + "yes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"lapA", "secondB"}, holds: []string{"thirdD"}, says: []string{
				"\nThese SSH keys were there before 2026-12-30, and are no more: alice/second. " +
					"To " +
					"have one back, type the number of the file of its person.\n",
			},
		},
		"the names of two keys changed, the person back": {
			before: map[string]string{
				alice: `{"sshKeys":{"lap":"ssh lapA","second":"ssh secondB","third":"ssh thirdD"}}`,
			},
			files: map[string]string{
				alice: `{"sshKeys":{"lap":"ssh secondB","second":"ssh lapA","third":"ssh thirdD"}}`,
			},
			types: "yes\n" + ages + "2\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"lapA"}, holds: []string{"secondB", "thirdD"},
		},
		"the key of a tablet that came later": {
			files: map[string]string{
				alice: `{"sshKeys":{"lap":"ssh tablet","second":"ssh secondB","tab":"ssh tablet"}}`,
			},
			types: "yes\n" + ages + "1\nyes\n" + key + "yes\n", lock: newest, opened: true,
			holds: []string{"tablet"}, says: []string{
				"These stay, each the same SSH key as one that lap had: alice/tab. If one is " +
					"none of " +
					"yours, have its file back, or type no and take it out.\n",
			},
		},
		"its key with a comment": {
			files: map[string]string{
				alice: `{"sshKeys":{"mine":"ssh lapA new","second":"ssh secondB"}}`,
			},
			types: "yes\n" + ages + "1\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"lapA"}, says: []string{
				"These go too, each the same SSH key as one of lap: alice/mine. What else holds " +
					"it " +
					"enters no more.\n",
			},
		},
		"the key of a stick in its file": {
			before: map[string]string{stick: ofStick}, files: map[string]string{came: ofStick},
			types: "yes\n" + ages + "yes\n" + key + "yes\n", lock: newest, opened: true,
			holds: []string{"age1pq1stick"},
		},
		"never, and the key of a stick in its file": {
			before: map[string]string{stick: ofStick}, files: map[string]string{came: ofStick},
			types: "yes\nnever\nyes\n" + key, lock: "eeeeeeeeeeeeeeeeeeee", opened: true,
		},
		"never, and its key under another name": {
			files: map[string]string{
				alice: `{"sshKeys":{"mine":"ssh lapA","second":"ssh secondB"}}`,
			},
			types: "yes\nnever\nno\n", ends: stays, stays: true, says: []string{
				"These stay, each the same SSH key as one that lap had: alice/mine.",
			},
		},
		"no key of its owner left": {
			files: map[string]string{
				alice: `{"sshKeys":{"lap":"ssh lapA","mine":"ssh lapA"}}`,
			},
			types: "yes\n" + ages + "yes\n", stays: true,
			ends: "nothing can be made of it: nobody would enter vader any more. Your key stays " +
				"closed, and no server is updated. Mend it in FOLDER, then type again: sudo " +
				"monad-folder put-out lap",
		},
		"its key that opens, by another name": {
			files: map[string]string{"devices/stick-9.json": `{"opens":"age1pq1lap","version":1}`},
			types: "yes\n" + ages + "yes\n",
			ends: "nothing can be made of it: devices/stick-9.json holds a key of lap. Your key " +
				"stays " +
				"closed, and no server is updated. Mend it in FOLDER, then type again: sudo " +
				"monad-folder put-out lap",
		},
		"never, and its key in a file of a server": {
			files: map[string]string{"hosts/vader/door.nix": "{ keys = \"ssh lapA lost\"; }\n"},
			types: "yes\nnever\nyes\n",
			ends: "nothing can be made of it: vader would still let lap in, by what its files " +
				"say. Your key stays closed, and no server is updated. Mend it in FOLDER, or " +
				"say the day if someone else may have had it. Type again: sudo monad-folder " +
				"put-out lap",
		},
		"a flake.nix that needs it": {
			files: map[string]string{"flake.nix": "WITHLAP\n"}, lock: newest, opened: true,
			types: "yes\n" + ages + "1\nyes\n" + key + "yes\n",
			lacks: []string{"WITHLAP"},
			says: []string{
				yesNow + cannotGo +
					neededBy + "\n" + day + "\nlap is out.\n",
				"   1  flake.nix: whose code your machines run\n",
				"\nNothing can be made of it so: " + neededBy + "\n",
			},
		},
		"a flake.nix that needs it, never": {
			files: map[string]string{"flake.nix": "WITHLAP\n"}, types: "yes\nnever\n",
			stays: true,
			ends: makesNone + ". Nothing is changed. Mend it in FOLDER, then type again: sudo " +
				"monad-folder put-out lap\n" + neededBy,
		},
		"a flake.nix that needs it, no day": {
			files: map[string]string{"flake.nix": "WITHLAP\n"}, types: "yes\n", stays: true,
			ends: "nothing is changed",
		},
		"a flake.nix that needs it, no": {
			files: map[string]string{"flake.nix": "WITHLAP\n"},
			types: "yes\n" + ages + "no\n",
			ends:  stays,
		},
		"no other key of its owner, never": {
			files: map[string]string{alice: `{"sshKeys":{"lap":"ssh lapA"}}`},
			types: "yes\nnever\n", stays: true,
			ends: "without alice/lap and bob/lap nobody would enter vader, since alice has no " +
				"other key. Nothing is changed. Write another one under sshKeys in " +
				"people/alice/person.nix, then type this again in two minutes",
		},
		"no other key of its owner": {
			files: map[string]string{alice: `{"sshKeys":{"lap":"ssh lapA"}}`},
			types: "yes\n" + ages + "2\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"lapA"}, holds: []string{"secondB"}, says: []string{
				"\nNothing can be made of it so: nobody would enter vader any more\n",
			},
		},
		"a key that is a word of each other one": {
			files: map[string]string{ghost: `{"sshKeys":{"lap":"x ssh"}}`},
			types: "yes\n" + ages + "yes\n" + key + "yes\n", lock: newest, opened: true,
			holds: []string{"secondB"}, lacks: []string{"lapA"},
		},
		"a server of somebody else": {
			files: map[string]string{
				ghost: `{"sshKeys":{"lap":"ssh ghostG"}}`, "hosts/zed/host.nix": ofGhost,
			},
			types: "yes\n" + ages + "2, 3, 4\nyes\n" + key + "yes\n", lock: newest, opened: true,
			lacks: []string{"ghost"},
		},
		"a key that is a number": {
			files: map[string]string{ghost: `{"a":1} TURNS {"sshKeys":{"a":5}}`}, strict: true,
			types: "yes\n" + ages + "3\nyes\n" + key + "yes\n", lacks: []string{`"a":5`},
			lock: newest, opened: true,
			says: []string{
				"\nNix says of it: \"" + ghost + " does not evaluate: it is no data of a " +
					"machine or of a person: json: cannot unmarshal number",
			},
		},
		"a person that is a list": {
			files: map[string]string{ghost: `{"a":1} TURNS ["thief"]`}, strict: true,
			types: "yes\n" + ages + "1, 3\nyes\n" + key + "yes\n", lacks: []string{`["thief"]`},
			lock: newest, opened: true,
		},
		"a user that is a number": {
			files: map[string]string{
				"hosts/zed/host.nix": served + ` TURNS {"role":{"server":{}},"user":5}`,
			},
			types: "yes\n" + ages + "3\nyes\n" + key + "yes\n", lock: newest, opened: true,
			strict: true, lacks: []string{`"user":5`},
		},
		"a person that does not read": {
			files: map[string]string{alice: `{"sshKeys":{"lap":"ssh lapA"},"a":"UNREAD"}`},
			types: "yes\n" + ages + "2\nyes\n" + key + "yes\n", lock: newest, opened: true,
			strict: true, lacks: []string{"UNREAD", "lapA"}, holds: []string{"secondB"},
			says: []string{
				cannotGo + "Nix says of it: \"" + alice + " does not evaluate: error: " + alice +
					" is no data\"\n",
				"\nNothing can be made of it so: Nix says of it: \"" + alice + " does not ",
			},
		},
		"its key under another name": {
			files: map[string]string{
				alice: `{"sshKeys":{"mine":"ssh lapA","second":"ssh secondB"}}`,
			},
			types: "yes\n" + ages + "2\n1\n" + key + "yes\n", lock: newest, opened: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if !apart(t) {
				return
			}

			one := theft(t, story.before, story.files)
			if story.offline {
				one.finds("")
			}
			if story.strict {
				trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.strict": ""})
			}
			one.reads(opens, "{}")
			before := one.desk.Git("rev-parse", given)
			printed, err := one.puts("lap", story.types)
			ends := strings.ReplaceAll(story.ends, "FOLDER", one.desk.Folder)
			if (err != nil || ends != "") && (err == nil || err.Error() != ends) {
				t.Fatalf("it ends with %v\n%s", err, printed)
			}
			for _, words := range story.says {
				if !strings.Contains(printed, words) {
					t.Errorf("it does not say\n%s\nbut\n%s", words, printed)
				}
			}
			if opened := one.told("nix run") != ""; opened != story.opened {
				t.Errorf("the secrets are opened: %t", opened)
			}
			if !story.stays {
				one.holdsNothingOfIt(t, before)
			}
			got := one.installed()
			if (len(got) > 0) != (story.lock != "") {
				t.Fatalf("the servers get %v", got)
			}
			if len(got) == 0 {
				return
			}
			if gives := one.gives(); !maps.Equal(got, gives) {
				t.Errorf("the servers get\n%v\nand the others\n%v", got, gives)
			}
			if names, _ := history.Released([]byte(got["flake.lock"])); names == nil ||
				names.Revision != story.lock {
				t.Errorf("the servers get the lock %s", got["flake.lock"])
			}
			all := strings.Join(slicesOf(got), "\n")
			for _, words := range story.holds {
				if !strings.Contains(all, words) {
					t.Errorf("the servers do not get %s", words)
				}
			}
			for _, words := range story.lacks {
				if strings.Contains(all, words) {
					t.Errorf("the servers get %s", words)
				}
			}
		})
	}
}

// TestWhoseAKeyIs is a key that the file of a device said once, by who had it before the day and
// who
// has it now: a thief writes any key there, also one of a device that came since.
func TestWhoseAKeyIs(t *testing.T) {
	t.Parallel()

	const tab = "devices/tab.json"

	for name, story := range map[string]struct {
		day, then, now, holders string
		isIts, isFromBefore     bool
	}{
		"its own": {day: "a", then: came, isIts: true, isFromBefore: true},
		"its own, now elsewhere": {
			day: "a", then: came, now: tab, holders: tab, isIts: true, isFromBefore: true,
		},
		"of another before":      {day: "a", then: tab, now: tab},
		"of both before":         {day: "a", then: came + " " + tab, now: tab},
		"of one that came since": {day: "a", now: tab, holders: tab},
		"new, and of nobody":     {day: "a", isIts: true},
		"with no day, elsewhere": {then: came, now: tab, holders: tab},
		"with no day":            {then: came, isIts: true},
	} {
		word, found := &request{before: story.day, went: &gone{name: "lap"}}, &offer{}
		isIts := word.keeps("key", strings.Fields(story.then), strings.Fields(story.now), found)
		if isIts != story.isIts || len(word.went.others) > 0 != story.isFromBefore ||
			strings.Join(found.Holders, " ") != story.holders {
			t.Errorf("%s: it is its own: %t, %v, %v", name, isIts, word.went.others, found.Holders)
		}
	}
}

// TestTypedAgainItIsTheSameTree is an owner who types it twice, with a server that did not answer
// the
// first time, then with no network.
//
//nolint:paralleltest // It sets PATH.
func TestTypedAgainItIsTheSameTree(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, nil)
	trial.Fill(t, one.desk.State+"/..", nil)
	if err := os.WriteFile(one.plan+".left", nil, files); err != nil {
		t.Fatal(err)
	}
	const answered = "a server that is not updated may still let lap in. Once it answers, type " +
		"again: sudo monad-folder put-out lap"
	_, err := one.puts("lap", "yes\n2026-12-30\n2\nyes\nyes\n")
	if err == nil || err.Error() != answered {
		t.Fatalf("with a server that does not answer it says %v", err)
	}
	got, last := one.installed(), one.desk.Git("rev-parse", given)
	if err = os.Remove(one.plan + ".left"); err != nil {
		t.Fatal(err)
	}
	printed, err := one.puts("lap", "2026-12-30\nyes\nyes\n")
	if err != nil || !maps.Equal(one.installed(), got) ||
		one.desk.Git("rev-parse", given) != last ||
		strings.Contains(printed, alice) {
		t.Fatalf("typed again it says\n%s: %v", printed, err)
	}
	one.finds("")
	printed, err = one.puts("lap", "2026-12-30\nyes\nyes\n")
	names, _ := history.Released([]byte(one.gives()["flake.lock"]))
	if err != nil || !strings.Contains(printed, lockOld) || names.Revision != older {
		t.Fatalf("with no network it says\n%s: %v", printed, err)
	}
}

// TestAStopAtEachQuestionOpensNothing is Ctrl and C in place of each answer.
//
//nolint:paralleltest // It sets PATH.
func TestAStopAtEachQuestionOpensNothing(t *testing.T) {
	if !apart(t) {
		return
	}

	answers := []string{yes, "2026-12-30", "1", yes, yes}
	for count := range answers {
		one := theft(t, nil, nil)
		before := one.desk.Git("rev-parse", given)
		ctx, stop := context.WithCancel(t.Context())
		lines := strings.Join(append(answers[:count:count], ""), "\n")
		one.given.names = []string{"lap"}
		err := one.given.expels(ctx, bufio.NewReader(io.MultiReader(strings.NewReader(lines),
			ending(stop))), io.Discard)
		want := stays
		switch count {
		case 0:
			want = "stopped: nothing is changed"
		case len(answers) - 1:
			want = "a server that is not updated may still let lap in. Once it answers, type " +
				"again: sudo monad-folder put-out lap"
		default:
		}
		if err == nil || err.Error() != want || len(one.installed()) > 0 ||
			one.told("nix run") != "" {
			t.Errorf("stopped after %d answers it says %v", count, err)
		}
		one.holdsNothingOfIt(t, before)
	}
}

// TestOneThatAnotherPutOutEndsHere is a put-out typed on another PC, which this one took: what is
// left
// is the same.
//
//nolint:paralleltest // It sets PATH.
func TestOneThatAnotherPutOutEndsHere(t *testing.T) {
	if !apart(t) {
		return
	}

	bed := trial.New(t)
	file, err := (&device.Device{Meets: meets, Person: "alice", Signs: bed.Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	one := theft(t, map[string]string{"devices/bed.json": string(file)}, nil)
	one.takes(bed, "bed", map[string]string{
		came: "", "hosts/lap/host.nix": "", "hosts/lap/key.pub": "",
		alice: `{"git":{"author":"Al"},"sshKeys":{"second":"ssh secondB","thief":"ssh thiefT"}}`,
		bob:   `{"sshKeys":{}}`,
	})
	if one.desk.Git("ls-tree", "--name-only", given, came) != "" {
		t.Fatal("this machine did not take it: the test tries nothing")
	}
	printed, err := one.puts("lap", "2026-12-30\n2\nyes\nyes\n")
	got := one.installed()
	if err != nil || !strings.HasPrefix(printed, isOut+day) || len(got) == 0 ||
		!maps.Equal(got, one.gives()) || strings.Contains(got[alice], "thief") {
		t.Fatalf("it says\n%s: %v\nand the servers get %v", printed, err, got)
	}
	one.holdsNothingOfIt(t, "")
}

// TestALookThatSignsMeanwhileChangesNothing is what the owner was writing, which a look gives to
// the
// others while they read: it is in the tree that they saw.
//
//nolint:paralleltest // It sets PATH.
func TestALookThatSignsMeanwhileChangesNothing(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, nil)
	one.desk.Write("hosts/vader/door.nix", "{ }\n")
	var printed bytes.Buffer
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: func() {
			for range 2 {
				if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
					t.Error(err)
				}
			}
			if one.gives()["hosts/vader/door.nix"] == "" {
				t.Error("no look gives it: the test tries nothing")
			}
		}, lines: []string{yes, "2026-12-30", "", yes},
	}, 16), &printed)
	if err != nil || strings.Contains(printed.String(), "look again") ||
		!maps.Equal(one.installed(), one.gives()) {
		t.Fatalf("it says %s: %v", printed.String(), err)
	}
}

// TestAQuestionWaitsForItsOwner is a list that the owner reads for hours, while a file grows in the
// folder until the history is full and clears what nothing names: the tree that they read stays,
// and
// goes with their yes.
//
//nolint:paralleltest // It sets PATH.
func TestAQuestionWaitsForItsOwner(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, nil)
	object := func(name string) string {
		return filepath.Join(one.desk.State, "history", "objects", name[:2], name[2:])
	}
	part, tree := "", ""
	var printed bytes.Buffer
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: func() {
			tree = one.desk.Git("rev-parse", "refs/monad/offered^{tree}")
			for _, words := range []string{"a part\n", "another\n"} {
				one.desk.Write("download", words)
				if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
					t.Error(err)
				}
				if part != "" {
					continue
				}
				part = one.desk.Git("hash-object", "download")
				err := errors.Join(os.Chmod(object(part), 0o600), os.Truncate(object(part), 1<<30))
				if err != nil {
					t.Error(err)
				}
				one.desk.Rests()
			}
			one.desk.Delete("download")
		}, lines: []string{yes, "2026-12-30", "", yes},
	}, 16), &printed)
	if _, gone := os.Lstat(object(part)); !errors.Is(gone, os.ErrNotExist) {
		t.Fatalf("no look cleared the history: the test tries nothing: %v", gone)
	}
	if err != nil || one.desk.Git("rev-parse", given+"^{tree}") != tree {
		t.Fatalf("it says %s: %v", printed.String(), err)
	}
	if left := one.desk.Git("for-each-ref", "refs/monad/offered"); left != "" {
		t.Errorf("once it is given it keeps its name: %s", left)
	}
}

// TestWhatIsClosedStaysClosed is an owner who stops at the key of the second person: the secrets of
// the first are closed on each device.
//
//nolint:paralleltest // It sets PATH.
func TestWhatIsClosedStaysClosed(t *testing.T) {
	if !apart(t) {
		return
	}

	const (
		other = "people/bob/mail.sops.json"
		again = `{"work":"ENC[7]","sops":{"mac":"ENC[9]"}}`
	)

	one := theft(t, map[string]string{other: `{"mail":"ENC[1]","sops":{"mac":"ENC[2]"}}`}, nil)
	open := func(file, person string) string {
		return `"` + file + `":{"add":{},"owner":{"file":"people/` + person + `/owner.pub",` +
			`"key":"age1"},"remove":["age1pq1lap"]}`
	}
	one.reads("{"+open(secret, "alice")+","+open(other, "bob")+"}", "{"+open(other, "bob")+"}")
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.sealed": again})
	ctx, stop := context.WithCancel(t.Context())
	one.given.names = []string{"lap"}
	err := one.given.expels(ctx, bufio.NewReader(io.MultiReader(strings.NewReader(
		"yes\n2026-12-30\nyes\n/keys/alice.age\n",
	), ending(stop))), io.Discard)
	if err == nil ||
		!strings.Contains(err.Error(), "a key that is out still opens the secrets of") ||
		one.gives()[secret] != again ||
		one.desk.Read(secret) != again {
		t.Fatalf("it says %v, and the others get %s", err, one.gives()[secret])
	}
}

// TestANewValueStaysNew is a value that its owner writes, as the command asks, while that waits for
// their key, and that a look gives to the others.
//
//nolint:paralleltest // It sets PATH.
func TestANewValueStaysNew(t *testing.T) {
	if !apart(t) {
		return
	}

	const fresh = `{"work":"ENC[7]","sops":{"mac":"ENC[8]"}}`

	one := theft(t, nil, nil)
	one.reads(`{"`+secret+`":{"add":{},"owner":{"file":"people/alice/owner.pub","key":"age1"},`+
		`"remove":["age1pq1lap"]}}`, "{}")
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.sealed": `{"work":"ENC[9]"}`})
	var printed bytes.Buffer
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: func() {
			one.desk.Write(secret, fresh)
			for range 2 {
				if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
					t.Error(err)
				}
			}
			if one.gives()[secret] != fresh {
				t.Error("no look gives it: the test tries nothing")
			}
		}, lines: []string{yes, "2026-12-30", yes, "", yes}, says: "/keys/owner.age",
	}, 16), &printed)
	if err != nil || one.gives()[secret] != fresh || one.desk.Read(secret) != fresh ||
		one.installed()[secret] != fresh || !strings.Contains(printed.String(),
		"\nThese changed meanwhile, and stay as they are now: "+secret+".\n") {
		t.Fatalf(
			"the others get %s, and it says %s: %v",
			one.gives()[secret],
			printed.String(),
			err,
		)
	}
}

// TestASecretThatComesMeanwhileStopsNothing is one that another device gives while the command
// waits for
// the key of its owner, and one that goes.
//
//nolint:paralleltest // It sets PATH.
func TestASecretThatComesMeanwhileStopsNothing(t *testing.T) {
	if !apart(t) {
		return
	}

	const (
		comes = "people/alice/new.sops.json"
		goes  = "people/alice/old.sops.json"
		again = `{"work":"ENC[9]"}`
	)

	one := theft(t, map[string]string{goes: `{"a":"ENC[1]","sops":{"mac":"ENC[2]"}}`}, nil)
	one.reads(`{"`+secret+`":{"add":{},"owner":{"file":"people/alice/owner.pub","key":"age1"},`+
		`"remove":["age1pq1lap"]}}`, "{}")
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.sealed": again})
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: func() {
			one.desk.Write(comes, `{"more":"ENC[4]","sops":{"mac":"ENC[5]"}}`)
			one.desk.Delete(goes)
			for range 2 {
				if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
					t.Error(err)
				}
			}
		}, lines: []string{yes, "2026-12-30", yes, "", yes}, says: "/keys/owner.age",
	}, 16), io.Discard)
	if gives := one.gives(); err != nil || gives[secret] != again || gives[comes] == "" ||
		one.installed()[secret] != again {
		t.Fatalf("the others get %v: %v", gives, err)
	}
}

// TestAThiefWhoWroteThousandsHidesNothing is a list that is too long to read, and what decides
// most.
//
//nolint:paralleltest // It sets PATH.
func TestAThiefWhoWroteThousandsHidesNothing(t *testing.T) {
	if !apart(t) {
		return
	}

	wrote := map[string]string{"flake.nix": "{ evil = 1; }\n", "zeta": "evil\n"}
	for at := range 300 {
		wrote[fmt.Sprintf("docs/%03d.md", at)] = "evil\n"
	}
	one := theft(t, map[string]string{"zeta": "{ }\n"}, wrote)
	printed, err := one.puts("lap", "yes\n2026-12-30\n4-304, 1\nyes\nyes\n")
	for _, words := range []string{
		":\n   1  flake.nix: whose code your machines run\n   2  " + vaderPub + ": opens",
		"\n   4  zeta: may be installed\n   5  docs/000.md: may be installed\n",
		"\n  23  docs/018.md: may be installed\n      and 281 more, up to 304: may be installed\n" +
			"To see how",
	} {
		if !strings.Contains(printed, words) {
			t.Errorf("it does not say\n%s\nbut\n%s", words, printed)
		}
	}
	if all := strings.Join(slicesOf(one.installed()), "\n"); err != nil || all == "" ||
		strings.Contains(all, "evil") {
		t.Fatalf("the servers get %s: %v", all, err)
	}
}

// TestANameThatIsNoTextGoes is a file of the thief that its number takes away, here and on the
// others.
//
//nolint:paralleltest // It sets PATH.
func TestANameThatIsNoTextGoes(t *testing.T) {
	if !apart(t) {
		return
	}

	const odd = "phone\xff"

	one := theft(t, nil, map[string]string{odd: "evil\n"})
	if one.gives()[odd] == "" {
		t.Fatal("the others have it not: the test tries nothing")
	}
	printed, err := one.puts("lap", "yes\n2026-12-30\n3\nyes\nyes\n")
	if err != nil || !strings.Contains(printed, "\n   3  phone") || one.gives()[odd] != "" ||
		len(one.installed()) == 0 || one.installed()[odd] != "" {
		t.Fatalf("it says %s: %v\nand the servers get %v", printed, err, one.installed())
	}
	if _, err = os.Stat(filepath.Join(one.desk.Folder, odd)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("it is still in the folder: %v", err)
	}
}

// TestSaysWhoseChangeCameMeanwhile is another device that gives one at each reading: it may be of
// the
// thief too.
//
//nolint:paralleltest // It sets PATH.
func TestSaysWhoseChangeCameMeanwhile(t *testing.T) {
	if !apart(t) {
		return
	}

	sofa := trial.New(t)
	file, err := (&device.Device{Meets: meets, Person: "alice", Signs: sofa.Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	one := theft(t, map[string]string{"devices/sofa.json": string(file)}, nil)
	var printed bytes.Buffer
	one.given.names = []string{"lap"}
	err = one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: func() { one.takes(sofa, "sofa", map[string]string{"notes": "of sofa\n"}) },
		lines: []string{yes, "2026-12-30", "", "no"},
	}, 16), &printed)
	if err == nil || err.Error() != stays || !strings.Contains(printed.String(),
		"\nYour folder changed while you were reading, by sofa: look again. What may be in other "+
			"hands goes out first: type no, then sudo monad-folder put-out <name>.\n") {
		t.Fatalf("it says %s: %v", printed.String(), err)
	}
}

// TestAThiefWritesNothingMoreOnceItIsOut is one whose flake.nix needs their PC, and who goes on
// writing while the owner reads: from the day that was typed on none of it comes, so the list
// that the owner says yes to is the one that they read.
//
//nolint:paralleltest // It sets PATH.
func TestAThiefWritesNothingMoreOnceItIsOut(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, map[string]string{"flake.nix": "WITHLAP\n"})
	tries := func() { one.meets(one.stolen, "lap", map[string]string{"notes": one.thieved + "\n"}) }
	tries()
	if one.gives()["notes"] == "" {
		t.Fatal("before the put-out it comes not: the test tries nothing")
	}
	one.thieved = "more"
	var printed bytes.Buffer
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: tries, says: "1", lines: []string{yes, "2026-12-30", "", yes, yes},
	}, 16), &printed)
	if err != nil || strings.Contains(printed.String(), "look again") ||
		strings.Contains(strings.Join(slicesOf(one.gives()), "\n"), "more") ||
		!maps.Equal(one.installed(), one.gives()) {
		t.Fatalf("it says %s: %v", printed.String(), err)
	}
}

// TestNobodyBuildsWhatAThiefWrote is an edit of the owner in a file that the put-out writes: no
// word of it sends them to a switch, which would build the folder as it is.
//
//nolint:paralleltest // It sets PATH.
func TestNobodyBuildsWhatAThiefWrote(t *testing.T) {
	if !apart(t) {
		return
	}

	for _, flake := range []string{"WITHLAP\n", "{ }\n"} {
		one := theft(t, nil, map[string]string{"flake.nix": flake})
		one.desk.Write(alice, strings.Replace(one.desk.Read(alice), "Al", "Alice", 1))
		_, err := one.puts("lap", "yes\n2026-12-30\n")
		want := "you are writing in " + alice + " too, and no switch before this may keep it, " +
			"as it would build what is in your folder now. Copy your words elsewhere, take " +
			"them back with git restore, and type this again"
		if err == nil || err.Error() != want || !strings.Contains(one.desk.Read(alice), "Alice") {
			t.Errorf("with %s it says %v", flake, err)
		}
	}
}

// TestNamesWhoHoldsItsKeyWithNoDay is the key by which it signed, under a name that the thief
// gave it, for an owner who says that nobody else ever had the PC.
//
//nolint:paralleltest // It sets PATH.
func TestNamesWhoHoldsItsKeyWithNoDay(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, nil)
	file, err := (&device.Device{Meets: meets, Person: "alice", Signs: one.stolen.Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	one.desk.Write("devices/phone.json", string(file))
	one.desk.Git("add", "--force", "devices/phone.json")
	one.desk.Git("commit", "--quiet", "--message", "a phone")
	for range 2 {
		if err = run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}
	printed, err := one.puts("lap", "yes\nnever\nno\n")
	if err == nil || err.Error() != stays ||
		!strings.Contains(printed, "These stay, each with a key "+
			"of lap: devices/phone.json. If one is none of yours, type no, then put it out as "+
			"well.\n") {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestTheWordsOfAThiefAreAQuote is a file that does not read for a reason which looks like a
// word of this command.
//
//nolint:paralleltest // It sets PATH.
func TestTheWordsOfAThiefAreAQuote(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, map[string]string{ghost: `{"a":"SAYS"}`})
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.says": ""})
	printed, err := one.puts("lap", "yes\nnever\n")
	words := "Nix says of it: \"" + ghost + " does not evaluate: error: old lap is out. Now " +
		"type: nh os switch\""
	if err == nil || !strings.HasSuffix(err.Error(), "\n"+words) ||
		!strings.Contains(printed, "\n"+words+"\n"+day) {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestANixThatTheKernelEndsIsAReason is what takes all the memory once the PC is out, in
// flake.nix and in a person: the owner reads the list all the same, also when they type it
// again.
//
//nolint:paralleltest // It sets PATH.
func TestANixThatTheKernelEndsIsAReason(t *testing.T) {
	if !apart(t) {
		return
	}

	for file, number := range map[string]string{"flake.nix": "1", ghost: "3"} {
		one := theft(t, nil, map[string]string{file: `{"a":"GREEDY"}`})
		_, err := one.puts("lap", "yes\n2026-12-30\nno\n")
		if err == nil || err.Error() != stays || one.gives()[came] != "" {
			t.Errorf("%s: at the list it ends with %v", file, err)
		}
		printed, err := one.puts("lap", "2026-12-30\n"+number+"\nyes\nyes\n")
		if err != nil || !strings.Contains(printed, "be made of it so: Nix says of it: ") ||
			strings.Contains(one.gives()[file], "GREEDY") ||
			len(one.installed()) == 0 {
			t.Errorf("%s: typed again it says %s: %v", file, printed, err)
		}
	}
}

// TestTheKeyOfAPersonIsNotOfTheDevice is a thief who wrote that the PC signs by the other key of
// its
// owner, whose public half is in the folder: that one stays, and a server that it enters is whole.
//
//nolint:paralleltest // It sets PATH.
func TestTheKeyOfAPersonIsNotOfTheDevice(t *testing.T) {
	if !apart(t) {
		return
	}

	second := trial.New(t).Key
	file, err := (&device.Device{Meets: lap, Person: "alice", Signs: second}).Content()
	if err != nil {
		t.Fatal(err)
	}
	keys := `{"sshKeys":{"lap":"ssh lapA","second":"` + second + `"}}`
	one := theft(t, map[string]string{alice: keys},
		map[string]string{alice: keys, came: string(file)})
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.enters": second + " of alice"})
	printed, err := one.puts("lap", "yes\n2026-12-30\n1\nyes\n")
	if err != nil || !strings.Contains(one.installed()[alice], second) {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestAKeyThatShowsOnlyInTheTreeGoesToo is a person whose file holds the key of the PC and does
// not read while another file is there: once that one goes, it reads, and the key goes with the
// rest.
//
//nolint:paralleltest // It sets PATH.
func TestAKeyThatShowsOnlyInTheTreeGoesToo(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, map[string]string{
		bob: `{"sshKeys":{"mine":"ssh lapA","TRAPPED":"ssh bobB"}}`, "trap": "1\n",
	})
	printed, err := one.puts("lap", "yes\n2026-12-30\n4\nyes\nyes\n")
	gives := one.gives()
	if err != nil || gives["trap"] != "" || strings.Contains(gives[bob], "lapA") ||
		!strings.Contains(gives[bob], "bobB") || !strings.Contains(printed, "bob/mine") {
		t.Errorf("the others get bob as %s, and it says %s: %v", gives[bob], printed, err)
	}
}

// TestWhatNixCannotSayIsNobodysFault is a PC that was sold, on a machine with no network.
//
//nolint:paralleltest // It sets PATH.
func TestWhatNixCannotSayIsNobodysFault(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.away": ""})
	_, err := one.puts("lap", "yes\nnever\n")
	want := makesNone + ". Nothing is changed. Once Nix can say what the folder makes, then type " +
		"again: sudo monad-folder put-out lap\nNix says of it: \"the folder cannot be judged " +
		"without a network\""
	if err == nil || err.Error() != want || one.desk.Read(came) == "" {
		t.Fatalf("it says %v", err)
	}
}

// TestSaysNothingOfTheOthersWithNoNetwork is a put-out with a day on a machine where Nix cannot say
// what is left: nobody knows then what another PC makes of it.
//
//nolint:paralleltest // It sets PATH.
func TestSaysNothingOfTheOthersWithNoNetwork(t *testing.T) {
	if !apart(t) {
		return
	}

	file, err := (&device.Device{Meets: meets, Person: "alice", Signs: trial.New(t).Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	one := theft(t, map[string]string{"devices/sofa.json": string(file)}, nil)
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.away": ""})
	printed, err := one.puts("lap", "yes\n2026-12-30\nno\n")
	if err == nil || err.Error() != stays || !strings.Contains(printed, "\nlap is out.\n") ||
		strings.Contains(printed, "sofa") {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestSaysWhoStillHasItIn is another PC, which takes no folder of which nothing can be made:
// until the owner says yes to one it knows nothing of the put-out, also once they typed it
// again.
//
//nolint:paralleltest // It sets PATH.
func TestSaysWhoStillHasItIn(t *testing.T) {
	if !apart(t) {
		return
	}

	file, err := (&device.Device{Meets: meets, Person: "alice", Signs: trial.New(t).Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	const still = "Until you say yes to a folder here, sofa keeps lap in, and takes what it " +
		"writes: type no nh os switch there"
	one := theft(t, map[string]string{"devices/sofa.json": string(file)},
		map[string]string{"flake.nix": "WITHLAP\n"})
	printed, err := one.puts("lap", "yes\n2026-12-30\nno\n")
	ends := strings.Replace(stays, "Once the", still+". Once the", 1)
	if err == nil || err.Error() != ends ||
		!strings.Contains(printed, "\nlap is out here. "+still+".\n") {
		t.Errorf("at first it says %s: %v", printed, err)
	}
	for _, types := range []string{"never\nyes\n", "never\nno\n", "2026-12-30\nno\n"} {
		if _, err = one.puts("lap", types); err == nil || !strings.Contains(err.Error(), still) {
			t.Errorf("typed again, with %q it says %v", types, err)
		}
	}
	if printed, err = one.puts("lap", "2026-12-30\n1\nyes\nyes\n"); err != nil ||
		strings.Contains(printed, still) {
		t.Errorf("with a folder that stands it says %s: %v", printed, err)
	}
}

// TestOneCommandAtATime is a put-out while another one, or a let-in, is open.
//
//nolint:paralleltest // It sets PATH.
func TestOneCommandAtATime(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	release, err := place.Alone(one.given.Enter.Held)
	if err != nil {
		t.Fatal(err)
	}
	if printed, failed := one.puts("lap", "yes\nnever\n"); !errors.Is(failed, errTwice) ||
		printed != "" {
		t.Fatalf("it says %s: %v", printed, failed)
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
}

// TestWhatOnlyThisMachineHadIsKeptApart is an edit in a file that its owner wants as it was.
//
//nolint:paralleltest // It sets PATH.
func TestWhatOnlyThisMachineHadIsKeptApart(t *testing.T) {
	if !apart(t) {
		return
	}

	one := theft(t, nil, nil)
	one.desk.Write("hosts/vader/host.nix", served+" ")
	printed, err := one.puts("lap", "yes\n2026-12-30\n3\nyes\nyes\n")
	if err != nil || one.desk.Read("hosts/vader/host.nix") != served ||
		one.desk.Git("show", "refs/monad/aside:hosts/vader/host.nix") != served {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
}

// TestAStickGoesWithoutAQuestion is a device that could write nothing: what its owner is writing
// stays
// with them, and a server is not touched.
//
//nolint:paralleltest // It sets PATH.
func TestAStickGoesWithoutAQuestion(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, map[string]string{stick: ofStick, alice: `{ }`, bob: `{ }`})
	one.desk.Write("notes", "half a word\n")
	printed, err := one.puts("stick-1", "yes\n")
	if err != nil || strings.Contains(printed, "Since which day") || len(one.installed()) > 0 ||
		one.desk.Git("status", "--porcelain") != "?? notes" {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
}

// holdsNothingOfIt wants nothing of the device in what the others are given, once it is out.
func (one *departure) holdsNothingOfIt(t *testing.T, before string) {
	t.Helper()

	gives := one.gives()
	if one.desk.Git("rev-parse", given) == before {
		if one.told("nix run") != "" || len(one.installed()) > 0 {
			t.Error("with nothing changed it goes on")
		}

		return
	}
	for file, content := range gives {
		if file == came || strings.HasPrefix(file, "hosts/lap/") ||
			strings.HasPrefix(file, people) && strings.Contains(content, "lapA") {
			t.Errorf("the others still get %s: %s", file, content)
		}
	}
}

// takes is a change of some files by another device, which this one takes.
func (one *departure) takes(other *trial.Device, name string, files map[string]string) {
	one.t.Helper()

	if change := one.meets(other, name, files); one.desk.Git("rev-parse", given) != change {
		one.t.Fatal("this machine did not take it: the test tries nothing")
	}
}

// meets is a look once another device gave a change of its own, and that change.
func (one *departure) meets(
	other *trial.Device,
	name string,
	files map[string]string,
) string {
	one.t.Helper()

	kept := other.History(one.t, name, "git")
	other.Git("fetch", "--quiet", "--update-head-ok", one.desk.State+"/history", given+":"+given,
		given+":refs/heads/folder")
	other.Git("reset", "--quiet", "--hard")
	for file, content := range files {
		other.Write(file, content)
		if content == "" {
			other.Delete(file)
		}
	}
	here, err := kept.Here(one.t.Context())
	if err != nil {
		one.t.Fatal(err)
	}
	change, err := kept.Record(one.t.Context(), here, "by "+name, given)
	if err != nil {
		one.t.Fatal(err)
	}
	one.desk.Git("fetch", "--quiet", other.State+"/history", "+"+change+":refs/devices/"+name)
	if err = run(one.t.Context(), []string{one.given.file, "look"}); err != nil {
		one.t.Fatal(err)
	}

	return change
}

// theft is what the thief wrote: a lock with the right name and another commit, a key of their own
// that enters, and one that opens the secrets.
func theft(t *testing.T, before, files map[string]string) *departure {
	t.Helper()

	then := map[string]string{
		"flake.lock": trial.Lock(older, 1798027200), vaderPub: "age1pq1vader\n",
		secret: `{"work":"ENC[1]","sops":{"mac":"ENC[3]"}}`,
	}
	wrote := map[string]string{
		"flake.lock": trial.Lock("eeeeeeeeeeeeeeeeeeee", 1798886400), vaderPub: "age1pq1thief\n",
		alice: `{"git":{"author":"Al"},"sshKeys":{"lap":"ssh lapA","second":"ssh secondB",` +
			`"thief":"ssh thiefT"}}`,
	}
	maps.Copy(then, before)
	maps.Copy(wrote, files)
	one, _ := robbed(t, then, wrote)

	return one
}

func slicesOf(files map[string]string) []string {
	all := make([]string, 0, len(files))
	for file, content := range files {
		all = append(all, file+" "+content)
	}

	return all
}

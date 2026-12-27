// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	dead   = "old-disk.service"
	fresh  = "new-fault.service"
	lasts  = "../../var/lib/monad-boot/"
	notes  = "before"
	one    = "echo 1"
	unseen = "find which units fail: no disk "
	units  = `[{"unit":"old-disk.service","sub":"failed"},` +
		`{"unit":"new-fault.service","sub":"auto-restart"}]`
	restarts = `[ "$*" = "show --property=ExecMainStatus --value -- new-fault.service" ] && `
)

func TestOnlyWhatBreaksWithTheVersionCounts(t *testing.T) {
	t.Parallel()

	broken := "monad-boot: nothing was written: with " + tried + " these units fail, and before " +
		"it they did not: " + fresh + ". See why with systemctl status. If this version broke " +
		"them, mend it and update again. If not, as when a disk dies now, type systemctl " +
		"reset-failed, then the same command again. Otherwise the server goes back alone.\n"

	forgiven := "monad-boot: these units fail, and did before this version too, so they do not " +
		"count against it: " + dead + ". From another machine nh ends in error for them, even " +
		"once the version is written, unless you type --continue-on-activation-failure.\n"

	for name, test := range map[string]struct {
		said        string
		before, now []string
		code        int
	}{
		"nothing fails":                 {"", nil, nil, 0},
		"what failed before it":         {forgiven, []string{dead}, []string{dead}, 0},
		"what it mends":                 {"", []string{dead}, nil, 0},
		"one that it mends, of two":     {forgiven, []string{fresh, dead}, []string{dead}, 0},
		"what fails since it runs":      {broken, []string{dead}, []string{dead, fresh}, 65},
		"the first thing that it broke": {broken, nil, []string{fresh}, 65},
	} {
		host, since := serves(t, started, "", tried)
		host.sessions = sees(session{client, since + 1})
		host.write = func(string, string) error { return nil }
		host.faults = fail(test.before...)

		said, code := run([]string{notes}, host)
		if said != "" || code != 0 {
			t.Errorf(unlike, name, nil, code, said)
		}

		tries(t, host, tried)

		told := &strings.Builder{}
		host.talk, host.faults = told, fail(test.now...)

		said, code = run([]string{word, tried}, host)
		if told.String()+said != test.said || code != test.code {
			t.Errorf(unlike, name, nil, code, said)
		}
	}
}

func TestOnlyAVersionThatStaysNotesWhatFails(t *testing.T) {
	t.Parallel()

	for kept, want := range map[string][]string{"": {dead}, tried: {fresh}} {
		host, _ := serves(t, tried, kept, tried)
		host.faults = fail(fresh)

		err := running.Fail(host.root, []string{dead})
		if err != nil {
			t.Fatal(err)
		}

		said, code := run([]string{notes}, host)

		noted, err := running.Failed(host.root)
		if code != 0 || !slices.Equal(noted, want) {
			t.Errorf(unlike, noted, err, code, said)
		}
	}
}

func TestWithNoRecordEachFaultCounts(t *testing.T) {
	t.Parallel()

	host, since := serves(t, started, "", tried)
	host.sessions = sees(session{client, since + 1})
	host.faults = func() ([]string, error) { return nil, errFull }

	err := running.Fail(host.root, []string{dead})
	if err != nil {
		t.Fatal(err)
	}

	said, code := run([]string{notes}, host)
	if code != exitSoftware {
		t.Errorf(unlike, notes, nil, code, said)
	}

	tries(t, host, tried)

	host.faults = fail(dead)

	said, code = run([]string{word, tried}, host)
	if code != exitRefused || !strings.Contains(said, "they did not: "+dead+". ") {
		t.Errorf(unlike, word, nil, code, said)
	}
}

func TestNoFaultStopsTheWayBack(t *testing.T) {
	t.Parallel()

	for _, asked := range []string{started, other} {
		host, _ := serves(t, tried, other, tried)
		host.faults = fail(fresh)
		wrote := ""
		host.write = func(version, _ string) error {
			wrote = version

			return nil
		}

		said, code := run([]string{word, asked}, host)
		if code != 0 || wrote != asked {
			t.Errorf(unlike, asked, nil, code, said)
		}
	}
}

func TestWhatFailsCannotAlwaysBeRead(t *testing.T) {
	t.Parallel()

	unknown := func(host *server) error {
		host.faults = func() ([]string, error) { return nil, errFull }

		return nil
	}

	for name, test := range map[string]struct {
		breaks     func(host *server) error
		runs, said string
		words      []string
	}{
		"what fails, before": {unknown, started, unseen, []string{notes}},
		"what fails, now":    {unknown, tried, unseen, []string{word, tried}},
		"what runs": {
			loses(currentPath), started, "read which version runs: ", []string{notes},
		},
		"what started": {
			loses(bootedPath), started, "read which version started: ", []string{notes},
		},
		"a record to forget": {
			folds(lasts + "failed/one"), started, "forget which units failed: remove ",
			[]string{notes},
		},
		"a record to write": {
			folds(lasts + "failed.new"), started, "keep which units fail: ", []string{notes},
		},
		"a record to read": {
			folds(lasts + "failed"), tried, "read which units failed before: read ",
			[]string{word, tried},
		},
	} {
		host, since := serves(t, test.runs, "", tried)
		host.sessions = sees(session{client, since + 1})
		err := test.breaks(&host)

		got, code := run(test.words, host)
		if err != nil || code != exitSoftware || !strings.HasPrefix(got, prefix+test.said) {
			t.Errorf(unlike, name, err, code, got)
		}
	}
}

//nolint:paralleltest // It sets PATH.
func TestSystemdSaysWhatFails(t *testing.T) {
	for name, test := range map[string]struct {
		list, show, said string
		want             []string
	}{
		"nothing":                   {"echo '[]'", fails, "", nil},
		"one that restarts, broken": {answers(units), one, "", []string{dead, fresh}},
		"one that restarts, sound":  {answers(units), "echo 0", "", []string{dead}},
		"no list": {
			fails, one,
			"systemctl list-units --state=failed,auto-restart --output=json: exit status 1", nil,
		},
		"no word on one": {
			answers(units), fails,
			"systemctl show --property=ExecMainStatus --value -- new-fault.service: exit status 1",
			nil,
		},
		"no list to read": {noJSON, fails, "the failed units: ", nil},
	} {
		folder := t.TempDir()
		t.Setenv(path, folder)

		err := os.WriteFile(filepath.Join(folder, manager), []byte(`#!/bin/sh
if [ "$*" = "list-units --state=failed,auto-restart --output=json" ]; then
  `+test.list+`
  exit
fi
`+restarts+test.show), 0o700)

		got, failure := here().faults()
		if err != nil || !slices.Equal(got, test.want) || (failure == nil) != (test.said == "") ||
			failure != nil && !strings.HasPrefix(failure.Error(), test.said) {
			t.Errorf(differs, name, got, errors.Join(err, failure))
		}
	}
}

func fail(names ...string) func() ([]string, error) {
	return func() ([]string, error) { return slices.Clone(names), nil }
}

func tries(t *testing.T, host server, version string) {
	t.Helper()

	link := filepath.Join(host.root, currentPath)

	err := errors.Join(os.Remove(link), os.Symlink(version, link))
	if err != nil {
		t.Fatal(err)
	}
}

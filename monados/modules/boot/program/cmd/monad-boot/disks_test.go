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
)

const (
	first  = "/dev/disk/by-id/a"
	second = "/dev/disk/by-id/b"
	gives  = "without"
	named  = "MONAD_DISKS"
)

func TestAVersionWithoutADiskInUseIsNotWritten(t *testing.T) {
	t.Parallel()

	refusal := "monad-boot: nothing was written: " + started + " does not declare these disks, " +
		"which are in use: " + first + ", " + second + ". A server that starts it leaves them " +
		"out, and the data of their sets may stay unmounted. Update to a version that declares " +
		"them; take a dead one out of the server first. To write this one all the same, as when " +
		"you give them up or the newer version is broken, type sudo monad-boot without " + first +
		" " + second + ", then the same command again. Otherwise, when it runs on trial, the " +
		"server goes back alone.\n"

	two := []string{first, second}

	for name, test := range map[string]struct {
		given, said string
		missing     []string
		code        int
	}{
		"one that declares each of them": {"", "", nil, 0},
		"one that lacks two":             {"", refusal, two, 65},
		"one that may lack only one":     {second, refusal, two, 65},
		"one that may lack them":         {second + " " + first, "", two, 0},
	} {
		host, _ := serves(t, tried, other, "")
		wrote, compared := writing(&host), ""
		host.lacks = func(version string, known []string) ([]string, error) {
			compared = version + " " + strings.Join(known, " ")

			return test.missing, nil
		}

		_, _ = run(append([]string{gives}, strings.Fields(test.given)...), host)

		said, code := run([]string{word, started}, host)
		if said != test.said || code != test.code || (*wrote == started) != (code == 0) {
			t.Errorf("%s: it wrote %q, and said %d: %s", name, *wrote, code, said)
		}

		if compared != strings.Join([]string{started, started, tried, other}, " ") {
			t.Errorf("%s: it compares %s", name, compared)
		}
	}
}

func TestTheWordServesOneVersion(t *testing.T) {
	t.Parallel()

	host, _ := serves(t, tried, "", "")
	host.lacks = func(string, []string) ([]string, error) { return []string{first}, nil }
	wrote := writing(&host)

	_, given := run([]string{gives, first}, host)
	_, untested := run([]string{word, other}, host)
	_, once := run([]string{word, started}, host)
	_, again := run([]string{word, started}, host)

	if given != 0 || untested != 65 || once != 0 || again != 65 || *wrote != started {
		t.Errorf("%d, then %d, %d, %d: it wrote %s", given, untested, once, again, *wrote)
	}
}

func TestDisksThatDoNotReadStopNoVersion(t *testing.T) {
	t.Parallel()

	for why, breaks := range map[string]func(host *server) error{
		errFull.Error(): func(host *server) error {
			host.lacks = func(string, []string) ([]string, error) { return nil, errFull }

			return nil
		},
		"read which version runs":                   loses(currentPath),
		"read which versions the disks took: read ": folds(disks),
	} {
		host, _ := serves(t, tried, "", "")
		wrote, said := writing(&host), &strings.Builder{}
		host.talk = said
		err := breaks(&host)

		text, code := run([]string{word, started}, host)
		if err != nil || text != "" || code != 0 || *wrote != started ||
			!strings.HasPrefix(said.String(), "monad-boot: whether "+started+" declares each disk "+
				"in use is not known, and this does not stop it: "+why) ||
			!strings.HasSuffix(said.String(), ". Before a restart, compare its disks with those "+
				"of monad-disks status.\n") {
			t.Errorf("%s: %v, %d, %q, it wrote %q after %q", why, err, code, text, *wrote, said)
		}
	}
}

func TestTheDisksAreAskedOfTheProgramThatIsNamed(t *testing.T) {
	program := filepath.Join(t.TempDir(), "monad-disks")
	t.Setenv(named, program)

	for text, want := range map[string][]string{
		`[ "$*" = "missing-from ` + tried + " " + started + " " + other + `" ] || exit 2
echo ` + first + "; echo " + second: {first, second},
		fails: {},
	} {
		err := os.WriteFile(program, []byte("#!/bin/sh\n"+text+"\n"), 0o700)
		if err != nil {
			t.Fatal(err)
		}

		found, err := here().lacks(tried, []string{started, other})
		if !slices.Equal(found, want) || (err != nil) != (len(want) == 0) {
			t.Errorf("%s: %v, %v", text, found, err)
		}
	}
}

func TestOnlyAServerWithNoSetsAsksNoProgram(t *testing.T) {
	t.Setenv(named, "")

	for name, want := range map[string]error{
		"": nil, filepath.Join(t.TempDir(), "absent"): os.ErrNotExist,
	} {
		t.Setenv(named, name)

		found, err := here().lacks(tried, []string{started})
		if len(found) > 0 || !errors.Is(err, want) {
			t.Errorf("%q: %v, %v", name, found, err)
		}
	}

	err := os.Unsetenv(named)

	_, failure := here().lacks(tried, []string{started})
	if err != nil || !errors.Is(failure, errUnnamed) {
		t.Errorf("with no name: %v, %v", err, failure)
	}
}

func TestTheWordIsReadAndForgotten(t *testing.T) {
	t.Parallel()

	host, _ := serves(t, tried, "", "")
	wrote, folder := writing(&host), filepath.Join(host.root, state)
	fails := func(why string, broken error, words ...string) {
		t.Helper()

		said, code := run(words, host)
		if broken != nil || code != exitSoftware || *wrote != "" ||
			!strings.HasPrefix(said, prefix+why) {
			t.Errorf("%v, %d, %s, it wrote %q", broken, code, said, *wrote)
		}
	}

	fails("read which disks it may lack: read ", errors.Join(folds(gives)(&host),
		os.WriteFile(filepath.Join(folder, gives, "full"), nil, 0o600)), word, started)
	fails("keep which disks the next version may lack: rename ", nil, gives, first)

	err := errors.Join(os.RemoveAll(filepath.Join(folder, gives)),
		os.WriteFile(filepath.Join(folder, gives), nil, 0o600), os.Chmod(folder, 0o500))
	fails("forget which disks it may lack: remove ", err, word, started)

	err = os.Chmod(folder, 0o700)
	if err != nil {
		t.Error(err)
	}
}

func writing(host *server) *string {
	wrote := ""
	host.write = func(words ...string) error {
		wrote = words[0]

		return nil
	}

	return &wrote
}

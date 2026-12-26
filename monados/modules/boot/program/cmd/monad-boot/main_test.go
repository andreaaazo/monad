// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	started = "/nix/store/a-started"
	tried   = "/nix/store/b-tried"
	other   = "/nix/store/c-other"
	state   = "run/monad-boot"
	word    = "confirm"

	bootedPath  = "run/booted-system"
	currentPath = "run/current-system"
	writes      = "MONAD_TEST_WRITES"

	unguarded = "monad-boot: nothing was written: the guard of the start does not run, so " +
		"nothing would take the server back from " + tried + ". Restart the server: it starts " +
		"the last version written, with a guard. Then update it again.\n"
	untested = "monad-boot: nothing was written: " + other + " runs, not " + tried + ", so " +
		"nobody has tried it. Try it, by nh os test for the same commit or by sudo " + tried +
		"/bin/switch-to-configuration test, then type the same command again.\n"
)

var errFull = errors.New("no disk took it")

func TestTheDisksTakeOnlyAVersionThatTheServerMayKeep(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		runs, kept, asked, wrote, said string
		dead                           bool
		code                           int
	}{
		"the one that started, over another":   {tried, "", started, started, "", true, 0},
		"one a disk took before, over another": {other, tried, tried, tried, "", true, 0},
		"one that runs, with the guard":        {tried, "", tried, tried, "", false, 0},
		"one that runs, once the guard died":   {tried, other, tried, "", unguarded, true, 65},
		"one that nobody tried":                {other, "", tried, "", untested, false, 65},
		"one that nobody tried, nor watches":   {other, "", tried, "", untested, true, 65},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root, guard := serves(t, test.runs, test.kept)
			if test.dead && guard.Close() != nil {
				t.Fatal("the guard does not die")
			}

			wrote := ""

			said, code := run([]string{word, test.asked}, root, func(version string) error {
				wrote = version

				return nil
			})
			if wrote != test.wrote || said != test.said || code != test.code {
				t.Errorf("it wrote %q, and said %d: %q", wrote, code, said)
			}
		})
	}
}

func TestWhatCannotBeReadWritesNothing(t *testing.T) {
	t.Parallel()

	for file, said := range map[string]string{
		bootedPath:       "monad-boot: read which version started: readlink ",
		currentPath:      "monad-boot: read which version runs: readlink ",
		state + "/guard": "monad-boot: see whether the guard lives: ",
	} {
		root, _ := serves(t, tried, "")

		err := errors.Join(os.Remove(filepath.Join(root, file)),
			os.Symlink(filepath.Base(file), filepath.Join(root, file)))
		if err != nil {
			t.Fatal(err)
		}

		if strings.HasSuffix(file, "-system") {
			err = os.Remove(filepath.Join(root, file))
		}

		got, code := run([]string{word, tried}, root, func(version string) error {
			t.Errorf("without %s it wrote %s", file, version)

			return nil
		})
		if err != nil || code != exitSoftware || !strings.HasPrefix(got, said) {
			t.Errorf("without %s, %d: %s", file, code, got)
		}
	}
}

func TestTheWordsAnotherVersionTypes(t *testing.T) {
	t.Parallel()

	root, _ := serves(t, started, "")

	for words, want := range map[string]struct {
		text string
		code int
	}{
		"confirm /nix/store/a-started":      {"monad-boot: no disk took it.\n", 70},
		"--help":                            {usage, 0},
		"":                                  {usage, 64},
		"confirm":                           {usage, 64},
		"confirm /nix/store/a-started more": {usage, 64},
		"write /nix/store/a-started":        {usage, 64},
	} {
		text, code := run(strings.Fields(words), root, func(string) error { return errFull })
		if text != want.text || code != want.code {
			t.Errorf("%q: %d, %s", words, code, text)
		}
	}
}

func TestTheMirrorTakesTheVersion(t *testing.T) {
	if os.Getenv(writes) != "" {
		t.Fatal(write(tried))
	}

	folder := t.TempDir()
	t.Setenv("PATH", folder)
	t.Setenv(writes, "1")

	err := os.WriteFile(filepath.Join(folder, "monad-boot-mirror"),
		[]byte("#!/bin/sh\necho \"$# $*\"\nexit 7\n"), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	program := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")

	said, err := program.Output()
	if string(said) != "1 "+tried+"\n" || program.ProcessState.ExitCode() != 7 {
		t.Errorf("the mirror said %q, %v", said, err)
	}
}

func serves(t *testing.T, runs, kept string) (string, *os.File) {
	t.Helper()

	root := t.TempDir()

	err := errors.Join(os.MkdirAll(filepath.Join(root, state), 0o700),
		os.Symlink(started, filepath.Join(root, bootedPath)),
		os.Symlink(runs, filepath.Join(root, currentPath)),
		os.WriteFile(filepath.Join(root, state, "kept"), []byte(kept+"\n"), 0o600))

	guard, guardErr := running.Hold(root)

	err = errors.Join(err, guardErr)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { runtime.KeepAlive(guard) })

	return root, guard
}

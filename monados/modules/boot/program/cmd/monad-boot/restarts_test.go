// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

const stopping = ". The next panic stops this server, until it has run for an hour or is shut " +
	"down in order.\n"

type start struct{ ended, panics, said string }

func TestAPanicRestartsAServerThreeTimesInARow(t *testing.T) {
	t.Parallel()

	told := "monad-boot: the last 3 starts ended with no shutdown, each within an hour" + stopping

	synctest.Test(t, func(t *testing.T) {
		host := counts(t)
		for number, want := range []start{
			{"1", "10", ""},
			{"2", "10", ""},
			{"3", "10", ""},
			{"3", "0", told},
			{"3", "0", told},
		} {
			got, _ := lives(t, host, time.Hour-1)
			if got != want {
				t.Errorf("start %d: %q, not %q", number, got, want)
			}

			puts(t, host, endedPath, got.ended)
		}
	})
}

func TestAnHourOrAShutdownForgetsTheStartsBefore(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		for _, ended := range []string{"0", "2", "3", "", "none"} {
			host := counts(t)
			puts(t, host, endedPath, ended)

			_, shut := lives(t, host, 1)
			puts(t, host, endedPath, ended)

			worked, _ := lives(t, host, time.Hour)
			if shut.ended+shut.panics != "010" || worked != shut {
				t.Errorf("%s before: %q shut down, %q after an hour", ended, shut, worked)
			}
		}
	})
}

func TestACountThatDoesNotReadRestartsNothing(t *testing.T) {
	t.Parallel()

	want := start{"", "0", "monad-boot: /var/lib/monad-boot/ended does not say how many starts " +
		"ended with no shutdown: strconv.Atoi: parsing \"\": invalid syntax" + stopping}

	synctest.Test(t, func(t *testing.T) {
		host := counts(t)
		puts(t, host, endedPath, "")

		got, _ := lives(t, host, time.Hour-1)
		if got != want {
			t.Errorf("%q, not %q", got, want)
		}
	})
}

func TestACountThatIsNotWrittenRestartsNothing(t *testing.T) {
	t.Parallel()

	host := counts(t)

	err := os.Remove(filepath.Join(host.root, filepath.Dir(endedPath)))
	if err != nil {
		t.Fatal(err)
	}

	got, code := run([]string{"restarts"}, host)
	if code != exitSoftware || reads(t, host, panicPath) != "0" ||
		!strings.HasPrefix(got, prefix+"let a panic restart this server: open") {
		t.Errorf("exit %d: %s", code, got)
	}
}

func TestAShutdownReachesWhatCounts(t *testing.T) {
	t.Parallel()

	host := counts(t)
	done := make(chan error)

	go func() { done <- host.restarts() }()

	for late := time.After(10 * time.Second); reads(t, host, panicPath) != restartIn; {
		select {
		case <-late:
			t.Fatal("a panic still stops the server")
		case <-time.After(time.Millisecond):
		}
	}

	err := errors.Join(syscall.Kill(os.Getpid(), syscall.SIGTERM), <-done)
	if ended := reads(t, host, endedPath); err != nil || ended != "0" {
		t.Errorf("%v, %s", err, ended)
	}
}

func counts(t *testing.T) server {
	t.Helper()

	host := server{root: t.TempDir()}
	for _, path := range []string{endedPath, panicPath} {
		err := os.MkdirAll(filepath.Join(host.root, filepath.Dir(path)), 0o700)
		if err != nil {
			t.Fatal(err)
		}
	}

	puts(t, host, panicPath, "0")

	return host
}

func lives(t *testing.T, host server, lasts time.Duration) (during, after start) {
	t.Helper()
	puts(t, host, panicPath, "0")

	said := &strings.Builder{}
	ctx, shutdown := context.WithCancel(t.Context())
	done := make(chan error)

	go func() { done <- host.restartsUntil(ctx, said) }()

	time.Sleep(lasts)
	synctest.Wait()

	during = start{reads(t, host, endedPath), reads(t, host, panicPath), said.String()}

	shutdown()

	err := <-done
	if err != nil {
		t.Error(err)
	}

	return during, start{reads(t, host, endedPath), reads(t, host, panicPath), said.String()}
}

func puts(t *testing.T, host server, path, text string) {
	t.Helper()

	err := os.WriteFile(filepath.Join(host.root, path), []byte(text), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func reads(t *testing.T, host server, path string) string {
	t.Helper()

	text, err := os.ReadFile(filepath.Join(host.root, path))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	return string(text)
}

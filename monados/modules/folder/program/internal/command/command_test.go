// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package command_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

// TestKeepsLittleOfWhatNeverEnds is a program that prints without end, on both its ways out.
func TestKeepsLittleOfWhatNeverEnds(t *testing.T) {
	t.Parallel()

	const many, most = "1000000", 1000

	shell := &command.Command{Environment: os.Environ(), Name: "sh"}
	for limit, want := range map[int]int{most: most, 0: 1000 * most} {
		shell.Most = limit
		printed, err := shell.Output(t.Context(), nil, "-c", "head -c "+many+" /dev/zero")
		if err != nil || len(printed) != want {
			t.Errorf("with the limit %d it keeps %d bytes: %v", limit, len(printed), err)
		}
	}
	size, err := shell.Size(t.Context(), nil, "-c", "head -c "+many+" /dev/zero")
	if err != nil || size != 1000*most {
		t.Errorf("it counts %d bytes: %v", size, err)
	}
	_, err = shell.Output(t.Context(), nil, "-c", "yes no | head -c "+many+" >&2; exit 3")
	ended, failed := errors.AsType[*command.EndError](err)
	if !failed || ended.Code != 3 || !strings.HasPrefix(ended.Said, "no\n") ||
		len(ended.Said) > 64<<10 {
		t.Errorf("of what it said it keeps %d bytes", len(err.Error()))
	}
}

// TestEndsWhoSaysTooMuch is a program that prints without end, and one that stays within.
func TestEndsWhoSaysTooMuch(t *testing.T) {
	t.Parallel()

	ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()

	shell := &command.Command{Ends: true, Environment: os.Environ(), Most: 1 << 20, Name: "sh"}
	if _, err := shell.Output(ctx, nil, "-c", "yes"); !errors.Is(err, command.ErrMuch) {
		t.Errorf("it says %v", err)
	}
	printed, err := shell.Output(ctx, nil, "-c", "head -c 1048576 /dev/zero")
	if err != nil || len(printed) != 1<<20 {
		t.Errorf("it keeps %d bytes: %v", len(printed), err)
	}
}

// TestAStopAfterTheEndIsNoFault is a stop at each moment around the end of a program: one that
// ended by
// itself has done what it was asked.
func TestAStopAfterTheEndIsNoFault(t *testing.T) {
	t.Parallel()

	shell := &command.Command{Environment: os.Environ(), Name: "sh"}
	begun := time.Now()
	if _, err := shell.Output(t.Context(), nil, "-c", "exit"); err != nil {
		t.Fatal(err)
	}
	took := time.Since(begun)
	for try := range 400 {
		ctx, stop := context.WithTimeout(t.Context(), took*time.Duration(50+try%100)/100)
		_, err := shell.Output(ctx, nil, "-c", "exit")
		stop()
		if errors.Is(err, syscall.ESRCH) {
			t.Fatalf("after %d tries: %v", try, err)
		}
	}
}

// TestAStopEndsWhatItStarted is a program whose child holds its way out.
func TestAStopEndsWhatItStarted(t *testing.T) {
	t.Parallel()

	ctx, stop := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer stop()

	begun := time.Now()
	shell := &command.Command{Environment: os.Environ(), Name: "sh"}
	if _, err := shell.Output(ctx, nil, "-c", "sleep 30 & sleep 30"); err == nil {
		t.Error("a program that is stopped ends well")
	}
	if took := time.Since(begun); took > 10*time.Second {
		t.Errorf("it waits for the child: %s", took)
	}
}

// TestReadsItsInput is a file in place of the bytes of a call.
func TestReadsItsInput(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("of the file"), 0o600); err != nil {
		t.Fatal(err)
	}
	opened, err := os.Open(file) //nolint:gosec // The test writes it.
	if err != nil {
		t.Fatal(err)
	}
	reads := &command.Command{Environment: os.Environ(), Input: opened, Name: "cat"}
	said, err := reads.Output(t.Context(), []byte("of the call"))
	if err = errors.Join(err, opened.Close()); err != nil || string(said) != "of the file" {
		t.Errorf("it reads %q: %v", said, err)
	}
}

// TestAsksInTheGroupOfItsTerminal is a program that asks the person, and one that does not.
func TestAsksInTheGroupOfItsTerminal(t *testing.T) {
	t.Parallel()

	ours := strconv.Itoa(syscall.Getpgrp())
	for _, asks := range []bool{true, false} {
		one := &command.Command{Asks: asks, Environment: os.Environ(), Name: "cut"}
		group, err := one.Text(t.Context(), "-d ", "-f5", "/proc/self/stat")
		if err != nil || (group == ours) != asks {
			t.Errorf("one that asks (%t) is in the group %s, and we in %s: %v",
				asks, group, ours, err)
		}
	}
}

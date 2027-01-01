// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type ready func()

func (stop ready) Write(said []byte) (int, error) {
	if string(said) == "ready\n" {
		stop()
	}

	return len(said), nil
}

func TestCommandsReachTheMachine(t *testing.T) {
	t.Parallel()

	output := &strings.Builder{}
	printed, runErr := command(output)(t.Context(), "typed", "sh", "-c", "cat; echo said >&2")
	said := "monad-disks: sh -c cat; echo said >&2\nsaid\n"
	if printed != "typed" || output.String() != said || runErr != nil {
		t.Errorf("command() = %q, %v and says %q, want %q", printed, runErr, output, said)
	}
	limited, stop := context.WithCancel(t.Context())
	defer stop()
	loop := "trap 'exit 7' TERM; echo ready >&2; while :; do sleep 0.1; done"
	_, runErr = command(ready(stop))(limited, "", "sh", "-c", loop)
	if runErr == nil || !strings.HasSuffix(runErr.Error(), "done: exit status 7") {
		t.Errorf("command() = %v, want the program asked to end", runErr)
	}
	output.Reset()
	typed, askErr := (&heard{Writer: output}).ask(strings.NewReader("typed"))(t.Context(), "cat")
	if typed != "typed" || askErr != nil || output.String() != "monad-disks: cat\n" {
		t.Errorf("ask() = %q, %v and says %q, want what is typed", typed, askErr, output)
	}
}

func TestAStepThatNothingMayCutOutlivesItsTerminal(t *testing.T) {
	t.Parallel()

	gone, openErr := os.CreateTemp(t.TempDir(), "")
	if closeErr := gone.Close(); openErr != nil || closeErr != nil {
		t.Fatal(openErr, closeErr)
	}
	own := strconv.Itoa(syscall.Getpgrp())
	for ctx, alone := range map[context.Context]bool{
		t.Context(): false, context.WithoutCancel(t.Context()): true,
	} {
		group, runErr := command(gone)(ctx, "", "sh", "-c",
			"echo said >&2; read -r _ _ _ _ group _ </proc/self/stat; echo $group")
		if runErr != nil || (strings.TrimSpace(group) != own) != alone {
			t.Errorf("command() = %q, %v beside %s, want alone: %t", group, runErr, own, alone)
		}
	}
}

func TestTheTerminalReachesACommand(t *testing.T) {
	t.Parallel()

	for exit, want := range map[string]string{
		"0": "", "3": "sh -c cat; echo said >&2; exit 3: exit status 3",
	} {
		shown, output := &strings.Builder{}, &strings.Builder{}
		words := "cat; echo said >&2; exit " + exit
		handErr := hand(strings.NewReader("typed"), shown, output)(t.Context(), "sh", "-c", words)
		if said := "monad-disks: sh -c " + words + "\nsaid\n"; shown.String() != "typed" ||
			output.String() != said || (handErr == nil) != (want == "") ||
			(handErr != nil && handErr.Error() != want) {
			t.Errorf("hand() = %v, shows %q and says %q, want %q", handErr, shown, output, want)
		}
	}
}

func TestAReadSaysNothingUnlessItFails(t *testing.T) {
	t.Parallel()

	for exit, want := range map[string]string{
		"0": "", "3": "monad-disks: sh -c echo said >&2; echo read; exit 3\nsaid\n",
	} {
		output := &strings.Builder{}
		printed, runErr := quiet(output)(
			t.Context(), "", "sh", "-c", "echo said >&2; echo read; exit "+exit,
		)
		if output.String() != want || (runErr == nil) != (exit == "0") ||
			(printed == "read\n") != (exit == "0") {
			t.Errorf("quiet() = %q, %v and says %q, want %q", printed, runErr, output, want)
		}
	}

	shut, openErr := os.Open(os.DevNull)
	if openErr != nil || shut.Close() != nil {
		t.Fatal(openErr)
	}
	if _, runErr := quiet(shut)(t.Context(), "", "false"); !errors.Is(runErr, os.ErrClosed) {
		t.Errorf("quiet() = %v, want the write that failed", runErr)
	}
}

func TestAReadHidesWhatACommandSaysOnlyWhenItsStatusIsAnAnswer(t *testing.T) {
	t.Parallel()

	for exit, want := range map[string]string{
		"2": "", "1": "monad-disks: sh -c echo said >&2; exit 1\nsaid\n",
	} {
		output := &strings.Builder{}
		_, runErr := quiet(output, 2)(t.Context(), "", "sh", "-c", "echo said >&2; exit "+exit)
		ended := &exec.ExitError{}
		if output.String() != want || !errors.As(runErr, &ended) ||
			strconv.Itoa(ended.ExitCode()) != exit {
			t.Errorf("quiet() = %v and says %q, want exit %s and %q", runErr, output, exit, want)
		}
	}
}

func TestTheProgramLacksNoPartOfItsServer(t *testing.T) {
	t.Parallel()

	host := reflect.ValueOf(thisServer()).Elem()
	for place := range host.NumField() {
		if host.Field(place).IsNil() {
			t.Errorf("the server has no %s", host.Type().Field(place).Name)
		}
	}
}

func TestCommandsTellAFullDiskAndAScrub(t *testing.T) {
	t.Parallel()

	for text, reason := range map[string]error{
		"ERROR: x: No space left on device": syscall.ENOSPC,
		"ERROR: ioctl(DEV_REPLACE_START) on '/x' returns error: scrub is in progress": syscall.
			EINPROGRESS,
	} {
		for exit, want := range map[string]error{"0": nil, "1": reason} {
			says := `echo "$0" >&2; exit ` + exit
			_, runErr := command(&strings.Builder{})(t.Context(), "", "sh", "-c", says, text)
			if !errors.Is(runErr, want) {
				t.Errorf("command() = %v after exit %s, want %v", runErr, exit, want)
			}
		}
	}
}

func TestClaimWantsAFreeDisk(t *testing.T) {
	t.Parallel()

	free := filepath.Join(t.TempDir(), "disk")
	if claimErr := claim(free); !errors.Is(claimErr, os.ErrNotExist) {
		t.Errorf("claim() = %v, want no such disk", claimErr)
	}
	place(t, free, "")
	if claimErr := claim(free); claimErr != nil {
		t.Errorf("claim() = %v, want a free disk", claimErr)
	}
}

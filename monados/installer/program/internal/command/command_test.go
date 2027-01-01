// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	keptFormat = "the log is %q"
	line       = "a message\n"
	echo       = "cat"
	message    = "echo a message >&2; "
	readFormat = "Read() = %q, %v"
	sawFormat  = "the person saw %q"
	search     = "PATH"
	secret     = "recovery-key"
	shell      = "sh"
	typed      = "typed"
)

func TestReadShowsTheMessagesOfAFailureOnly(t *testing.T) {
	t.Parallel()

	runner, screen, journal := trial(t)
	printed, readErr := runner.Read(t.Context(), typed, shell, "-c", message+echo)
	if readErr != nil || string(printed) != typed {
		t.Fatalf(readFormat, printed, readErr)
	}
	if screen.String() != "" {
		t.Errorf(sawFormat, screen)
	}

	_, readErr = runner.Read(t.Context(), typed, shell, "-c", message+"exit 3")
	if readErr == nil || !strings.Contains(readErr.Error(), "a message") || codeOf(readErr) != 3 {
		t.Errorf("Read() = %v, want the message and the code of the program", readErr)
	}
	if kept := journal(); strings.Count(kept, "\n"+line) != 2 ||
		strings.Contains(kept, typed) {
		t.Errorf(keptFormat, kept)
	}
}

func TestReadStopsAProgramThatPrintsMoreThanItMay(t *testing.T) {
	t.Parallel()

	runner, _, journal := trial(t)
	limited := runner.AtMost(len(typed))
	printed, readErr := limited.Read(t.Context(), typed, shell, "-c", echo)
	if readErr != nil || string(printed) != typed {
		t.Errorf(readFormat, printed, readErr)
	}
	started := time.Now()
	_, readErr = limited.Read(t.Context(), typed, shell, "-c", "cat; echo; exec sleep 5")
	if !errors.Is(readErr, errTooMuch) || time.Since(started) > 4*time.Second {
		t.Errorf("Read() = %v, after %s", readErr, time.Since(started))
	}
	printed, readErr = runner.Read(t.Context(), typed, shell, "-c", "cat; echo")
	if readErr != nil || string(printed) != typed+"\n" {
		t.Errorf(readFormat, printed, readErr)
	}
	if kept := journal(); !strings.Contains(kept, "more than it may: 5 bytes") {
		t.Errorf(keptFormat, kept)
	}
}

func TestSendGivesTheWholeInputToTheProgram(t *testing.T) {
	t.Parallel()

	runner, screen, _ := trial(t)
	const isWhole = message + `echo shown; [ "$(cat)" = typed ] || exit 3`
	sendErr := runner.Send(t.Context(), strings.NewReader(typed), shell, "-c", isWhole)
	if sendErr != nil || screen.String() != "" {
		t.Errorf("Send() = %v, and "+sawFormat, sendErr, screen)
	}
	sendErr = runner.Send(t.Context(), strings.NewReader("half"), shell, "-c", isWhole)
	if codeOf(sendErr) != 3 || !strings.HasSuffix(sendErr.Error(), "\na message") {
		t.Errorf("Send() = %v", sendErr)
	}
}

func TestReadKeepsCtrlCFromAProgramThatNothingCancels(t *testing.T) {
	t.Parallel()

	const group = 4
	for isAlone, ctx := range map[bool]context.Context{
		false: t.Context(), true: context.WithoutCancel(t.Context()),
	} {
		runner, _, _ := trial(t)
		printed, readErr := runner.Read(ctx, "", "cat", "/proc/self/stat")
		if readErr != nil {
			t.Fatal(readErr)
		}
		fields := strings.Fields(string(printed))
		want := map[bool]string{false: strconv.Itoa(syscall.Getpgrp()), true: fields[0]}[isAlone]
		if fields[group] != want {
			t.Errorf(
				"alone %t, Read() runs it in the group of %s, not %s",
				isAlone,
				fields[group],
				want,
			)
		}
	}
}

func TestReadStartsAgainWhatCtrlCKilledWhenNothingCancelsIt(t *testing.T) {
	t.Parallel()

	const (
		interrupt = "INT"
		killed    = "[ -e \"$0\" ] || { : >\"$0\"; kill -%s $$; }; cat"
	)
	for name, test := range map[string]struct {
		ctx    context.Context //nolint:containedctx // Each case has its own.
		signal string
		want   string
	}{
		"nothing cancels it":       {context.WithoutCancel(t.Context()), interrupt, typed},
		"the person cancels it":    {t.Context(), interrupt, ""},
		"it did not die of Ctrl+C": {context.WithoutCancel(t.Context()), "KILL", ""},
	} {
		runner, _, _ := trial(t)
		mark := filepath.Join(t.TempDir(), "mark")
		printed, readErr := runner.Read(
			test.ctx, typed, shell, "-c", fmt.Sprintf(killed, test.signal), mark,
		)
		if string(printed) != test.want || (readErr == nil) != (test.want != "") {
			t.Errorf("%s: Read() = %q, %v, want %q", name, printed, readErr, test.want)
		}
	}
}

func TestRunShowsAndKeepsWhatTheProgramPrints(t *testing.T) {
	t.Parallel()

	runner, screen, journal := trial(t)
	runErr := runner.Run(t.Context(), shell, "-c", message+"exit 3")
	if runErr == nil {
		t.Fatal("Run() did not fail")
	}
	if screen.String() != line {
		t.Errorf(sawFormat, screen)
	}
	if kept := journal(); !strings.Contains(kept, "\n"+line) ||
		!strings.Contains(kept, "exit status 3") {
		t.Errorf(keptFormat, kept)
	}
}

func TestRunSaysThatTheProgramFoundNoRoom(t *testing.T) {
	t.Parallel()

	const full = "echo No space left on device >&2; "
	for script, told := range map[string]string{
		full + "exit 1":    "sh failed: exit status 1: no space left on device",
		full:               "<nil>",
		message + "exit 1": "sh failed: exit status 1",
	} {
		runner, _, _ := trial(t)
		runErr := runner.Run(t.Context(), shell, "-c", script)
		if fmt.Sprint(runErr) != told {
			t.Errorf("Run() = %v after %q, want %q", runErr, script, told)
		}
	}
}

func TestTalkKeepsNoSecret(t *testing.T) {
	t.Parallel()

	runner, screen, journal := trial(t)
	runErr := runner.Talk(t.Context(), shell, "-c", `printf '%s-%s' recovery key`)
	if runErr != nil {
		t.Fatal(runErr)
	}
	if screen.String() != secret {
		t.Errorf(sawFormat, screen)
	}
	if kept := journal(); strings.Contains(kept, secret) || !strings.Contains(kept, shell) {
		t.Errorf(keptFormat, kept)
	}
}

func TestEchoTurnsOffWhatThePersonTypes(t *testing.T) {
	t.Setenv(search, standIn(t, "echo $@"))
	runner, screen, _ := trial(t)
	echoErr := errors.Join(runner.Echo(t.Context(), false), runner.Echo(t.Context(), true))
	if echoErr != nil || screen.String() != "-echo\necho\n" {
		t.Errorf("Echo() = %v, and ran stty with %q", echoErr, screen)
	}
}

func TestEchoComesBackWhenCtrlCKillsStty(t *testing.T) {
	folder := standIn(t, `[ -e "$0.ran" ] && echo "$@" && exit; : >"$0.ran"; kill -INT $$`)
	t.Setenv(search, folder)
	for want, ctx := range map[string]context.Context{
		"": t.Context(), "echo\n": context.WithoutCancel(t.Context()),
	} {
		runner, screen, _ := trial(t)
		echoErr := runner.Echo(ctx, true)
		if (echoErr == nil) != (want != "") || screen.String() != want {
			t.Errorf("Echo() = %v, and ran stty with %q, want %q", echoErr, screen, want)
		}
		if removeErr := os.Remove(filepath.Join(folder, "stty.ran")); removeErr != nil {
			t.Error(removeErr)
		}
	}
}

func TestTalkSaysThatTheProgramFailed(t *testing.T) {
	t.Parallel()

	runner, screen, _ := trial(t)
	talkErr := runner.Talk(t.Context(), shell, "-c", "exit 3")
	if fmt.Sprint(talkErr) != "sh failed: exit status 3" || codeOf(talkErr) != 3 ||
		screen.String() != "" {
		t.Errorf("Talk() = %v, after %q", talkErr, screen)
	}
}

func TestReadKeepsTheEndOfALongMessage(t *testing.T) {
	t.Parallel()

	runner, screen, _ := trial(t)
	_, readErr := runner.Read(
		t.Context(), "", shell, "-c", "seq 10000 >&2; echo the end >&2; exit 1",
	)
	if readErr == nil || !strings.HasSuffix(readErr.Error(), "the end") ||
		len(readErr.Error()) > 2*tailSize {
		t.Errorf("Read() = %v", readErr)
	}
	if screen.String() != "" {
		t.Errorf(sawFormat, screen)
	}
}

func codeOf(failure error) int {
	var ended *exec.ExitError
	if !errors.As(failure, &ended) {
		return 0
	}

	return ended.ExitCode()
}

func standIn(t *testing.T, script string) string {
	t.Helper()

	folder := t.TempDir()
	//nolint:gosec // The runner runs it.
	writeErr := os.WriteFile(
		filepath.Join(folder, "stty"), []byte("#!/bin/sh\n"+script+"\n"), 0o700,
	)
	if writeErr != nil {
		t.Fatal(writeErr)
	}

	return folder
}

func trial(t *testing.T) (*Runner, *strings.Builder, func() string) {
	t.Helper()

	journal, createErr := os.Create(filepath.Join(t.TempDir(), "log"))
	if createErr != nil {
		t.Fatal(createErr)
	}
	t.Cleanup(func() {
		if closeErr := journal.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	screen := &strings.Builder{}

	return New(strings.NewReader(""), screen, screen, journal), screen, func() string {
		kept, readErr := os.ReadFile(journal.Name())
		if readErr != nil {
			t.Fatal(readErr)
		}

		return string(kept)
	}
}

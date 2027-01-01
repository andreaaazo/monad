// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	stepsFile  = "MONAD_DISKS_STEPS"
	wordsAsked = "MONAD_DISKS_WORDS"
)

func TestEachStepOutlivesTheReaderOfItsOutput(t *testing.T) {
	t.Parallel()

	if name := os.Getenv(stepsFile); name != "" {
		outlivesItsReader([]string{keepName, "/disk/a"})
		takesSteps(t, name)

		return
	}

	name := filepath.Join(t.TempDir(), "steps")
	again := readerless(t, stepsFile+"="+name)
	runErr := again.Run()
	steps, readErr := os.ReadFile(name) //nolint:gosec // The test named it.
	if runErr != nil || readErr != nil || string(steps) != "one\ntwo\nthree\n" {
		t.Errorf("with no reader the steps are %q, %v, %v, want all three", steps, runErr, readErr)
	}
}

func TestAClosedPipeIsNoFaultOfAWrite(t *testing.T) {
	t.Parallel()

	reader, writer, pipeErr := os.Pipe()
	full, openErr := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if pipeErr != nil || openErr != nil {
		t.Fatal(pipeErr, openErr)
	}
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	for output, want := range map[*os.File]bool{writer: false, full: true} {
		_, writeErr := output.WriteString("said")
		if writeErr == nil || isFault(writeErr) != want {
			t.Errorf("isFault(%v) = %t, want %t", writeErr, !want, want)
		}
		if closeErr := output.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}
	if isFault(nil) {
		t.Error("isFault(nil) = true, want false")
	}
}

func TestOnlyAChangeOutlivesTheReaderOfItsOutput(t *testing.T) {
	t.Parallel()

	if words := os.Getenv(wordsAsked); words != "" {
		os.Args = append(os.Args[:1], strings.Fields(words)...)
		main()
	}

	for words, want := range map[string]string{
		"--help": "signal: broken pipe", "status": "signal: broken pipe",
		"join": "signal: broken pipe", "lets-update": "signal: broken pipe",
		"join /disk/a": "exit status 77", "return-disks": "exit status 77",
	} {
		runErr := readerless(t, wordsAsked+"="+words).Run()
		if runErr == nil || runErr.Error() != want {
			t.Errorf("with no reader %s ends with %v, want %s", words, runErr, want)
		}
	}
}

func takesSteps(t *testing.T, name string) {
	t.Helper()

	lasting := context.WithoutCancel(t.Context())
	for _, step := range []string{
		"echo one >>" + name, "echo two >>" + name, "kill -s PIPE $$; echo deaf >>" + name,
		"echo three >>" + name,
	} {
		_, stepErr := command(os.Stderr)(lasting, "", "sh", "-c", step)
		t.Log(stepErr)
	}
}

func readerless(t *testing.T, asked string) *exec.Cmd {
	t.Helper()

	reader, writer, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	t.Cleanup(func() {
		if closeErr := writer.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	//nolint:gosec // It is this test again, with the words of its own table.
	again := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	again.Env = append(os.Environ(), asked)
	again.Stdout, again.Stderr = writer, writer

	return again
}

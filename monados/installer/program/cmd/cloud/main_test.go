// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

const (
	path   = "PATH"
	server = "192.0.2.2"
)

var errLoud = errors.New("a é\n\x1b[2J\r\x9b")

func TestRunExplainsHowToUseIt(t *testing.T) {
	t.Parallel()

	for arguments, want := range map[string]int{
		"--help":                      exitSuccess,
		"":                            exitUsage,
		"look":                        exitUsage,
		"erase " + server:             exitUsage,
		"look " + server + " again":   exitUsage,
		"reach " + server:             exitUsage,
		"reach alice again " + server: exitUsage,
	} {
		var stdout, stderr strings.Builder
		code := run(
			t.Context(), strings.Fields(arguments), t.TempDir(),
			&screen{stdout: &stdout, stderr: &stderr},
		)
		isHelp := want == exitSuccess
		if code != want || (stdout.String() == usage) != isHelp ||
			(stderr.String() == usage) == isHelp {
			t.Errorf("run(%q) = %d, want %d and the usage", arguments, code, want)
		}
	}
}

func TestRunSaysWhyItStops(t *testing.T) {
	t.Setenv(path, "")

	session := t.TempDir()
	for name, test := range map[string]struct{ session, arguments, told string }{
		"no session":  {"", "look " + server, errNoSession.Error()},
		"a name":      {session, "look example.org", "with an IP address"},
		"no identity": {session, "look " + server, "check the identity of the machine: "},
		"no person":   {session, "reach ../alice " + server, "a folder of people/"},
		"no nix":      {session, "reach alice " + server, "build the system in memory: "},
	} {
		var stdout, stderr strings.Builder
		code := run(
			t.Context(), strings.Fields(test.arguments), test.session,
			&screen{stdin: strings.NewReader(""), stdout: &stdout, stderr: &stderr},
		)
		if code != exitFailure || !strings.Contains(stderr.String(), test.told) {
			t.Errorf("%s: run() = %d, %q", name, code, stderr.String())
		}
	}
}

func TestAFailureWritesAsTextAlone(t *testing.T) {
	t.Parallel()

	var stdout, stderr strings.Builder
	broken := iotest.ErrReader(errLoud)
	code := run(t.Context(), []string{lookAction, server}, t.TempDir(), &screen{
		stdin: broken, stdout: &stdout, stderr: &stderr,
	})
	if code != exitFailure || !strings.HasSuffix(stderr.String(), "a é\n\uFFFD[2J\uFFFD\uFFFD\n") {
		t.Errorf("a failure writes %q", stderr.String())
	}
}

func TestAMachineThatNeverStopsTalkingIsLeft(t *testing.T) {
	const loud = "#!/bin/sh\nline=$(printf %%%[1]dd 0)\ni=0\n" +
		"while [ $i -lt %[1]d ]; do echo \"$line\"; i=$((i + 1)); done\n"

	folder := t.TempDir()
	program := filepath.Join(folder, "ssh-keyscan")
	//nolint:gosec // The command runs it.
	writeErr := os.WriteFile(program, fmt.Appendf(nil, loud, 1<<10), 0o700)
	if writeErr != nil {
		t.Fatal(writeErr)
	}
	t.Setenv(path, folder)
	var stdout, stderr strings.Builder
	code := run(t.Context(), []string{lookAction, server}, t.TempDir(), &screen{
		stdin: strings.NewReader("JtpDD3Av4aFE\n"), stdout: &stdout, stderr: &stderr,
	})
	told := "more than it may: 1048576 bytes"
	if code != exitFailure || !strings.Contains(stderr.String(), told) {
		t.Errorf("run() = %d, %q", code, stderr.String())
	}
}

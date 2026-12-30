// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

const server = "192.0.2.2"

var errLoud = errors.New("a é\n\x1b[2J\r\x9b")

func TestRunExplainsHowToUseIt(t *testing.T) {
	t.Parallel()

	for arguments, want := range map[string]int{
		"--help":                    exitSuccess,
		"":                          exitUsage,
		"look":                      exitUsage,
		"erase " + server:           exitUsage,
		"look " + server + " again": exitUsage,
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
	t.Parallel()

	session := t.TempDir()
	for name, test := range map[string]struct{ session, target, told string }{
		"no session":  {"", server, errNoSession.Error()},
		"a name":      {session, "example.org", "with an IP address"},
		"no identity": {session, server, "check the identity of the machine: "},
	} {
		var stdout, stderr strings.Builder
		code := run(
			t.Context(), []string{lookAction, test.target}, test.session,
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

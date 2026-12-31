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

	flake  = "flake.nix"
	broken = "broken"
	later  = "later"
	now    = "now"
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
		"prepare " + server:           exitUsage,
		"install " + server:           exitUsage,
		"mend " + server:              exitUsage,
		"look trial " + server:        exitUsage,
	} {
		var stdout, stderr strings.Builder
		code := run(
			t.Context(), strings.Fields(arguments), session{private: t.TempDir()},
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

	folder := folderOfAnOwner(t)
	good := session{private: folder}
	asking := func(questions string) session {
		return session{private: folder, questions: filepath.Join(folder, questions)}
	}
	const (
		install = "install trial " + server
		mend    = "mend trial " + server
		noCloud = "installs no cloud server yet"
		prepare = "prepare trial " + server

		rootAlone = "the ADDRESS of the server"
	)
	for name, test := range map[string]struct {
		here            session
		arguments, told string
	}{
		"no session":   {session{}, "look " + server, errNoSession.Error()},
		"a name":       {good, "look example.org", "with an IP address"},
		"no identity":  {good, "look " + server, "check the identity of the machine: "},
		"no person":    {good, "reach ../alice " + server, "a folder of people/"},
		"no nix":       {good, "reach alice " + server, "build the system in memory: "},
		"a user":       {good, "prepare trial a@" + server, rootAlone},
		"an admin":     {good, "install trial a@" + server, rootAlone},
		"an owner":     {good, "mend trial a@" + server, rootAlone},
		"no questions": {good, prepare, "read what a host file may say: "},
		"no schema":    {asking(broken), prepare, "unexpected end of JSON"},
		"not yet":      {asking(later), prepare, noCloud},
		"never yet":    {asking(later), install, noCloud},
		"nor mended":   {asking(later), mend, noCloud},
		"no reader":    {asking(now), prepare, "read hosts/trial/host.nix"},
		"nothing yet":  {asking(now), install, "run again:\n  cloud install trial " + server},
		"no server":    {asking(now), mend, "run again:\n  cloud mend trial " + server},
	} {
		var stdout, stderr strings.Builder
		code := run(
			t.Context(), strings.Fields(test.arguments), test.here,
			&screen{stdin: strings.NewReader(""), stdout: &stdout, stderr: &stderr},
		)
		if code != exitFailure || !strings.Contains(stderr.String(), test.told) {
			t.Errorf("%s: run() = %d, %q", name, code, stderr.String())
		}
	}
}

func TestRunStartsNoSystemFromAFolderThatIsNotOfAnOwner(t *testing.T) {
	t.Setenv(path, "")

	here := session{private: folderOfAnOwner(t)}
	code := filepath.Join("contracts", "host")
	if makeErr := os.MkdirAll(code, 0o700); makeErr != nil {
		t.Fatal(makeErr)
	}
	filter := filepath.Join(code, "redact.nix")
	if writeErr := os.WriteFile(filter, nil, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	checkFolder(t, here, "this is the code of monadOS, which is public")
	if removeErr := os.Remove(flake); removeErr != nil {
		t.Fatal(removeErr)
	}
	checkFolder(t, here, "run this in the folder that holds hosts/, people/ and flake.nix")
}

func TestAFailureWritesAsTextAlone(t *testing.T) {
	t.Parallel()

	var stdout, stderr strings.Builder
	broken := iotest.ErrReader(errLoud)
	code := run(t.Context(), []string{lookAction, server}, session{private: t.TempDir()}, &screen{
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
	code := run(t.Context(), []string{lookAction, server}, session{private: t.TempDir()}, &screen{
		stdin: strings.NewReader("JtpDD3Av4aFE\n"), stdout: &stdout, stderr: &stderr,
	})
	told := "more than it may: 1048576 bytes"
	if code != exitFailure || !strings.Contains(stderr.String(), told) {
		t.Errorf("run() = %d, %q", code, stderr.String())
	}
}

// checkFolder sees that reach refuses the folder where it runs, and that look does not read it.
func checkFolder(t *testing.T, here session, told string) {
	t.Helper()

	for arguments, want := range map[string]string{
		"reach alice " + server: "\ncloud: " + told,
		"look " + server:        "\ncloud: check the identity of the machine: ",
	} {
		var stdout, stderr strings.Builder
		code := run(t.Context(), strings.Fields(arguments), here, &screen{
			stdin: strings.NewReader(""), stdout: &stdout, stderr: &stderr,
		})
		if code != exitFailure || !strings.HasPrefix(stderr.String(), want) {
			t.Errorf("%s: run() = %d, %q, want %q", arguments, code, stderr.String(), want)
		}
	}
}

// folderOfAnOwner enters a folder with a host, beside three files of questions: broken, one that
// takes no cloud server yet (later), and one that does (now).
func folderOfAnOwner(t *testing.T) string {
	t.Helper()

	folder := t.TempDir()
	host := filepath.Join(folder, "hosts", "trial")
	if makeErr := os.MkdirAll(host, 0o700); makeErr != nil {
		t.Fatal(makeErr)
	}
	t.Chdir(folder)
	for file, content := range map[string]string{
		flake:                  "",
		"hosts/trial/host.nix": "{ }",

		now: `{"schema": {"kind": "group", "fields": {"role": {"fields": {"cloud": {}}}}}}`,

		later: `{"schema": {"kind": "group", "fields": {"role": {"notYet": ["cloud"]}}}}`,

		broken: "",
	} {
		writeErr := os.WriteFile(filepath.Join(folder, file), []byte(content), 0o600)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	return folder
}

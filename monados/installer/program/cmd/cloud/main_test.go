// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"
)

const (
	host   = "trial"
	path   = "PATH"
	server = "192.0.2.2"

	flake  = "flake.nix"
	broken = "broken"
	whole  = "whole"
)

var errLoud = errors.New("a é\n\x1b[2J\r\x9b")

// shown is a terminal that keeps what it shows.
type shown struct {
	terminal *os.File
	said     string
}

func (screen *shown) Fd() uintptr { return screen.terminal.Fd() }

func (screen *shown) Write(content []byte) (int, error) {
	screen.said += string(content)

	return len(content), nil
}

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
		"a capital":    {good, "reach Andrea " + server, "small letters, digits, - and _ alone"},
		"32 letters":   {good, "reach " + strings.Repeat("a", 32) + " " + server, "31 at most"},
		"31 letters":   {good, "reach _" + strings.Repeat("a", 30) + " " + server, "build the "},
		"no nix":       {good, "reach alice " + server, "build the system in memory: "},
		"a user":       {good, "prepare trial a@" + server, rootAlone},
		"an admin":     {good, "install trial a@" + server, rootAlone},
		"an owner":     {good, "mend trial a@" + server, rootAlone},
		"no questions": {good, prepare, "read what a host file may say: "},
		"no schema":    {asking(broken), prepare, "unexpected end of JSON"},
		"no reader":    {asking(whole), prepare, "read hosts/trial/host.nix"},
		"nothing yet":  {asking(whole), install, "run again:\n  cloud install trial " + server},
		"no server":    {asking(whole), mend, "run again:\n  cloud mend trial " + server},
	} {
		var stderr strings.Builder
		code := run(
			t.Context(), strings.Fields(test.arguments), test.here,
			&screen{stdin: strings.NewReader(""), stdout: onTerminal(t), stderr: &stderr},
		)
		if code != exitFailure || !strings.Contains(stderr.String(), test.told) {
			t.Errorf("%s: run() = %d, %q", name, code, stderr.String())
		}
	}
}

func TestASecretOfTheDiskGoesToAScreenAlone(t *testing.T) {
	here, began := recording(t)
	t.Setenv(path, filepath.Dir(began))

	for _, action := range []string{installAction, mendAction} {
		arguments := []string{action, host, server}
		typed := "\n  cloud " + strings.Join(arguments, " ") + "\n"
		for name, keeper := range keepers(t) {
			var stderr strings.Builder
			code := run(t.Context(), arguments, here, &screen{stdout: keeper, stderr: &stderr})
			_, statErr := os.Stat(began)
			told := stderr.String()
			if code != exitUsage || !strings.HasSuffix(told, typed) || statErr == nil {
				t.Errorf("%s with %s = %d, %q, began: %v", action, name, code, told, statErr == nil)
			}
		}
	}
}

func TestACommandOfTheCloudBeginsWhereItsSecretIsSafe(t *testing.T) {
	here, began := recording(t)
	t.Setenv(path, filepath.Dir(began))

	for action, output := range map[string]io.Writer{
		installAction: onTerminal(t), mendAction: onTerminal(t), prepareAction: io.Discard,
	} {
		code := run(t.Context(), []string{action, host, server}, here, &screen{
			stdin: strings.NewReader(""), stdout: output, stderr: io.Discard,
		})
		if removeErr := os.Remove(began); removeErr != nil || code != exitFailure {
			t.Errorf("%s = %d, and began: %v", action, code, removeErr)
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

// folderOfAnOwner enters a folder with a host, beside two files of questions: broken and whole.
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

		whole: `{"schema": {"kind": "group", "fields": {"role": {"fields": {"cloud": {}}}}}}`,

		broken: "",
	} {
		writeErr := os.WriteFile(filepath.Join(folder, file), []byte(content), 0o600)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	return folder
}

func onTerminal(t *testing.T) *shown {
	t.Helper()

	terminal, openErr := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() {
		if closeErr := terminal.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	return &shown{terminal: terminal}
}

// keepers are a pipe and a file, which keep what goes there.
func keepers(t *testing.T) map[string]*os.File {
	t.Helper()

	taken, given, pipeErr := os.Pipe()
	file, fileErr := os.Create(filepath.Join(t.TempDir(), "kept"))
	if failure := errors.Join(pipeErr, fileErr); failure != nil {
		t.Fatal(failure)
	}
	t.Cleanup(func() {
		if closeErr := errors.Join(taken.Close(), given.Close(), file.Close()); closeErr != nil {
			t.Error(closeErr)
		}
	})

	return map[string]*os.File{"a file": file, "a pipe": given}
}

// recording enters the folder of an owner where each program only says, in a file, that it began.
func recording(t *testing.T) (here session, began string) {
	t.Helper()

	folder, programs := folderOfAnOwner(t), t.TempDir()
	began = filepath.Join(programs, "began")
	for _, program := range []string{"nix", "nix-instantiate", "ssh"} {
		content := []byte("#!/bin/sh\necho >" + began + "\nexit 1\n")
		//nolint:gosec // The command runs it.
		writeErr := os.WriteFile(filepath.Join(programs, program), content, 0o700)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	return session{private: folder, questions: filepath.Join(folder, whole)}, began
}

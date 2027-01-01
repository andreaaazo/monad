// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

const (
	helpFlag     = "--help"
	host         = "trial"
	lockedMemory = 8
)

var errMute = errors.New("nothing is said, and nothing runs")

type mute struct {
	installation.Person
	installation.Programs
}

func (mute) Read(_ context.Context, _, _ string, _ ...string) ([]byte, error) {
	return nil, errMute
}

func (mute) Say(string) error { return errMute }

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

func TestTheProgramOutlivesWhoReadItsOutput(t *testing.T) {
	const again = "MONADOS_INSTALLER_UNREAD"

	if os.Getenv(again) != "" {
		os.Args = append(os.Args[:1], helpFlag)
		main()
	}
	t.Parallel()

	reader, writer, pipeErr := os.Pipe()
	if failure := errors.Join(pipeErr, reader.Close()); failure != nil {
		t.Fatal(failure)
	}
	//nolint:gosec // It is this test again.
	program := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	program.Env, program.Stdout = append(os.Environ(), again+"=1"), writer
	runErr := program.Run()
	if code := program.ProcessState.ExitCode(); code != exitFailure {
		t.Errorf("with nobody who reads, the program ends with %d, %v", code, runErr)
	}
	if closeErr := writer.Close(); closeErr != nil {
		t.Error(closeErr)
	}
}

func TestRunExplainsHowToUseIt(t *testing.T) {
	t.Parallel()

	for arguments, want := range map[string]int{
		helpFlag:            exitSuccess,
		"":                  exitUsage,
		"install":           exitUsage,
		"erase trial":       exitUsage,
		"erase":             exitUsage,
		"install trial now": exitUsage,
		"open trial":        exitUsage,
	} {
		var stdout, stderr strings.Builder
		code := run(
			t.Context(), strings.Fields(arguments), strings.NewReader(""), &stdout, &stderr,
		)
		if code != want || stdout.String()+stderr.String() != usage {
			t.Errorf("run(%q) = %d, want %d and the usage", arguments, code, want)
		}
	}
}

func TestEachActionStartsWithItsOwnStep(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	folderErr := os.MkdirAll(folder+"/hosts/"+host+"/key.pub/full", 0o700)
	if folderErr != nil {
		t.Fatal(folderErr)
	}
	image := &installation.Image{
		Data: folder, Installed: &installation.Installed{},
	}
	const look = "look at the disks: "
	for action, first := range map[string]string{
		enrollAction:  look,
		installAction: "forget the old key of the host: ",
		openAction:    look,
		prepareAction: "read the machine: ",
		repairAction:  look,
	} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()

			started := installation.New(image, installation.Paths{
				System:  fstest.MapFS{},
				Target:  t.TempDir(),
				Working: t.TempDir() + "/monad",
			}, mute{}, mute{}, slog.New(slog.DiscardHandler))
			arguments := []string{action, host}
			if action == openAction {
				arguments = arguments[:1]
			}
			told := fmt.Sprint(choose(arguments)(started, t.Context(), host))
			isOpen := strings.Contains(told, "again: installer open")
			if !strings.HasPrefix(told, first) || isOpen != (action == openAction) {
				t.Errorf("%s fails with %q, want %q", action, told, first)
			}
		})
	}
}

func TestOnlyALogThatIsNotKeptIsLost(t *testing.T) {
	t.Parallel()

	for cause, want := range map[error]string{
		errMute: "enroll trial: nothing is said, and nothing runs\nThe log is in" +
			" /var/log/installer.log, and is lost when the machine turns off.",
		installation.ErrLogKept: "enroll trial: the log is kept on the disk",
	} {
		stopped := &stoppedError{action: enrollAction, cause: cause, host: host}
		if stopped.Error() != want || !errors.Is(stopped, cause) {
			t.Errorf("the failure says %q, want %q", stopped, want)
		}
	}
}

func TestRunStopsOutsideTheISO(t *testing.T) {
	t.Parallel()

	stdout, stderr := onTerminal(t), onTerminal(t)
	code := run(t.Context(), []string{installAction, host}, strings.NewReader(""), stdout, stderr)
	if code != exitFailure || !strings.Contains(stderr.said, imageFile) {
		t.Fatalf("run() = %d, %q", code, stderr.said)
	}
	if run(t.Context(), []string{"open"}, nil, stdout, stderr) != exitFailure {
		t.Error("run() takes no open without a host")
	}
}

func TestInstallShowsItsSecretOnAScreenAlone(t *testing.T) {
	t.Parallel()

	const begins, ends = "\ninstaller: this command shows a secret", "\n  installer install trial\n"
	for name, keeper := range keepers(t) {
		screen, faults := onTerminal(t), onTerminal(t)
		code := run(t.Context(), []string{installAction, host}, nil, keeper, faults)
		told := faults.said
		if code != exitUsage || !strings.HasPrefix(told, begins) || !strings.HasSuffix(told, ends) {
			t.Errorf("with %s for what it shows, run() = %d, %q", name, code, told)
		}
		code = run(t.Context(), []string{installAction, host}, nil, screen, keeper)
		if code != exitUsage || screen.said != told {
			t.Errorf("with %s for its errors, run() = %d, %q", name, code, screen.said)
		}
	}
}

func TestACommandThatShowsNoSecretWritesAnywhere(t *testing.T) {
	t.Parallel()

	for _, arguments := range [][]string{
		{enrollAction, host}, {openAction}, {prepareAction, host}, {repairAction, host},
	} {
		var stdout, stderr strings.Builder
		code := run(t.Context(), arguments, nil, &stdout, &stderr)
		if code != exitFailure || !strings.Contains(stderr.String(), imageFile) {
			t.Errorf("run(%q) = %d, %q", arguments, code, stderr.String())
		}
	}
}

func TestTheProgramStaysInMemory(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	writeErr := errors.Join(
		os.WriteFile(folder+"/empty", nil, logMode),
		os.WriteFile(folder+"/program", make([]byte, 8193), logMode),
	)
	if writeErr != nil {
		t.Fatal(writeErr)
	}
	if holdErr := hold(folder + "/program"); holdErr != nil {
		t.Fatal(holdErr)
	}
	mapped, readErr := os.ReadFile("/proc/self/smaps")
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !regexp.MustCompile(folder + `/program\n(\w+:.*\n)*?Locked: +12 kB\n`).Match(mapped) {
		t.Errorf("the program is not locked whole in\n%s", mapped)
	}

	lockNoMore(t)
	for name, cause := range map[string]string{
		"/none":             "open the program: open /none: no such file or directory",
		"/proc/self/mem":    "read the program: read /proc/self/mem: input/output error",
		folder + "/empty":   "map the program: invalid argument",
		folder + "/program": "lock the program: operation not permitted",
	} {
		want := cause + `
This program needs the whole of itself in memory. Turn the machine off and on, and
start from this USB stick again: if it says the same, start from another one, or
write this one again. In this run no disk was touched.`
		if told := fmt.Sprint(hold(name)); told != want {
			t.Errorf("hold(%q) = %s, want %s", name, told, want)
		}
	}
}

func lockNoMore(t *testing.T) {
	t.Helper()

	var limit syscall.Rlimit
	limitErr := syscall.Getrlimit(lockedMemory, &limit)
	if limitErr != nil {
		t.Fatal(limitErr)
	}
	t.Cleanup(func() {
		if restoreErr := syscall.Setrlimit(lockedMemory, &limit); restoreErr != nil {
			t.Error(restoreErr)
		}
	})
	limitErr = syscall.Setrlimit(lockedMemory, &syscall.Rlimit{Cur: 0, Max: limit.Max})
	if limitErr != nil {
		t.Fatal(limitErr)
	}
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

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

func TestRunTakesNoOtherOrder(t *testing.T) {
	t.Parallel()

	for _, arguments := range [][]string{nil, {"install"}, {"begin", "finish"}} {
		var stdout, stderr strings.Builder
		code := run(t.Context(), arguments, t.TempDir(), &screen{stdout: &stdout, stderr: &stderr})
		if code != exitUsage || stderr.String() != usage || stdout.String() != "" {
			t.Errorf("run(%q) = %d, %q", arguments, code, stderr.String())
		}
	}
}

func TestRunDoesWhatThePCWrote(t *testing.T) {
	t.Setenv("PATH", "")

	for told, action := range map[string]string{
		"look at the disks: ": "begin", "install the system: ": "finish",
		"check who enters this system in memory: ": "unlock",
		"check the persistence root is mounted: ":  "mend",
	} {
		order := `{"host": "trial", "system": "/system",
			"plan": {"disks": ["/disk"], "locked": {"name": "none"}}}`
		said, folder := ordered(t, action, order)
		if !strings.HasPrefix(said, "\ncloud: "+told) {
			t.Errorf("%s says %q", action, said)
		}
		//nolint:gosec // The test made the folder.
		kept, readErr := os.ReadFile(filepath.Join(folder, "log"))
		if readErr != nil || !strings.Contains(string(kept), strings.TrimSuffix(told, ": ")) {
			t.Errorf("the log of %s is %q, %v", action, kept, readErr)
		}
		found, statErr := os.Stat(filepath.Join(folder, "log"))
		if statErr != nil || found.Mode().Perm() != 0o600 {
			t.Errorf("others may read the log of %s: %v, %v", action, found, statErr)
		}
	}
}

//nolint:paralleltest // It writes programs and runs them.
func TestEachSignalThatEndsTheRunClosesTheDisk(t *testing.T) {
	folder := os.Getenv("MONAD_TEST_FOLDER")
	if folder != "" {
		if code := serve([]string{"mend"}, folder); code != exitFailure {
			t.Errorf("mend ends with %d", code)
		}

		return
	}

	for _, sent := range []os.Signal{os.Interrupt, syscall.SIGHUP, syscall.SIGTERM} {
		folder = filled(t, map[string]string{
			"cryptsetup":    "#!/bin/sh\necho \"$*\" >\"$MONAD_TEST_FOLDER/closed\"\n",
			"nixos-install": "#!/bin/sh\necho begun\nread -r _\n",
			"order.json": `{"host": "trial", "system": "/system",
				"plan": {"persistence": "../proc", "locked": {"name": "../null"}}}`,
		})
		t.Setenv("PATH", folder)
		t.Setenv("MONAD_TEST_FOLDER", folder)

		ended := endBy(t, sent)
		//nolint:gosec // The test made the folder.
		closed, readErr := os.ReadFile(filepath.Join(folder, "closed"))
		if ended != nil || string(closed) != "close ../null\n" {
			t.Errorf("after %s, the run ends with %v, and cryptsetup runs with %q, %v",
				sent, ended, closed, readErr)
		}
	}
}

func TestADiskWritesOnTheTerminalOfThePCAsTextAlone(t *testing.T) {
	const prints = "#!/bin/sh\nprintf '%%b\\n' '%s'\n"
	folder := filled(t, map[string]string{
		"lsblk": fmt.Sprintf(prints, `{"blockdevices": [{"name": "vda", "type": "disk",`+
			` "size": 2000000000, "model": "small\\n\\u001b[2Jforged"}]}`),
		"udevadm": fmt.Sprintf(prints, "DEVLINKS=/dev/disk/by-path/pci-0000:00:05.0"),
	})
	t.Setenv("PATH", folder)

	said, _ := ordered(t, "begin", `{"plan": {"disks": ["/dev/disk/by-path/pci-0000:00:05.0"]}}`)
	if !strings.Contains(said, "too small for monadOS: small \ufffd[2Jforged, ") {
		t.Errorf("of a disk with a forged name, begin says %q", said)
	}
}

func TestRunRefusesAnOrderThatItCannotRead(t *testing.T) {
	t.Parallel()

	for order, told := range map[string]string{"": "open ", "broken": "invalid character "} {
		if said, _ := ordered(t, "begin", order); !strings.HasPrefix(
			said, "\ncloud: read what the PC asks: "+told,
		) {
			t.Errorf("of the order %q, begin says %q", order, said)
		}
	}
}

func TestThePCLearnsWhetherTheEraseHadBegun(t *testing.T) {
	t.Parallel()

	reader, writer := io.Pipe()
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	for failure, want := range map[error]int{
		nil: exitSuccess, errors.ErrUnsupported: exitFailure,
		fmt.Errorf("%w: a step", installation.ErrBegun): installation.ExitBegun,
		fmt.Errorf("%w: a step", installation.ErrHeld):  installation.ExitHeld,
	} {
		var stderr strings.Builder
		if code := end(&stderr, failure); code != want || (stderr.Len() > 0) != (failure != nil) {
			t.Errorf("of %v, the command ends with %d, after %q", failure, code, stderr.String())
		}
		if code := end(writer, failure); code != want {
			t.Errorf("of %v, with nobody to tell, it ends with %d", failure, code)
		}
	}
}

func TestTheLastErrorIsTextAlone(t *testing.T) {
	t.Parallel()

	var stderr strings.Builder
	//nolint:err113 // It is what a program of the server may print.
	end(&stderr, errors.New("lsblk failed:\n\u001b[2Jforged"))
	if stderr.String() != "\ncloud: lsblk failed:\n\ufffd[2Jforged\n" {
		t.Errorf("the last error is %q", stderr.String())
	}
}

// endBy starts this test again as the command, and sends it a signal once the installation of the
// system began.
func endBy(t *testing.T, sent os.Signal) error {
	t.Helper()

	//nolint:gosec // It is this test again, in a process of its own.
	started := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	_, inputErr := started.StdinPipe()
	output, outputErr := started.StdoutPipe()
	if startErr := errors.Join(inputErr, outputErr, started.Start()); startErr != nil {
		t.Fatal(startErr)
	}
	said := bufio.NewReader(output)
	for line := ""; line != "begun\n"; {
		var readErr error
		if line, readErr = said.ReadString('\n'); readErr != nil {
			t.Fatalf("the run ended before the installation: %v", readErr)
		}
	}

	return errors.Join(started.Process.Signal(sent), started.Wait())
}

// filled is a new folder with these files, which a run may start.
func filled(t *testing.T, files map[string]string) string {
	t.Helper()

	folder := t.TempDir()
	for name, content := range files {
		//nolint:gosec // The test runs them.
		writeErr := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o700)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	return folder
}

func ordered(t *testing.T, action, order string) (said, folder string) {
	t.Helper()

	folder = t.TempDir()
	if order != "" {
		writeErr := os.WriteFile(filepath.Join(folder, "order.json"), []byte(order), 0o600)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}
	var stdout, stderr strings.Builder
	code := run(t.Context(), []string{action}, folder, &screen{
		stdin: strings.NewReader(""), stdout: &stdout, stderr: &stderr,
	})
	if code != exitFailure {
		t.Errorf("%s ends with %d", action, code)
	}

	return stderr.String(), folder
}

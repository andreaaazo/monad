// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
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
	}
}

func TestADiskWritesOnTheTerminalOfThePCAsTextAlone(t *testing.T) {
	folder := t.TempDir()
	for name, said := range map[string]string{
		"lsblk": `{"blockdevices": [{"name": "vda", "type": "disk", "size": 2000000000,` +
			` "model": "small\\n\\u001b[2Jforged"}]}`,
		"udevadm": "DEVLINKS=/dev/disk/by-path/pci-0000:00:05.0",
	} {
		script := "#!/bin/sh\nprintf '%b\\n' '" + said + "'\n"
		//nolint:gosec // The test runs it.
		writeErr := os.WriteFile(filepath.Join(folder, name), []byte(script), 0o700)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}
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

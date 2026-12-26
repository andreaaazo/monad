// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

const host = "trial"

var errMute = errors.New("nothing is said, and nothing runs")

type mute struct {
	installation.Person
	installation.Programs
}

func (mute) Read(_ context.Context, _, _ string, _ ...string) ([]byte, error) {
	return nil, errMute
}

func (mute) Say(string) error { return errMute }

func TestRunExplainsHowToUseIt(t *testing.T) {
	t.Parallel()

	for arguments, want := range map[string]int{
		"--help":            exitSuccess,
		"":                  exitUsage,
		"install":           exitUsage,
		"erase trial":       exitUsage,
		"install trial now": exitUsage,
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

	repository := t.TempDir()
	folderErr := os.MkdirAll(repository+"/monados/hosts/"+host+"/key.pub/full", 0o700)
	if folderErr != nil {
		t.Fatal(folderErr)
	}
	image := &installation.Image{
		Installed: &installation.Installed{}, Repository: repository,
	}
	for action, first := range map[string]string{
		enrollAction:  "look at the disks: ",
		installAction: "forget the old key of the host: ",
		prepareAction: "read the machine: ",
	} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()

			started := installation.New(image, installation.Paths{
				System: fstest.MapFS{}, Target: t.TempDir(), Working: t.TempDir() + "/monad",
			}, mute{}, mute{}, slog.New(slog.DiscardHandler))
			failure := choose(started, action)(t.Context(), host)
			if failure == nil || !strings.HasPrefix(failure.Error(), first) {
				t.Errorf("%s fails with %v, want %q", action, failure, first)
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

	var stdout, stderr strings.Builder
	code := run(
		t.Context(), []string{installAction, host}, strings.NewReader(""), &stdout, &stderr,
	)
	if code != exitFailure || !strings.Contains(stderr.String(), imageFile) {
		t.Fatalf("run() = %d, %q", code, stderr.String())
	}
}

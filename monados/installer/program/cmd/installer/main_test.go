// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"strings"
	"testing"
)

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

func TestRunStopsOutsideTheISO(t *testing.T) {
	t.Parallel()

	var stdout, stderr strings.Builder
	code := run(
		t.Context(), []string{installAction, "trial"}, strings.NewReader(""), &stdout, &stderr,
	)
	if code != exitFailure || !strings.Contains(stderr.String(), imageFile) {
		t.Fatalf("run() = %d, %q", code, stderr.String())
	}
}

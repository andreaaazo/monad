// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each line is a way to type the command.
package main

import (
	"strings"
	"testing"
)

// TestTellsHowItIsTyped is each way to type it that takes no folder back.
func TestTellsHowItIsTyped(t *testing.T) {
	t.Setenv("MONAD_FOLDER_DOOR", `{ "account": "nobody", "port": 1 }`)
	for typed, want := range map[string]int{
		"--help": 0, "-h": 0, "": exitUsage, "--other": exitUsage, "a b c": exitUsage,
		"/var/empty/none": exitData, "/var/empty/none desk": exitData,
	} {
		var out strings.Builder
		if code := run(t.Context(), strings.Fields(typed), &out); code != want {
			t.Errorf("%q ends with %d, not %d", typed, code, want)
		}
		if helps := strings.HasPrefix(out.String(), "Usage: restore "); helps != (want == 0) {
			t.Errorf("%q says %q", typed, out.String())
		}
	}
}

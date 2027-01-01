// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each line is a way to type the command.
package main

import (
	"context"
	"errors"
	"io"
	"os"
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
		if code := run(t.Context(), strings.Fields(typed), os.Stdin, &out); code != want {
			t.Errorf("%q ends with %d, not %d", typed, code, want)
		}
		if helps := strings.HasPrefix(out.String(), "Usage: restore "); helps != (want == 0) {
			t.Errorf("%q says %q", typed, out.String())
		}
	}
}

// TestHearsOneLine is what the person types: a line that does not end is no word of theirs, and
// Ctrl+C is not waited for.
func TestHearsOneLine(t *testing.T) {
	t.Parallel()

	for given, want := range map[string]string{"no\nyes\n": "no\n", "no": "", "": ""} {
		if line, err := typed(t.Context(), strings.NewReader(given)); err != nil || line != want {
			t.Errorf("of %q it hears %q: %v", given, line, err)
		}
	}
	silent, _ := io.Pipe()
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if line, err := typed(stopped, silent); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped, it hears %q: %v", line, err)
	}
}

// TestAsksOnATerminalAlone is a pipe, where nobody types, and the device that answers nothing.
func TestAsksOnATerminalAlone(t *testing.T) {
	t.Parallel()

	reads, writes, err := os.Pipe()
	null, nullErr := os.Open(os.DevNull)
	if err = errors.Join(err, nullErr); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if failed := errors.Join(null.Close(), reads.Close(), writes.Close()); failed != nil {
			t.Error(failed)
		}
	})
	words := []string{"/the/stick", "the-device"}
	if settings(words, reads).Asks != nil {
		t.Error("it asks who types in a pipe")
	}
	given := settings(words, null)
	if given.Asks == nil || given.From != words[0] || given.Of != words[1] {
		t.Fatalf("on a terminal it is given %+v", given)
	}
	if answer, failed := given.Asks(t.Context(), "a question "); failed != nil || answer != "" {
		t.Errorf("of who types nothing it hears %q: %v", answer, failed)
	}
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Names and fixtures are the specification.
package notice_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

// TestATerminalPrintsOneLineForEachNotice and obeys nothing that a text holds.
func TestATerminalPrintsOneLineForEachNotice(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "notices.json")
	for want, notices := range map[string][]notice.Notice{
		"": nil,
		"It waits. Type: nh os switch\nPeople like Zoë wait: 100% \\n\n": {
			{Kind: notice.Waits, Text: "It waits. Type: nh os switch"},
			{Kind: "of a later version", Text: "People like Zoë wait: 100% \\n"},
		},
		"a?]0;b?c d e?f?g h\n": {{Text: "a\x1b]0;b\ac\rd\ne\u009bf\u202eg\th"}},
	} {
		if err := notice.Write(file, notices); err != nil {
			t.Fatal(err)
		}
		lines, err := os.ReadFile(filepath.Join(filepath.Dir(file), "notices.txt"))
		if err != nil || string(lines) != want {
			t.Errorf("a terminal prints %q, not %q: %v", lines, want, err)
		}
	}
}

// TestAShellTakesANameWhole is one that a device chose so that its owner types more than they
// read.
func TestAShellTakesANameWhole(t *testing.T) {
	t.Parallel()

	for word, quoted := range map[string]bool{
		"desk-1.a_b": false, "devices/desk.json": false, "a;id": true, "$(id) `id`": true,
		"": true, "it's": true, "a\nid": true,
	} {
		typed := notice.Typed(word)
		if (typed != word) != quoted {
			t.Errorf("%q is typed %s", word, typed)
		}
		//nolint:gosec // The words are of this test.
		read, err := exec.CommandContext(t.Context(), "sh", "-c", "printf %s "+typed).Output()
		if err != nil || string(read) != word {
			t.Errorf("a shell reads %q, not %q: %v", read, word, err)
		}
	}
}

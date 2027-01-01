// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Names and fixtures are the specification.
package notice_test

import (
	"os"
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

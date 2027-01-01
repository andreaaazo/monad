// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gocritic,maintidx // Names and fixtures are the specification.
package question_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/question"
)

const shown = `Two devices changed the same lines.

-zsh
+fish

  1) desk
  2) bed

Which one stays? Type 1 or 2, or only Enter to choose later: `

// TestTakesTheAnswer types each answer, a wrong one first, and none at all.
func TestTakesTheAnswer(t *testing.T) {
	t.Parallel()

	const again = "It is 1 or 2. Which one stays? Type 1 or 2, or only Enter to choose later: "

	for typed, want := range map[string]struct {
		says   string
		chosen int
	}{
		"":             {says: shown, chosen: 0},
		"\n":           {says: shown, chosen: 0},
		"1\n":          {says: shown, chosen: 1},
		" 2 \n":        {says: shown, chosen: 2},
		"2":            {says: shown, chosen: 2},
		"3\n0\nx\n1\n": {says: shown + again + again + again, chosen: 1},
	} {
		var said strings.Builder

		chosen, err := asked().Ask(t.Context(), strings.NewReader(typed), &said)
		if err != nil || chosen != want.chosen || said.String() != want.says {
			t.Errorf("%q gives %d, %v, and says %q", typed, chosen, err, said.String())
		}
	}
}

// TestHidesNothing is a version that would clear the terminal and turn a line around.
func TestHidesNothing(t *testing.T) {
	t.Parallel()

	var said strings.Builder

	one := asked()
	one.Difference = "-\x1b[2Ja\r\u202eb\tc\u00e8\n"
	if _, err := one.Ask(t.Context(), strings.NewReader(""), &said); err != nil {
		t.Fatal(err)
	}
	if want := "\n-\ufffd[2Ja\ufffd\ufffdb\tc\u00e8\n"; !strings.Contains(said.String(), want) {
		t.Errorf("the terminal gets %q", said.String())
	}
}

// TestStopsWhileItWaits is Ctrl+C with nothing typed.
func TestStopsWhileItWaits(t *testing.T) {
	t.Parallel()

	ctx, stop := context.WithCancel(t.Context())
	stop()

	silent, _ := io.Pipe()
	if _, err := asked().Ask(ctx, silent, io.Discard); !errors.Is(err, context.Canceled) {
		t.Errorf("it ends with %v", err)
	}
}

func asked() *question.Question {
	return &question.Question{
		Difference: "-zsh\n+fish\n",
		Versions:   [2]string{"desk", "bed"},
		What:       "Two devices changed the same lines.",
	}
}

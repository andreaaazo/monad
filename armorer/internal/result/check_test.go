// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package result

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestPieceWithoutAWordIsRefused takes each word away from each form of each piece, one at a time,
// and each of its parts whole: what is left is another form, or is refused.
func TestPieceWithoutAWordIsRefused(t *testing.T) {
	t.Parallel()

	reading := readingOfTwo(t)

	for _, medium := range []Medium{Cover, Image, Page, Sheet, Slide} {
		forms, err := reading.Pieces(medium)
		if err != nil {
			t.Fatal(err)
		}

		tried := slices.Clone(forms)
		for index := range forms {
			form := forms[index]
			tried = append(tried, withoutAWord(&form)...)
			tried = append(tried,
				Piece{Claim: form.Claim, Proof: form.Proof, Label: form.Label},
				Piece{Claim: form.Claim, Proof: form.Proof, Zero: form.Zero},
				Piece{Claim: form.Claim, Label: form.Label, Zero: form.Zero},
			)
		}

		for _, piece := range tried {
			checksAs(t, reading, medium, &piece)
		}
	}
}

// TestPieceWithOneLetterChangedIsRefused changes each letter of a form by itself, or takes it away,
// and cuts its rows elsewhere, of a claim with no comma and of one with it: a piece is one of the
// forms to the letter, or none.
func TestPieceWithOneLetterChangedIsRefused(t *testing.T) {
	t.Parallel()

	for _, reading := range []*Reading{readingOfTwo(t), readingBeside(t, 5291, 5290, 5300)} {
		for _, medium := range []Medium{Cover, Image, Page, Sheet, Slide} {
			forms, err := reading.Pieces(medium)
			if err != nil {
				t.Fatal(err)
			}

			for _, other := range append(nearly(&forms[0]), nearly(&forms[len(forms)-1])...) {
				checksAs(t, reading, medium, &other)
			}
		}
	}
}

// TestPieceOfOtherWordsSaysWhatItLeavesOut wants a refusal to help who wrote the piece: it names
// the words that are gone from the closest form.
func TestPieceOfOtherWordsSaysWhatItLeavesOut(t *testing.T) {
	t.Parallel()

	const taken = `m: result: a piece of other words: the slide has "896 MiB/s faster": write ` +
		`one of its forms to the letter, spaces too`

	reading := readingOfTwo(t)

	forms, err := reading.Pieces(Slide)
	if err != nil {
		t.Fatal(err)
	}

	for name, one := range map[string]struct{ from, into, says string }{
		"another reason": {
			"No run of disko", "The best by disko",
			taken + `; it leaves out "No", "run", "of"; it adds "The", "best", "by"`,
		},
		"a word more": {
			"No run", "And no doubt: No run", taken + `; it adds "And", "no", "doubt:"`,
		},
		"a space that breaks": {"1,291\u00a0MiB/s", "1,291 MiB/s", taken},
		"two values swapped": {
			"1,291\u00a0MiB/s, not 395", "395\u00a0MiB/s, not 1,291",
			taken + `; it leaves out "1,291", "395."; it adds "395", "1,291."`,
		},
	} {
		piece := forms[0]
		piece.Proof = []string{strings.Replace(piece.Proof[0], one.from, one.into, 1)}

		err = reading.Check(Slide, &piece)
		if !errors.Is(err, ErrPiece) || err.Error() != one.says {
			t.Errorf("%s:\n got %v\nwant %s", name, err, one.says)
		}
	}
}

// TestPieceIsReadAgainstItsClosestForm takes the last word of each form of a cover away: what
// refuses it names that word alone, and none of the longer forms.
func TestPieceIsReadAgainstItsClosestForm(t *testing.T) {
	t.Parallel()

	reading := readingOfTwo(t)

	forms, err := reading.Pieces(Cover)
	if err != nil {
		t.Fatal(err)
	}

	for _, piece := range forms {
		rows := slices.Clone(piece.Label)
		last := rows[len(rows)-1]
		word := last[strings.LastIndex(last, " ")+1:]
		rows[len(rows)-1] = strings.TrimSuffix(last, word)
		piece.Label = rows

		err = reading.Check(Cover, &piece)
		if err == nil || !strings.HasSuffix(err.Error(), "leaves out "+strconv.Quote(word)) {
			t.Errorf("%q with no %s: %v", rows, word, err)
		}
	}
}

// TestPieceWithAnotherWordIsReadAgainstItsForm changes the statistic of the fullest cover: the next
// form leaves nothing out of it, but holds less of what it says.
func TestPieceWithAnotherWordIsReadAgainstItsForm(t *testing.T) {
	t.Parallel()

	reading := readingOfTwo(t)

	forms, err := reading.Pieces(Cover)
	if err != nil {
		t.Fatal(err)
	}

	piece := forms[0]
	piece.Label = []string{strings.Replace(piece.Label[0], "Median", "Mean", 1)}

	err = reading.Check(Cover, &piece)
	if err == nil || !strings.HasSuffix(err.Error(), `leaves out "Median"; it adds "Mean"`) {
		t.Errorf("%q: %v", piece.Label, err)
	}
}

// TestPieceOfWhatHasNoneIsRefused gives the refusal of the result, and not that of the words.
func TestPieceOfWhatHasNoneIsRefused(t *testing.T) {
	t.Parallel()

	reading := readingOfTwo(t)
	reading.Result.Words = nil

	if err := reading.Check(Slide, new(Piece)); !errors.Is(err, ErrUnworded) {
		t.Errorf("no words: %v", err)
	}

	if err := reading.Check("poster", new(Piece)); !errors.Is(err, ErrMedium) {
		t.Errorf("no medium: %v", err)
	}
}

// TestEachWordThatDeniesHasItsWayOut wants no way out that is false of its word: "without" says
// nothing of what hardly happens.
func TestEachWordThatDeniesHasItsWayOut(t *testing.T) {
	t.Parallel()

	for way, words := range map[string]string{
		"": "hardly, nearly, almost, half, thrice, a third, per cent, pct, instead of, " +
			"rather than",
		"singular": "times, ten-times",
		"scaffold": "twofold, Scaffold",
		"builds":   "fail to, fails to, FAILED to, stop being, stops being, stopped being",
		"a cache": "no, Not, never, nor, none, neither, nobody, nothing, nowhere, cannot, isn't, " +
			"don\u2019t",
	} {
		for word := range strings.SplitSeq(words, ", ") {
			said := reworded(word, "a cache")
			if !strings.Contains(said, way) || way == "" && said != "" {
				t.Errorf("%s: %q, want %q", word, said, way)
			}
		}
	}
}

func readingOfTwo(t *testing.T) *Reading {
	t.Helper()

	return readingBeside(t, 1291, 1290, 1300)
}

// ReadingBeside reads two things, of which the second has the runs given.
func readingBeside(t *testing.T, runs ...any) *Reading {
	t.Helper()

	held := row{Of: "read, two conditions", More: members{"things": []any{
		members{"name": "disko default", "short": "disko", "runs": []any{395.1, 394.6, 396}},
		members{"name": "monados", "runs": runs},
	}}}

	return judged(t, held.content(t, basesOf(t)))
}

// Nearly gives a piece with each letter changed and then taken away, one at a time, and with two
// rows made one.
func nearly(piece *Piece) []Piece {
	pieces := make([]Piece, 0)

	for place, rows := range [][]string{{piece.Claim}, piece.Proof, piece.Label, piece.Zero} {
		for _, near := range nearlyRows(rows) {
			parts := [][]string{{piece.Claim}, piece.Proof, piece.Label, piece.Zero}
			parts[place] = near
			pieces = append(pieces, Piece{
				Claim: parts[0][0], Proof: parts[1], Label: parts[2], Zero: parts[3],
			})
		}
	}

	return pieces
}

func nearlyRows(rows []string) [][]string {
	all := make([][]string, 0)

	if len(rows) > 1 {
		all = append(all, slices.Concat([]string{rows[0] + " " + rows[1]}, rows[2:]))
	}

	for index, row := range rows {
		for letter, old := range row {
			for _, put := range []string{another(old), ""} {
				changed := slices.Clone(rows)
				changed[index] = row[:letter] + put + row[letter+len(string(old)):]
				all = append(all, changed)
			}
		}
	}

	return all
}

// Another gives a letter in its other case, a sign for the other, or an x.
func another(old rune) string {
	switch text := string(old); {
	case strings.ToUpper(text) != text:
		return strings.ToUpper(text)
	case strings.ToLower(text) != text:
		return strings.ToLower(text)
	case text == plus:
		return minus
	case text == minus:
		return plus
	default:
		return "x"
	}
}

// ChecksAs wants a piece to be taken when it is one of the forms, as they are printed, and to be
// refused else.
func checksAs(t *testing.T, reading *Reading, medium Medium, piece *Piece) {
	t.Helper()

	forms, err := reading.Pieces(medium)
	if err != nil {
		t.Fatal(err)
	}

	isForm := slices.ContainsFunc(forms, func(form Piece) bool {
		return fmt.Sprintf("%q", form) == fmt.Sprintf("%q", *piece)
	})

	err = reading.Check(medium, piece)
	if isForm != (err == nil) || !isForm && !errors.Is(err, ErrPiece) {
		t.Errorf("%s: %+v: %v", medium, *piece, err)
	}
}

// WithoutAWord gives a piece as many times as it has words, each time with one less.
func withoutAWord(piece *Piece) []Piece {
	all := make([]Piece, 0)

	for place, next := 0, 1; place < next; place++ {
		next = 0
		cut := func(text string) string {
			words := strings.Split(text, " ")
			kept := slices.DeleteFunc(words, func(string) bool {
				next++

				return next == place+1
			})

			return strings.Join(kept, " ")
		}
		each := func(texts []string) []string {
			left := make([]string, 0, len(texts))
			for _, text := range texts {
				left = append(left, cut(text))
			}

			return left
		}

		all = append(all, Piece{
			Claim: cut(piece.Claim), Proof: each(piece.Proof), Label: each(piece.Label),
			Zero: each(piece.Zero),
		})
	}

	return all
}

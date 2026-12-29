// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and literals are the specification.
package results

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

type (
	// PageOfTexts is the page that a person reads the words of the register on: the cells of each
	// row, by its measure, by the long form of its condition, and by the column of its system.
	pageOfTexts struct {
		phrases, conditions, names map[string][]string
	}

	// SaidText is a condition or a name of the page, as a cover says it and as a page does.
	saidText struct {
		key, onCover, onPage string
	}
)

func TestTextsAreThoseThatACanvasSays(t *testing.T) {
	t.Parallel()

	page, canvases := readTexts(t), 0
	unsaid := keysOf(page.phrases, page.conditions, page.names)

	for _, one := range publishedResults(t) {
		reading := readingOf(t, encoded(t, one.whole))
		cover, slide := spokenOn(reading, result.Cover), spokenOn(reading, result.Slide)

		if cover+slide == "" {
			continue
		}

		canvases++

		for _, text := range page.saidOf(reading.Result, reading.Result.Words.When) {
			delete(unsaid, text.key)
			wants(t, cover, text.onCover)
		}

		delete(unsaid, one.measure)
		wants(t, slide, page.ofSlide(one.measure, slide)...)
	}

	if canvases != 126 {
		t.Errorf("%d canvases, want 126", canvases)
	}

	got, want := slices.Sorted(maps.Keys(unsaid)), []string{
		"`fast`", "`saving`", "with a simulated sound card", "with a swap disk",
		"with simulated radios", "with the memory still free", "without a swap disk",
	}
	if !slices.Equal(got, want) {
		t.Errorf("no canvas says %q, want %q", got, want)
	}
}

// TestTextsAreThoseThatAPageSays asks each name of two systems alone: of three, a page may leave
// one out.
func TestTextsAreThoseThatAPageSays(t *testing.T) {
	t.Parallel()

	texts, pages := readTexts(t), 0

	for _, one := range publishedResults(t) {
		reading := readingOf(t, encoded(t, one.whole))
		page := spokenOn(reading, result.Page)

		if page == "" || len(reading.Result.Things) > 2 {
			continue
		}

		pages++

		for _, text := range texts.saidOf(reading.Result, nil) {
			wants(t, page, text.onPage)
		}
	}

	if pages != 39 {
		t.Errorf("%d pages, want 39", pages)
	}
}

// Wants asks a piece for one of some texts, in small letters or in capitals.
func wants(t *testing.T, piece string, texts ...string) {
	t.Helper()

	if !slices.ContainsFunc(texts, func(text string) bool {
		return strings.Contains(strings.ToLower(piece), strings.ToLower(text))
	}) {
		t.Errorf("none of %q in %q", texts, piece)
	}
}

func keysOf(tables ...map[string][]string) map[string]bool {
	keys := make(map[string]bool)

	for _, rows := range tables {
		for key := range rows {
			keys[key] = true
		}
	}

	return keys
}

func readTexts(t *testing.T) *pageOfTexts {
	t.Helper()

	tables := strings.Split(string(readFile(t, "generated/texts.md")), " --- |\n")
	if len(tables) != len([]string{"opening", "phrases", "conditions", "names"}) {
		t.Fatalf("%d tables", len(tables)-1)
	}

	return &pageOfTexts{
		phrases: rowsOf(
			tables[1],
			0,
		),
		conditions: rowsOf(tables[2], 1),
		names:      rowsOf(tables[3], 2),
	}
}

func rowsOf(table string, key int) map[string][]string {
	rows := make(map[string][]string)

	for row := range strings.Lines(table) {
		if row == "\n" {
			break
		}

		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(row, "| "), " |\n"), " | ")
		rows[cells[key]] = cells
	}

	return rows
}

// SpokenOn gives the first form of a canvas in one line, or nothing where it has none.
func spokenOn(reading *result.Reading, medium result.Medium) string {
	pieces, err := reading.Pieces(medium)
	if err != nil {
		return ""
	}

	words := slices.Concat([]string{pieces[0].Claim}, pieces[0].Proof, pieces[0].Label)

	return strings.ReplaceAll(strings.Join(words, " "), "\u00a0", " ")
}

// OfSlide gives the phrases that the page has of a measure, for a lower value and for a higher one,
// each after what the page has before it, where the slide says that no difference holds.
func (page *pageOfTexts) ofSlide(measure, slide string) []string {
	cells := page.phrases[measure]
	if len(cells) == 0 {
		return nil
	}

	lower, higher, before := cells[1], cells[2], ""
	if strings.HasPrefix(slide, "Not clear ") {
		before = strings.TrimPrefix(strings.TrimSuffix(cells[3], lower), "not clear ")
	}

	return []string{before + lower + " with ", before + higher + " with "}
}

// SaidOf gives what the page has of the conditions of a result, with those of its words, and of the
// names of its systems.
func (page *pageOfTexts) saidOf(whole *result.Result, when *result.Forms) []saidText {
	limits := whole.Conditions
	if when != nil {
		limits = append(slices.Clone(limits), *when)
	}

	said := make([]saidText, 0, len(limits)+len(whole.Things))

	for _, limit := range limits {
		cells := cellsOf(page.conditions, limit.Long)
		said = append(said, saidText{key: limit.Long, onCover: cells[0], onPage: cells[1]})
	}

	for index := range whole.Things {
		name := whole.Things[index].Name
		if whole.Things[index].Code {
			name = "`" + name + "`"
		}

		cells := cellsOf(page.names, name)
		said = append(said, saidText{
			key: name, onCover: cells[0] + ": ", onPage: " with " + cells[1],
		})
	}

	return said
}

func cellsOf(rows map[string][]string, key string) []string {
	cells := rows[key]
	if len(cells) == 0 {
		return []string{"a row of the page for " + key, "a row of the page for " + key}
	}

	return cells
}

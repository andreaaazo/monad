// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // The words of the page are the specification.
package tokens

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	betweenParagraphs = 2.5
	singleOfInter     = 1.21
	singleOfLiterata  = 1.485
	spacePage         = "docs/space.md"
)

func TestThePageOfSpaceCountsEachDistanceInLines(t *testing.T) {
	t.Parallel()

	page := strings.Join(strings.Fields(readPage(t, spacePage)), " ")
	said := regexp.MustCompile(
		"(half a|the half|one|two|four) lines?\\b[^`:.]*`(space\\.[a-z-]+)`",
	).FindAllStringSubmatch(page, -1)
	counts := map[string]float64{"half a": 0.5, "the half": 0.5, "one": 1, "two": 2, "four": 4}
	got := make(map[string]bool)

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)

		for _, pair := range said {
			got[pair[2]] = true

			lines := lengths[pair[2]].Value / lengths["space.next"].Value
			if lines != counts[pair[1]] {
				t.Errorf("%s gives %s %s lines, in %+v it has %v",
					spacePage, pair[2], pair[1], shown, lines)
			}
		}
	}

	want := []string{"space.group", "space.next", "space.part", "space.within"}
	if names := slices.Sorted(maps.Keys(got)); !slices.Equal(names, want) {
		t.Errorf("%s counts the lines of %q, want %q", spacePage, names, want)
	}
}

func TestThePageOfSpaceSaysWhatTheSeamIs(t *testing.T) {
	t.Parallel()

	page := strings.Join(strings.Fields(readPage(t, spacePage)), " ")
	got := attributesIn(page, "the seam, the half line between a claim and its proof, `([^`]+)`")

	want := tokensThatSay(t, "the two sides of the seam")
	if len(want) != 1 || !slices.Equal(got, want) {
		t.Errorf("%s says that the seam is %q, the tokens %q", spacePage, got, want)
	}
}

func TestWhatIsReadStartsAfterTheSeam(t *testing.T) {
	t.Parallel()

	const place = "starts after the seam"

	page := strings.Join(strings.Fields(readPage(t, spacePage)), " ")
	if got := tokensThatSay(t, place); !strings.Contains(page, place) ||
		!slices.Equal(got, []string{"page.measure"}) {
		t.Errorf("%s and %q say what %s, want page.measure too", spacePage, got, place)
	}
}

func TestThePageOfSpaceNamesTheLeastAndTheMostDistance(t *testing.T) {
	t.Parallel()

	got := namesInOrder(
		itemOf(t, readPage(t, spacePage), "**The gap says what belongs together,**"),
	)
	lengths := lengthsOf(t, view{"light", "evidence", "wide", "full"})
	distances := make([]string, 0)

	for path := range lengths {
		if strings.HasPrefix(path, "space.") && path != "space.read-row" {
			distances = append(distances, path)
		}
	}

	slices.SortFunc(distances, func(one, other string) int {
		return cmp.Compare(lengths[one].Value, lengths[other].Value)
	})

	if want := []string{distances[0], distances[len(distances)-1]}; !slices.Equal(got, want) {
		t.Errorf("%s goes from %q, want %q", spacePage, got, want)
	}
}

func TestThePageOfSpacePartsTwoTextsAsTheirFacesAsk(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, spacePage), "**Two texts of one kind,")
	wantWords(t, item, "one line apart in Inter, ")
	wantWords(t, item, " On a cover it is two lines in Inter too.")
	wantWords(t, item, "The paragraphs of a quote, in Literata, stand two lines apart, ")

	for _, shown := range views() {
		inter := 1.0
		if shown.medium == "cover" {
			inter = 2
		}

		for path, want := range map[string]float64{
			"type.body": inter, "type.proof": inter, "type.voice": 2,
		} {
			if got := linesBetween(t, shown, path); got != want {
				t.Errorf("two texts in %s ask %v lines in %+v, want %v", path, got, shown, want)
			}
		}
	}
}

func TestOnlyAQuoteInLiterataHasMoreThanOneParagraph(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"space.group": " Also two paragraphs of a quote in Literata, whose letters ask more.",
		"space.part": " Also a title over a quote of several paragraphs in Literata, which stand " +
			"two lines apart.",
		"type.voice": "The author in person, in one paragraph: a quote, a thesis, an opening, a " +
			"judgement. A quote alone may have more than one.",
	}

	for _, shown := range views() {
		got := make(map[string]string)

		for _, token := range resolve(t, shown.input()) {
			said := token.Description
			isVoice := token.Path == "type.voice" || strings.Contains(said, "Literata")

			if isVoice && strings.Contains(said, "paragraph") {
				got[token.Path] = said
			}
		}

		if !maps.EqualFunc(got, want, strings.HasSuffix) {
			t.Errorf("%+v says of its paragraphs\n%q\nwant at the end\n%q", shown, got, want)
		}
	}
}

func TestThePageOfSpacePartsTheGroupsOfALabelAsTheCopiesDo(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, spacePage), "**The groups of a label")
	names := namesInOrder(item)

	want := []string{"space.next", "space.next", "space.within"}
	got := make([]string, 0, len(want))

	for _, medium := range []string{"slide", "sheet", "cover"} {
		gaps := regexp.MustCompile(`\n +gap: var\(--(space)-([a-z-]+)\);`).
			FindAllStringSubmatch(readPage(t, "docs/"+medium+".html"), -1)
		if len(gaps) != 1 {
			t.Fatalf("docs/%s.html has %d gaps, want the one of its label", medium, len(gaps))
		}

		got = append(got, gaps[0][1]+"."+gaps[0][2])
	}

	if !slices.Equal(got, want) || !slices.Equal(names, slices.Compact(slices.Clone(got))) {
		t.Errorf("%s parts the groups of a label by %q, the copies by %q", spacePage, names, got)
	}

	wantWords(t, item, "on a slide and a sheet, `space.next`, and half a line on a cover, ")
}

func TestThePageOfSpaceGivesEachResultOfASheetTheSpaceOfItsCopy(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, spacePage), "**A title stands two lines over its results,")
	wantWords(t, item, " and four lines over a quote of several paragraphs, ")
	wantWords(t, item, " On a sheet each result has four lines over it.")

	const rule = "margin-top: var(--space-part);"
	if !strings.Contains(readPage(t, "docs/sheet.html"), rule) {
		t.Errorf("docs/sheet.html does not set %q over a result", rule)
	}
}

func TestThePageOfSpaceNamesTheEdgesFromTheThinnest(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, spacePage), "**The thickness of its line says what happens,**")
	wantWords(t, item, "one pixel more each time: ")

	got := make(map[string]float64)
	for index, path := range namesInOrder(item) {
		got[path] = float64(index + 1)
	}

	for _, shown := range views() {
		if want := thicknesses(t, shown); !maps.Equal(got, want) {
			t.Errorf("%s gives the edges %v px, %+v has %v", spacePage, got, shown, want)
		}
	}
}

func TestThePageOfSpaceTakesEachNameByItsUse(t *testing.T) {
	t.Parallel()

	wantNamesByUse(t, spacePage, map[string][]string{
		"**Space parts two groups,": {"^A control or a row at rest", "^A line that parts"},
		"**What is chosen has the ground": {
			"what is chosen, and the plate", "the name of what is chosen",
			"^The one that is current",
		},
		"**Fill one button in": {
			"^The fill of the primary action, the accent", "^Only inside a confirmation",
			"^Where to look now",
		},
		"**The pointer changes the ink": {
			"^A control or a row at rest", "^Labels on an ink fill",
		},
		"**The ring of the focus stands": {"^The focus indicator", "^The ground left between"},
		"**What does not answer is dashed,": {
			"^What does not answer", "^The edge of what does not answer", "^Disabled labels",
		},
		"**One layer is in front,": {"^Where to look now", "^A control or a row at rest"},
		"**A dialog is a question": {"^Over the page behind a dialog", "^The reading surface"},
	})
}

func TestThePageOfColorTakesEachEdgeByItsUse(t *testing.T) {
	t.Parallel()

	wantNamesByUse(t, "docs/colour.md", map[string][]string{
		"**A line that parts takes": {
			"^A line that parts", "^The edge of what can be pressed", "^What does not answer",
			"^The edge of what does not answer", "^The edge of the layer that answers",
		},
	})
}

func TestThePageOfSpaceGivesEachTaskItsColumns(t *testing.T) {
	t.Parallel()

	want := [][]string{
		slices.Concat(
			tokensThatSay(t, "^The most the column of claims"),
			tokensThatSay(t, "^Half a line"),
		),
		slices.Concat(
			tokensThatSay(t, "^The width of the column of names"),
			tokensThatSay(t, "^Half a line"),
		),
		{},
	}

	rows := rowsOf(t, spacePage, "## What stands where")
	if len(rows) != len(want) {
		t.Fatalf("%s has %d tasks, want %d", spacePage, len(rows), len(want))
	}

	for index, task := range []string{"to prove", "to read", "to work"} {
		got := namesInOrder(rows[index][1])
		if !strings.HasPrefix(rows[index][0], task) || !slices.Equal(got, want[index]) {
			t.Errorf("%s gives %q the columns %q, want %q for %q",
				spacePage, rows[index][0], got, want[index], task)
		}
	}
}

func TestThePageOfSpaceGivesTheHeightOfARow(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, spacePage), "**There is one density,")

	for _, medium := range []string{"wide", "narrow"} {
		shown := view{"light", "evidence", medium, "full"}
		lengths, data := lengthsOf(t, shown), stylesOf(t, shown)["type.data"]

		wantWords(
			t,
			item,
			fmt.Sprintf(
				"is at least %.0f px high, `target.least`. One that is only read is %.0f px: "+
					"a line of `type.data`, with `space.read-row` above and under it.",
				pixels(lengths["target.least"]),
				data.line+2*pixels(lengths["space.read-row"]),
			),
		)
	}
}

func wantNamesByUse(t *testing.T, page string, items map[string][]string) {
	t.Helper()

	for start, uses := range items {
		want := make([]string, 0, len(uses))
		for _, use := range uses {
			for _, path := range tokensThatSay(t, use) {
				want = append(want, roleName(path))
			}
		}

		if got := namesInOrder(itemOf(t, readPage(t, page), start)); !slices.Equal(got, want) {
			t.Errorf("%s names %q in the item %q, want %q", page, got, start, want)
		}
	}
}

func linesBetween(t *testing.T, shown view, path string) float64 {
	t.Helper()

	style, single := stylesOf(t, shown)[path], singleOfInter
	if path == "type.voice" {
		single = singleOfLiterata
	}

	line := pixels(lengthsOf(t, shown)["space.next"])

	return math.Ceil((betweenParagraphs*single*style.size - style.line) / line)
}

func thicknesses(t *testing.T, shown view) map[string]float64 {
	t.Helper()

	edges := make(map[string]float64)

	for path, length := range lengthsOf(t, shown) {
		if strings.HasPrefix(path, "edge.") && path != "edge.focus-gap" {
			edges[path] = length.Value
		}
	}

	return edges
}

func wantWords(t *testing.T, item, words string) {
	t.Helper()

	if !strings.Contains(item, words) {
		t.Errorf("%s does not say %q", spacePage, words)
	}
}

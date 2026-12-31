// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // The words of the page are the specification.
package tokens

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	leastBold  = 500
	leastPoint = 12
	leastShort = 16
	typePage   = "docs/type.md"
)

func TestThePageOfTypeGivesEachStyleToItsFace(t *testing.T) {
	t.Parallel()

	got, want := make(map[string][]string), make(map[string][]string)
	for _, row := range rowsOf(t, typePage, "## Take a style, never a size") {
		got[row[0]] = namedStyles(row[2])
	}

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			style, isStyle := token.Value.(dtcg.Typography)
			if isStyle && !slices.Contains(want[style.FontFamily[0]], token.Path) {
				want[style.FontFamily[0]] = append(want[style.FontFamily[0]], token.Path)
			}
		}
	}

	for _, styles := range want {
		slices.Sort(styles)
	}

	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("%s gives the faces the styles %q, the tokens %q", typePage, got, want)
	}
}

func TestThePageOfTypeGivesANameTheStyleOfItsPlace(t *testing.T) {
	t.Parallel()

	want := [][]string{
		{"page", "type.title", "page"},
		{"idea", "type.nameplate", "idea"},
		{"row", "type.heading", "row"},
		{"control", "type.label", "control"},
		{"chosen", "type.strong", "chosen"},
		{"running text", "type.strong", "running text"},
		{"drawing", "type.data", "Figures to compare"},
		{"machine", "type.code", "machine"},
	}
	styles := stylesOf(t, view{"light", "evidence", "wide", "full"})

	rows := rowsOf(t, typePage, "## Which style a name takes")
	if len(rows) != len(want) {
		t.Fatalf("%s has %d places for a name, want %d", typePage, len(rows), len(want))
	}

	for index, row := range rows {
		word, path, says := want[index][0], want[index][1], want[index][2]
		if row[1] != "`"+path+"`" || !strings.Contains(row[0], word) {
			t.Errorf("%s gives a name %q %s, want %s for %q", typePage, row[0], row[1], path, word)
		}

		if !strings.Contains(styles[path].words, says) {
			t.Errorf("%s is no more for %q: %q", path, says, styles[path].words)
		}
	}
}

func TestTheLastClaimHasNoMostLinesWhereverItIsSaid(t *testing.T) {
	t.Parallel()

	want := []string{"type.claim.4", "window.seam"}
	if got := tokensThatSay(t, "(three|four) lines or more"); !slices.Equal(got, want) {
		t.Errorf("%q leave the lines of a claim open, want %q", got, want)
	}
}

func TestThePageOfTypeChoosesAClaimByTheLinesOfItsProof(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, typePage), "**The proof chooses the claim.**")
	got := make(map[string]string)

	form := regexp.MustCompile(`(two|three|four)(?: take|( or more))? .(type\.claim\.\d)`)
	for _, said := range form.FindAllStringSubmatch(item, -1) {
		got[said[3]] += said[1] + said[2]
	}

	for _, shown := range views() {
		want := make(map[string]string)

		for path, style := range stylesOf(t, shown) {
			said := regexp.MustCompile(`proof of (\w+) lines( or more)?`).
				FindStringSubmatch(style.words)
			if len(said) > 0 {
				want[path] = said[1] + said[2]
			}
		}

		if len(want) != len(claimLines()) || !maps.Equal(got, want) {
			t.Errorf("%s gives the claims the lines %q, their styles in %+v %q",
				typePage, got, shown, want)
		}
	}
}

func TestThePageOfTypeNamesEachOtherInkOfAStyle(t *testing.T) {
	t.Parallel()

	got := make(map[string][]string)

	for _, row := range rowsOf(t, typePage, "## The ink of a style") {
		inks := regexp.MustCompile(`color(?:\.[a-z0-9]+)+`).FindAllString(row[1], -1)
		slices.Sort(inks)

		for _, path := range namedStyles(row[0]) {
			got[path] = append(got[path], inks...)
		}
	}

	for path := range stylesOf(t, view{"light", "evidence", "cover", "full"}) {
		if want := otherInks(path); !slices.Equal(got[path], want) {
			t.Errorf("%s gives %s the inks %q, the test tries %q", typePage, path, got[path], want)
		}
	}
}

func TestThePageOfTypeNamesTheTwoHeavierTexts(t *testing.T) {
	t.Parallel()

	styles := stylesOf(t, view{"light", "evidence", "wide", "full"})
	bold, want := styles["type.strong"].weight, []string{"type.data"}

	for path, style := range styles {
		if style.weight >= bold {
			want = append(want, path)
		}
	}

	item := itemOf(t, readPage(t, typePage), "**Make a thing stand out by its size")
	if got := namesInQuotes(item); !slices.Equal(got, want) ||
		!strings.Contains(item, fmt.Sprintf(" A weight of %d is for two texts alone: ", bold)) {
		t.Errorf("%s gives a heavier weight to %q, want %d for %q", typePage, got, bold, want)
	}
}

func TestThePageOfTypeNamesTheInksOfASizeAndOfAGround(t *testing.T) {
	t.Parallel()

	page := readPage(t, typePage)
	judged := itemOf(t, page, "**Judge a size as its reader sees it:**")

	want := inksThatSay(t, fmt.Sprintf("(than|to) %d px", largeOver))
	if got := namesInQuotes(judged); !slices.Equal(got, want) {
		t.Errorf("%s says %d px of %q, want %q", typePage, largeOver, got, want)
	}

	reverse, hint := inksThatSay(t, "highlighted text"), inksThatSay(t, "an empty field")

	words := fmt.Sprintf(" a highlight, %#q, and an empty field, for its hint, %#q. ",
		strings.Join(reverse, ", "), strings.Join(hint, ", "))
	if !strings.Contains(strings.Join(strings.Fields(page), " "), words) {
		t.Errorf("%s does not say %q", typePage, words)
	}
}

func TestThePageOfTypeSaysWhereAClaimHasAStyleOfItsOwn(t *testing.T) {
	t.Parallel()

	only := make(map[string][]string)

	for _, shown := range views() {
		for path := range stylesOf(t, shown) {
			if !slices.Contains(only[path], shown.medium) {
				only[path] = append(only[path], shown.medium)
			}
		}
	}

	item := itemOf(t, readPage(t, typePage), "**The proof chooses the claim.**")

	for path, media := range only {
		words := fmt.Sprintf(" on a %s alone it has a style of its own, %#q.", media[0], path)
		if alone := len(media) == 1; strings.Contains(item, words) != alone {
			t.Errorf("%s stands in %q, and %s says so: %v", path, media, typePage, !alone)
		}
	}

	if words := "Count its lines, in `type.proof`, "; !strings.Contains(item, words) {
		t.Errorf("%s does not say %q", typePage, words)
	}
}

func TestThePageOfTypeGivesTheLimitsThatTheStylesKeep(t *testing.T) {
	t.Parallel()

	page := strings.Join(strings.Fields(readPage(t, typePage)), " ")

	for _, words := range []string{
		fmt.Sprintf("in a window of %d px, ", slideWindow),
		fmt.Sprintf(", on a phone %d px wide. The %d px in the words of ", phone, largeOver),
		fmt.Sprintf("**All that is read has %d px or more,** ", leastSeen),
		fmt.Sprintf("; and %d pt or more on a sheet of A4, ", leastPoint),
		fmt.Sprintf(" may have %d px, at weight %d or more. ", leastShort, leastBold),
		"**A line of running text has 80 characters at most,** and 45 to 75 are the aim. ",
		fmt.Sprintf("**From three lines on, the line height is %v or more,** but on a cover. ",
			leastLine),
		fmt.Sprintf(" is at most %d rem wide, so that it has two at least. ", stackedProof),
	} {
		if !strings.Contains(page, words) {
			t.Errorf("%s does not say %q", typePage, words)
		}
	}

	if leastPoint*rootSize*6 != leastOnPaper*72 {
		t.Errorf("%d pt are not the %d px of a sheet", leastPoint, leastOnPaper)
	}
}

func TestThePageOfTypeSaysHowSmallACanvasIsSeen(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, typePage), "**Judge a size as its reader sees it:**")
	parts := map[string]float64{"a third": 1.0 / 3, "two thirds": 2.0 / 3}

	for name, window := range map[string]float64{"slide": slideWindow, "cover": phone} {
		lengths := lengthsOf(t, view{"light", "evidence", name, "full"})
		seen := window / pixels(lengths["layout.canvas.width"])

		said := regexp.MustCompile(fmt.Sprintf("a %s at (a third|two thirds)", name)).
			FindStringSubmatch(item)
		if len(said) == 0 || math.Abs(parts[said[1]]-seen) > 0.01 {
			t.Errorf("%s has a %s seen at %q, want %.3f", typePage, name, said, seen)
		}
	}
}

func inksThatSay(t *testing.T, form string) []string {
	t.Helper()

	return slices.DeleteFunc(tokensThatSay(t, form), func(path string) bool {
		return !strings.HasPrefix(path, "color.text.")
	})
}

func namedStyles(words string) []string {
	named := regexp.MustCompile(`type(?:\.[a-z0-9]+)+`).FindAllString(words, -1)
	slices.Sort(named)

	return named
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/result"
)

func TestTheRowsOfACoverAreAsManyAsItsPageAllows(t *testing.T) {
	t.Parallel()

	pieces, err := measured(t, upload).Pieces(result.Cover)
	if err != nil {
		t.Fatal(err)
	}

	most := 0
	for _, piece := range pieces {
		most = max(most, len(piece.Proof)+len(piece.Label))
	}

	want := fmt.Sprintf("**The label has %s rows at most,**",
		[]string{"no", "one", "two", "three", "four"}[most])
	if !strings.Contains(inOneLine(t, "cover.md"), want) {
		t.Errorf("cover.md does not say that %s", want)
	}

	rows := *evaluateOn[[][2]int](t, "cover.html", `
		return all(".label > p").map((row) => {
			const range = document.createRange();
			const line = parseFloat(getComputedStyle(row).lineHeight);
			range.selectNodeContents(row);
			return [row.innerText.split("\n").length,
				Math.round(range.getBoundingClientRect().height / line)];
		});`)
	if want := [][2]int{{3, 3}, {1, 1}, {1, 1}, {1, 1}}; !slices.Equal(rows, want) {
		t.Errorf("cover.html writes and draws the rows %v, want %v", rows, want)
	}
}

func TestACoverSaysTheAddressThatItsStudyStartsWith(t *testing.T) {
	t.Parallel()

	content := read(t, "cover.html")

	signed := regexp.MustCompile(`<p>(github\.com/[a-z/]+)</p>\s+<p>Monad</p>`).
		FindStringSubmatch(content)
	if len(signed) == 0 {
		t.Fatal("cover.html has no address over its name")
	}

	if address := addressOf(t); !strings.HasPrefix(address, "https://"+signed[1]+"/monad/") {
		t.Errorf("cover.html gives the address %s, which does not start %s", signed[1], address)
	}
}

func TestThePageOfACoverGivesTheClaimsOfTheReader(t *testing.T) {
	t.Parallel()

	page := inOneLine(t, "cover.md")

	said := regexp.MustCompile(`its sign,\*\* "([^"]+)" or "([^"]+)"`).FindStringSubmatch(page)
	wide := regexp.MustCompile(`wider than its column, as "([^"]+)"`).FindStringSubmatch(page)

	if len(said) == 0 || len(wide) == 0 {
		t.Fatal("cover.md gives no claim that a cover has, or none that it has no room for")
	}

	for index, lowest := range []string{"151", "90"} {
		pieces, err := judge(t, withRuns(t, lowest, "298")).Pieces(result.Cover)
		if err != nil || pieces[0].Claim != said[index+1] {
			t.Errorf("cover.md gives the claim %q, the reader %q: %v", said[index+1], pieces, err)
		}
	}

	widths := *evaluateOn[[]float64](t, "cover.html", fmt.Sprintf(`
		return [%q, %q, %q].map((claim) => {
			const range = document.createRange(), part = all("h1")[0];
			part.textContent = claim;
			range.selectNodeContents(part);
			return range.getBoundingClientRect().right - box(all(".zero")[0]).left;
		});`, said[1], said[2], wide[1]))
	if room := lengthsOn(t, result.Cover)["layout.claim"]; max(widths[0], widths[1]) > room ||
		widths[2] <= room {
		t.Errorf(
			"the claims of cover.md are %.0f px wide, want the last alone past %v",
			widths,
			room,
		)
	}
}

func TestACoverHasTheTitleAndTheSizeThatItsPageGives(t *testing.T) {
	t.Parallel()

	title := "<title>" + measured(t, upload).Title() + "</title>"
	if !strings.Contains(read(t, "cover.html"), title) {
		t.Errorf("cover.html has not the title of its result, %s", title)
	}

	lengths := lengthsOn(t, result.Cover)

	image := fmt.Sprintf("as an image** of %v × %v",
		lengths["layout.canvas.width"], lengths["layout.canvas.height"])
	if !strings.Contains(inOneLine(t, "cover.md"), image) {
		t.Errorf("cover.md does not save it %s", image)
	}
}

func TestAValueOfACoverStandsOnEitherSideAtEitherEnd(t *testing.T) {
	t.Parallel()

	page := inOneLine(t, "cover.md")
	least := numberIn(t, page, `(\d+) px clear of each run`)

	told := regexp.MustCompile("`([a-z]+)` its level, with the `--value` of the (highest|lowest) " +
		"run that it meets, or `([a-z]+)` it, with that of the (highest|lowest). It starts " +
		"at its `--at`. With `([a-z]+)` too it ends before its `--at`, so give it the lane " +
		"(after|of) its last run").FindStringSubmatch(page)
	if len(told) == 0 {
		t.Fatal("cover.md does not say how to give a value its place")
	}

	run := map[string]int{"lowest": 0, "highest": 2}

	for index, place := range *evaluateOn[[]struct {
		Edge  float64 `json:"edge"`
		Side  float64 `json:"side"`
		Clear float64 `json:"clear"`
	}](t, "cover.html", fmt.Sprintf(`
		const word = all(".over")[0], runs = all(".run"), levels = all(".level");
		const sides = [["%s", %d], ["%s", %d]], after = %d;
		return [0, 1].flatMap((group) => [0, 1].flatMap((end) => sides.map(([side, met], index) => {
			const own = runs.slice(group * 3, group * 3 + 3), level = box(levels[group]);
			word.className = side + (end ? " %s" : "");
			word.style.setProperty("--at", group * 4 + (end ? after : 0));
			word.style.setProperty("--value", own[met].style.getPropertyValue("--value"));
			const range = document.createRange(), { top, bottom } = box(word);
			range.selectNodeContents(word);
			const { left, right } = range.getBoundingClientRect();
			return {
				edge: end ? right - box(own[2]).right : left - box(own[0]).left,
				side: index ? top - level.bottom : level.top - bottom,
				clear: Math.min(...own.map(
					(run) => index ? top - box(run).bottom : box(run).top - bottom)),
			};
		})));`, told[1], run[told[2]], told[3], run[told[4]],
		map[string]int{"of": 2, "after": 3}[told[6]], told[5])) {
		if math.Abs(place.Edge) > 6 || place.Side <= 0 || place.Clear < least {
			t.Errorf("the value of a cover, in place %d, is %+v from its runs and its level",
				index, place)
		}
	}
}

func TestAValueOfACoverStandsACapitalOverTheWordsAtZero(t *testing.T) {
	t.Parallel()

	capital := (*laidOn(t, "cover"))[0].Capital

	least := numberIn(t, inOneLine(t, "cover.md"),
		`over the words at zero with less than (\d+) px between them`)
	if least != math.Round(capital) {
		t.Errorf("cover.md leaves %v px under a value, want a capital, %.1f", least, capital)
	}

	gaps := *evaluateOn[[]float64](t, "cover.html", `
		const zero = box(all(".unit")[0]);
		return all(".over, .under").map((value) => zero.top - box(value).bottom);`)
	if len(gaps) != 2 || slices.Min(gaps) < least {
		t.Errorf("the values of cover.html stand %.1f px over its words at zero, want %v or more",
			gaps, least)
	}
}

func TestTheRunsOverTheZeroOfACoverAreInTheWordsOfTheReader(t *testing.T) {
	t.Parallel()

	page := inOneLine(t, "cover.md")

	said := regexp.MustCompile(`one row over the words at zero,\*\* "([^"]+)"`).
		FindStringSubmatch(page)
	if len(said) == 0 {
		t.Fatal("cover.md does not say what stands over the words at zero")
	}

	reading := measured(t, lookup)

	pieces, err := reading.Pieces(result.Cover)
	if err != nil {
		t.Fatal(err)
	}

	bare := pieces[len(pieces)-1]
	if bare.Runs != "" {
		t.Fatalf("the last form of a cover says its runs: %+v", bare)
	}

	bare.Runs = said[1]

	err = reading.Check(result.Cover, &bare)
	if err != nil {
		t.Errorf("cover.md puts %q over the words at zero: %v", said[1], err)
	}

	least := numberIn(t, page, `(\d+) px clear of each run`)
	if white := numberIn(t, page, `(\d+) px clear of what is drawn`); white != least {
		t.Errorf("cover.md leaves %v px round the number of runs, want the %v round a value",
			white, least)
	}
}

func TestACoverCanSayItsRunsOverTheWordsAtZero(t *testing.T) {
	t.Parallel()

	told := regexp.MustCompile("over the words at zero,\\*\\* put it in a copy of the " +
		"`([a-z]+)`, with a `([a-z-]+)` of (\\d+) px. At the left both take an " +
		"`(--[a-z]+)` of (\\d+)").FindStringSubmatch(inOneLine(t, "cover.md"))
	if len(told) == 0 {
		t.Fatal("cover.md does not say how a cover gives its runs a row over the words at zero")
	}

	for side, row := range *evaluateOn[[]struct {
		Away float64 `json:"away"`
		Edge float64 `json:"edge"`
		Off  float64 `json:"off"`
	}](t, "cover.html", fmt.Sprintf(`
		const zero = all(".%[1]s")[0], runs = zero.cloneNode(), line = box(all(".zero")[0]);
		runs.textContent = "10 runs";
		runs.style.setProperty(%[2]q, "%[3]spx");
		zero.after(runs);
		const ink = (part) => {
			const range = document.createRange();
			range.selectNodeContents(part);
			return range.getBoundingClientRect();
		};
		const row = parseFloat(getComputedStyle(all(".label > p")[0]).lineHeight);
		return ["right", "left"].map((side) => {
			if (side === "left")
				for (const part of [zero, runs]) part.style.setProperty(%[4]q, %[5]s);
			return {
				away: ink(runs)[side] - line[side], edge: ink(runs)[side] - ink(zero)[side],
				off: box(zero).bottom - box(runs).bottom - row,
			};
		});`, told[1], told[2], told[3], told[4], told[5])) {
		if !near(row.Off, 0) || !near(row.Edge, 0) || !near(row.Away, 0) {
			t.Errorf("a cover says its runs, on side %d, as %+v, want one row over the words at "+
				"zero, from the same end of their line", side, row)
		}
	}
}

func TestACoverSaysNotClearInOneRow(t *testing.T) {
	t.Parallel()

	page := inOneLine(t, "cover.md")

	style, isStyle := tokensOn(t, result.Cover)["type.claim.unclear"].Value.(dtcg.Typography)
	start := regexp.MustCompile("start the `fall` at `(calc[^`]+)`").FindStringSubmatch(page)

	if !isStyle || len(start) == 0 {
		t.Fatal("cover.md does not say where the tie starts with no node, or no style is for it")
	}

	size, space := style.FontSize.Value, style.LetterSpacing.Value

	said := fmt.Sprintf("the claim %v px and %v px between its letters", size, space)
	if !strings.Contains(page, said) {
		t.Errorf("cover.md does not give %s", said)
	}

	drawn := *evaluateOn[struct {
		Rows float64 `json:"rows"`
		Gap  float64 `json:"gap"`
	}](t, "cover.html", fmt.Sprintf(`
		const claim = all("h1")[0], fall = all(".fall")[0];
		for (const part of all(".lead, .node, .step")) part.remove();
		claim.textContent = "Not clear";
		claim.style.cssText = "font-size: %vpx; letter-spacing: %vpx";
		fall.style.top = "%s";
		return {
			rows: box(claim).height / parseFloat(getComputedStyle(claim).lineHeight),
			gap: box(fall).top - box(claim).bottom,
		};`, size, space, start[1]))

	want := numberIn(t, page, `then starts (\d+) px under it`)
	if drawn.Rows > 1 || !near(drawn.Gap, want) {
		t.Errorf("cover.html says %q in %.1f rows, with its tie %v px under it, want one and %v",
			"Not clear", drawn.Rows, drawn.Gap, want)
	}
}

// AddressOf gives the public address of the study that the slide shows.
func addressOf(t *testing.T) string {
	t.Helper()

	found := regexp.MustCompile(`<a href="([^"]+)">`).FindStringSubmatch(read(t, slide))
	if len(found) == 0 {
		t.Fatalf("%s has no address", slide)
	}

	return found[1]
}

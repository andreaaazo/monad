// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package tokens

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

const (
	aboutClaims = "### A claim beside its proof"
	around      = "body { display: grid; grid-auto-rows: 20rem } div, p { margin-block: 1em }"
	spaced      = "* { letter-spacing: 0.12em !important; line-height: 1.5 !important; " +
		"word-spacing: 0.16em !important } p { margin-block-end: 2em !important }"
	stackedProof = 28
	widestClaim  = "+1,234 MiB/s"
	widestInEm   = 7.4
)

type (
	claim struct {
		Context string  `json:"context"`
		Name    string  `json:"name"`
		Value   string  `json:"value"`
		Apart   float64 `json:"apart"`
		Column  float64 `json:"column"`
		Height  float64 `json:"height"`
		Left    float64 `json:"left"`
		Lines   int     `json:"lines"`
		Natural float64 `json:"natural"`
		Offset  float64 `json:"offset"`
		Over    float64 `json:"over"`
		Proof   float64 `json:"proof"`
		Read    float64 `json:"read"`
		Right   float64 `json:"right"`
		Room    float64 `json:"room"`
		Seam    float64 `json:"seam"`
		Start   float64 `json:"start"`
		Two     float64 `json:"two"`
	}
	claimAsked struct {
		Contexts []string `json:"contexts"`
		Lines    []int    `json:"lines"`
		Names    []string `json:"names"`
		Reader   string   `json:"reader"`
		Values   []string `json:"values"`
	}
	claimRun struct {
		hinting string
		product string
		reader  string
		size    int
		canFit  bool
	}
	claimSaid struct {
		name    string
		value   string
		column  float64
		isWhole bool
	}
	claimSight struct {
		sizes     map[string]float64
		medium    string
		apart     float64
		read      float64
		seam      int
		taken     float64
		window    int
		isStacked bool
	}
	wideTable struct {
		columns       int
		window        int
		isAtTheMargin bool
	}
	wideTableSeen struct {
		Bare    []float64 `json:"bare"`
		Boxed   []float64 `json:"boxed"`
		Heading float64   `json:"heading"`
		Line    float64   `json:"line"`
		Margin  float64   `json:"margin"`
		Over    float64   `json:"over"`
	}
)

func TestAClaimIsWholeAndNeverTallerThanItsProof(t *testing.T) {
	t.Parallel()

	for name, run := range map[string]claimRun{
		"letters anywhere":           {hinting: "none", size: 16, canFit: true},
		"letters near whole pixels":  {hinting: "medium", size: 16, canFit: true},
		"letters on whole pixels":    {hinting: "full", size: 16, canFit: true},
		"text at 200%":               {hinting: "none", size: 32, canFit: true},
		"without text-fit":           {hinting: "none", size: 16},
		"without text-fit, at 200%":  {hinting: "none", size: 32},
		"the spacing of a reader":    {hinting: "none", size: 16, canFit: true, reader: spaced},
		"that spacing, whole pixels": {hinting: "full", size: 16, canFit: true, reader: spaced},
		"that spacing, with no fit":  {hinting: "none", size: 16, reader: spaced},
		"that spacing, 200%, no fit": {hinting: "none", size: 32, reader: spaced},
		"that spacing, text at 200%": {hinting: "none", size: 32, canFit: true, reader: spaced},
		"whole pixels, with no fit":  {hinting: "full", size: 16},
		"a product around it":        {hinting: "none", size: 16, canFit: true, product: around},
		"that product, with no fit":  {hinting: "none", size: 32, product: around},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run.check(t)
		})
	}
}

func TestAPairKeepsItsProofInABoxAsWideAsWhatItHolds(t *testing.T) {
	t.Parallel()

	const (
		advice = "Where a box takes the width of what it holds, the proof keeps its measure and " +
			"the claims get their least, `--page-names`: give the pair the whole width, by " +
			"`flex: 1` in a flex row and by `inline-size: 100%` in a flex column. "
		column = "display: flex; flex-direction: column; align-items: start"
	)

	if !strings.Contains(webPageSection(t, aboutClaims), advice) {
		t.Errorf("docs/web.md does not say %q", advice)
	}

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	names, most := pixels(lengths["page.names"]), pixels(lengths["page.claims"])
	opened := openPage(
		t, fileAddress(t, exampleSite(t)), nil, int(pixels(lengths["window.wide"])),
	)

	for _, own := range []struct {
		box, rule string
		claims    float64
	}{
		{"display: block", "", most},
		{"display: flex", "flex: 1", most},
		{"display: flex", "", names},
		{column, "inline-size: 100%", most},
		{column, "", names},
		{"display: grid; justify-items: start", "", names},
		{"display: inline-block", "", names},
		{"inline-size: fit-content", "", names},
		{"float: left", "", names},
	} {
		var got []float64

		err := opened.Evaluate(fmt.Sprintf(`(() => {
			const pair = document.querySelector(".result");
			const box = document.createElement("div");
			box.style = %q;
			pair.before(box);
			box.append(pair);
			pair.style = %q;
			const got = Array.from(pair.children, (part) => part.getBoundingClientRect().width);
			box.replaceWith(pair);
			return got;
		})()`, own.box, own.rule), &got)

		want := []float64{own.claims, pixels(lengths["page.measure"])}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("with %q in a box of %q the claims and the proof take %v px, want %v: %v",
				own.rule, own.box, got, want, err)
		}
	}
}

func TestNamesBesideTheClaimsEndOnTheirLine(t *testing.T) {
	t.Parallel()

	const advice = "Names on the same page end where the claims do: give a list of names and " +
		"their text the columns of `.result`, and not `--page-names`, which is for a page with " +
		"no claim. "
	if !strings.Contains(webPageSection(t, aboutClaims), advice) {
		t.Errorf("docs/web.md does not say %q", advice)
	}

	columns := regexp.MustCompile(`\.result \{\s+display: grid;\s+grid-template-columns: ([^;]+);`).
		FindStringSubmatch(examplePage(t))
	if columns == nil {
		t.Fatal("the page to copy gives .result no columns")
	}

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	opened := openPage(t, fileAddress(t, exampleSite(t)), nil, int(pixels(lengths["window.wide"])))

	for rule, isOnTheirLine := range map[string]bool{
		columns[1]: true, "var(--page-names) minmax(0, var(--page-measure))": false,
	} {
		var apart float64

		err := opened.Evaluate(fmt.Sprintf(`(() => {
			const pair = document.querySelector(".result");
			const names = document.createElement("dl");
			names.style = "display: grid; gap: var(--space-within)";
			names.style.gridTemplateColumns = %q;
			names.innerHTML = "<dt>File system</dt><dd style='margin: 0'>Btrfs</dd>";
			pair.after(names);
			const start = (part) => part.getBoundingClientRect().left;
			const apart = start(pair.lastElementChild) - start(names.lastElementChild);
			names.remove();
			return apart;
		})()`, rule), &apart)
		if err != nil || (math.Abs(apart) < 0.5) != isOnTheirLine {
			t.Errorf("with the columns %q the text of a name starts %v px from a proof: %v",
				rule, apart, err)
		}
	}
}

func TestAWideTableStandsWhereItFitsByTheRuleOfTheWebPage(t *testing.T) {
	t.Parallel()

	rule := regexp.MustCompile("```css (\\.wide-table [^`]*)```").
		FindStringSubmatch(webPageSection(t, aboutClaims))
	if rule == nil {
		t.Fatal("docs/web.md gives no rule for a wide table")
	}

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	seam, wide := int(pixels(lengths["window.seam"])), int(pixels(lengths["window.wide"]))

	said := fmt.Sprintf("(width < %vrem)", lengths["window.seam"].Value)
	if !strings.Contains(rule[1], said) {
		t.Errorf("the rule for a wide table does not change at %s", said)
	}

	address := fileAddress(t, exampleSite(t))
	opened := openPage(t, address, nil, wide)

	for _, own := range []wideTable{
		{columns: 6, window: seam, isAtTheMargin: true},
		{columns: 6, window: 1024, isAtTheMargin: true},
		{columns: 6, window: wide, isAtTheMargin: true},
		{columns: 6, window: int(pixels(lengths["page.widest"]))},
		{columns: 2, window: seam - 1, isAtTheMargin: true},
		{columns: 2, window: seam},
		{columns: 2, window: wide},
	} {
		err := opened.Open(address, own.window)
		if err != nil {
			t.Fatal(err)
		}

		own.check(t, opened, rule[1])
	}
}

func TestAValueOfYourOwnMovesTheClaimsOfItsSection(t *testing.T) {
	t.Parallel()

	rule := regexp.MustCompile("```css (\\[data-context[^`]*--page-claims: ([0-9]+)rem;[^`]*)```").
		FindStringSubmatch(webPageSection(t, "## Space and shape"))
	if rule == nil {
		t.Fatal("docs/web.md gives no rule for a column of one's own")
	}

	own, err := strconv.ParseFloat(rule[2], 64)
	if err != nil {
		t.Fatal(err)
	}

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	seam, wide := int(pixels(lengths["window.seam"])), int(pixels(lengths["window.wide"]))
	measure := pixels(lengths["page.measure"])
	site := fileAddress(t, exampleSite(t))

	for _, seen := range []sight{
		{medium: "narrow", width: seam - 1},
		{medium: "narrow", side: "end", width: seam},
		{medium: "narrow", side: "end", width: wide - 1},
		{medium: "wide", side: "end", width: wide},
	} {
		var got struct {
			Columns []float64 `json:"columns"`
			Room    float64   `json:"room"`
		}

		err = openPage(t, site, nil, seen.width).Evaluate(fmt.Sprintf(`(() => {
			const rule = document.createElement("style");
			rule.textContent = %q;
			document.head.append(rule);
			const section = document.createElement("section");
			section.dataset.context = "product";
			const pair = document.querySelector(".result");
			pair.after(section);
			section.append(pair.cloneNode(true));
			return {
				columns: Array.from(document.querySelectorAll(".claim-box")).slice(0, 2).map(
					(claim) => claim.getBoundingClientRect().width,
				),
				room: document.documentElement.clientWidth,
			};
		})()`, rule[1]), &got)

		want := []float64{measure, measure}
		if seen.side == "end" {
			column := seen.column(t, got.Room)
			want = []float64{column, min(column, own*rootSize)}
		}

		if err != nil || !slices.Equal(got.Columns, want) {
			t.Errorf("at %d px the columns of the claims are %v px wide, want %v: %v",
				seen.width, got.Columns, want, err)
		}
	}
}

func TestEachLengthOfYourOwnMovesTheColumnOfTheClaims(t *testing.T) {
	t.Parallel()

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	wide := int(pixels(lengths["window.wide"]))
	opened := openPage(t, fileAddress(t, exampleSite(t)), nil, wide)

	names, half := pixels(lengths["page.names"]), pixels(lengths["space.within"])

	for _, own := range []struct {
		rule         string
		names, taken float64
	}{
		{"--page-measure: 40rem", names, half + 40*rootSize},
		{"--page-measure: 40rem; --space-within: 2rem", names, 42 * rootSize},
		{"--page-measure: 40rem; --page-names: 30rem", 30 * rootSize, half + 40*rootSize},
	} {
		var got struct {
			Column float64 `json:"column"`
			Room   float64 `json:"room"`
		}

		err := opened.Evaluate(fmt.Sprintf(`(() => {
			document.documentElement.style = %q;
			return {
				column: document.querySelector(".claim-box").getBoundingClientRect().width,
				room: document.querySelector(".result").getBoundingClientRect().width,
			};
		})()`, own.rule), &got)

		if want := max(own.names, got.Room-own.taken); err != nil || got.Column != want {
			t.Errorf("with %s the claims take %v px, want %v: %v", own.rule, got.Column, want, err)
		}
	}
}

func TestAClaimWithNoBoxHasTheSizeThatTheWebPageSays(t *testing.T) {
	t.Parallel()

	const sizeOfTheText = 18

	signed := claimSizes(t, "wide")

	for rule, kept := range map[string]struct {
		height func(shown *claim) float64
		says   string
	}{
		".result { align-items: center }": {
			height: func(*claim) float64 { return sizeOfTheText * barlowCap },
			says:   "the box would have no height, and the claim the size of the text. ",
		},
		".claim-box { container-type: normal }": {
			height: func(shown *claim) float64 {
				return signed[shown.Name] * barlowCap * min(1, shown.Column/shown.Natural)
			},
			says: "With no box a claim has the size of its number, whatever stands beside it. ",
		},
	} {
		t.Run(rule, func(t *testing.T) {
			t.Parallel()

			if !strings.Contains(webPageSection(t, aboutClaims), kept.says) {
				t.Errorf("docs/web.md does not say %q", kept.says)
			}

			run := claimRun{hinting: "none", reader: rule, size: rootSize, canFit: true}
			run.checkHeights(t, kept.height)
		})
	}
}

func TestTheWebPageSaysHowWideAValueMayBe(t *testing.T) {
	t.Parallel()

	section := webPageSection(t, aboutClaims)

	for _, words := range []string{
		fmt.Sprintf("Write no value wider than %#q, nor longer: %d characters, with one space. ",
			widestClaim, utf8.RuneCountInString(widestClaim)),
		fmt.Sprintf("a claim is at the most %d px in a column of %v rem, and %d in one of %v. ",
			mostWithoutFit(t, "page.claims"), widthOf(t, "page.claims"),
			mostWithoutFit(t, "page.names"), widthOf(t, "page.names")),
	} {
		if !strings.Contains(section, words) {
			t.Errorf("docs/web.md does not say %q", words)
		}
	}

	if strings.Count(widestClaim, " ") != 1 || !slices.Contains(claimValues(), widestClaim) {
		t.Errorf("%q has not one space, or no test draws it", widestClaim)
	}
}

func TestTheWebPageSaysHowMuchRoomAPairWants(t *testing.T) {
	t.Parallel()

	section := webPageSection(t, aboutClaims)
	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	names, claims := lengths["page.names"].Value, lengths["page.claims"].Value
	seam, wide := lengths["window.seam"].Value, lengths["window.wide"].Value
	proof := lengths["space.within"].Value + lengths["page.measure"].Value
	least, most := math.Ceil(names+proof), math.Ceil(claims+proof)

	for _, words := range []string{
		fmt.Sprintf("- From %v rem a claim that does not shrink shares ", seam),
		fmt.Sprintf(" Under %v rem, where it stands over its proof, and on paper, it has one "+
			"size, ", seam),
		fmt.Sprintf(" Under %v rem, where the claim stands over its proof, `.claim-box` is "+
			"`inline-size`. ", seam),
		fmt.Sprintf(" and from %v rem it shrinks beside fewer lines too. ", seam),
		fmt.Sprintf("- The pair wants %v rem of room, and with %v the column of the claims is as "+
			"wide as it gets. ", least, most),
		fmt.Sprintf(" that has less than %v, as an article or a card, the claim stands over its "+
			"proof: give that part the rules that the page has under %v rem, ", least, seam),
		fmt.Sprintf(" | Class | %v rem | %v rem | ", claims, names),
		fmt.Sprintf(" The column is never narrower than %v rem, and is %v rem wide in a window of "+
			"%v: ", names, claims, wide),
	} {
		if !strings.Contains(section, words) {
			t.Errorf("docs/web.md does not say %q", words)
		}
	}

	said := strings.Join(attributesIn(section, `([0-9.]+) rem`), " ")
	if held := fmt.Sprint(names, claims, least, seam); said != held {
		t.Errorf("docs/web.md speaks of %q rem beside a claim, want %q", said, held)
	}

	want := []string{strconv.Itoa(stackedProof)}

	proofs := attributesIn(examplePage(t), `max-width: ([0-9.]+)rem;`)
	if !slices.Equal(proofs, want) {
		t.Errorf("the proofs of docs/web.md are at most %q rem wide, want %q", proofs, want)
	}
}

func (run *claimRun) check(t *testing.T) {
	t.Helper()

	address := fileAddress(t, exampleSite(t))
	opened := openPage(t, address, run.switches(), 0)

	for _, seen := range run.sights(t) {
		err := opened.Open(address, seen.window)
		if err != nil {
			t.Fatal(err)
		}

		drawn := run.draw(t, opened)
		for index := range drawn {
			run.checkPlace(t, &seen, &drawn[index])
			run.checkSize(t, &seen, &drawn[index])
		}

		if run.canFit && run.reader == "" && !seen.isStacked {
			run.checkTable(t, &seen, drawn)
		}
	}

	var printed []claim

	err := errors.Join(opened.Print(), opened.Evaluate("claimsOnPaper", &printed))
	if err != nil {
		t.Fatal(err)
	}

	run.checkPaper(t, printed)
}

func (run *claimRun) checkHeights(t *testing.T, want func(shown *claim) float64) {
	t.Helper()

	drawn := run.draw(t, openPage(t, fileAddress(t, exampleSite(t)), run.switches(), 1200))
	for index := range drawn {
		shown := &drawn[index]
		if math.Abs(shown.Height-want(shown)) > 2.5 {
			t.Errorf("%+v: want a height of %.1f px", *shown, want(shown))
		}
	}
}

func (run *claimRun) checkPaper(t *testing.T, printed []claim) {
	t.Helper()

	if len(printed) != claimsInAPage() {
		t.Errorf("%d claims on paper, want %d", len(printed), claimsInAPage())
	}

	sizes := claimSizes(t, "sheet")

	for index := range printed {
		shown := &printed[index]
		want := sizes[shown.Name] * barlowCap

		if shown.Left < shown.Start-0.5 || shown.Right > shown.Seam {
			t.Errorf("on paper %+v leaves its column, or covers its proof", *shown)
		}

		if run.reader == "" && (math.Abs(shown.Height-want) > 1 ||
			math.Abs(2*shown.Offset+shown.Height-shown.Proof) > 1) {
			t.Errorf("on paper %+v leaves its proof, or is not %.1f px high", *shown, want)
		}
	}
}

func (run *claimRun) checkPlace(t *testing.T, seen *claimSight, shown *claim) {
	t.Helper()

	if shown.Left < 0 || shown.Right > shown.Room || shown.Over > 0 {
		t.Errorf("%s leaves the window", seen.place(shown))
	}

	gap := shown.Start + shown.Column - shown.Right
	if seen.isStacked {
		gap = shown.Left - shown.Start
	}

	if math.Abs(gap) > 3*run.scale() {
		t.Errorf("%s stands %.1f px from its edge", seen.place(shown), gap)
	}

	if seen.isStacked {
		if math.Abs(shown.Apart-seen.apart*run.scale()) > 1 {
			t.Errorf("%s stands %.1f px over its proof", seen.place(shown), shown.Apart)
		}

		return
	}

	if shown.Right > shown.Seam || math.Abs(2*shown.Offset+shown.Height-shown.Proof) > 1 {
		t.Errorf("%s covers its proof, or stands not on its middle", seen.place(shown))
	}
}

func (run *claimRun) checkSize(t *testing.T, seen *claimSight, shown *claim) {
	t.Helper()

	if shown.Height > shown.Proof+0.5 {
		t.Errorf("%s is taller than its proof", seen.place(shown))
	}

	read := min(seen.read*run.scale(), shown.Room-seen.taken*run.scale())
	if math.Abs(shown.Read-read) > 0.5 {
		t.Errorf("%s has a proof %v px wide, want %v", seen.place(shown), shown.Read, read)
	}

	if run.reader != "" && run.canFit {
		return
	}

	room, want := 1.0, run.wanted(seen, shown)
	if run.canFit && shown.Natural > shown.Column {
		room = 2.5 * run.scale()
	}

	if math.Abs(shown.Height-want) > room {
		t.Errorf("%s: want a height of %.1f px", seen.place(shown), want)
	}
}

func (run *claimRun) checkTable(t *testing.T, seen *claimSight, drawn []claim) {
	t.Helper()

	for _, said := range claimsInWebPage(t) {
		found := slices.DeleteFunc(slices.Clone(drawn), func(shown claim) bool {
			return !seen.shows(t, &said, &shown)
		})
		if len(found) == 0 && seen.columnSaid(t) == said.column {
			t.Errorf("docs/web.md speaks of %+v, which no test draws", said)
		}

		most := seen.sizes[said.name] * barlowCap * run.scale()

		for index := range found {
			if isWhole := most-found[index].Height < 1; isWhole != said.isWhole {
				t.Errorf("docs/web.md says %+v, and %s", said, seen.place(&found[index]))
			}
		}
	}
}

func (run *claimRun) draw(t *testing.T, opened *browser.Browser) []claim {
	t.Helper()

	script, err := os.ReadFile("testdata/browser/claims.js")
	if err != nil {
		t.Fatal(err)
	}

	asked, err := json.Marshal(claimAsked{
		Contexts: claimContexts(), Lines: claimLines(), Names: claimNames(),
		Reader: run.reader + run.product, Values: claimValues(),
	})
	if err != nil {
		t.Fatal(err)
	}

	var drawn []claim

	err = errors.Join(
		opened.Evaluate(string(script), nil),
		opened.Evaluate(fmt.Sprintf("readClaims(%s)", asked), &drawn),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(drawn) != claimsInAPage() {
		t.Fatalf("%d claims in a page, want %d", len(drawn), claimsInAPage())
	}

	return drawn
}

func (run *claimRun) scale() float64 {
	return float64(run.size) / rootSize
}

func (run *claimRun) sights(t *testing.T) []claimSight {
	t.Helper()

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	narrow := lengthsOf(t, sight{medium: "narrow"}.view())
	large, small := claimSizes(t, "wide"), claimSizes(t, "narrow")
	seam := int(pixels(lengths["window.seam"]) * run.scale())
	wide := int(pixels(lengths["window.wide"]) * run.scale())

	read, short := pixels(lengths["page.measure"]), float64(stackedProof*rootSize)

	seen := []claimSight{
		{medium: "wide", sizes: large, read: read, window: wide},
		{medium: "narrow", sizes: large, read: read, window: wide - 1},
		{medium: "narrow", sizes: large, read: read, window: seam},
		{medium: "narrow", sizes: small, read: short, window: seam - 1, isStacked: true},
		{medium: "narrow", sizes: small, read: short, window: 320, isStacked: true},
	}

	for index := range seen {
		held := narrow
		if seen[index].medium == "wide" {
			held = lengths
		}

		seen[index].seam = seam
		seen[index].apart = pixels(held["space.within"])
		seen[index].taken = 2 * pixels(held["page.margin"])
		if !seen[index].isStacked {
			seen[index].taken += pixels(held["page.names"]) + seen[index].apart
		}
	}

	return seen
}

func (run *claimRun) switches() map[string]string {
	switches := map[string]string{
		"blink-settings":      "defaultFontSize=" + strconv.Itoa(run.size),
		"font-render-hinting": run.hinting,
	}
	if !run.canFit {
		switches["disable-blink-features"] = "CssTextFit"
	}

	return switches
}

func (run *claimRun) wanted(seen *claimSight, shown *claim) float64 {
	height := min(seen.sizes[shown.Name]*barlowCap*run.scale(), shown.Proof)
	if seen.isStacked {
		height = min(height, shown.Two)
	}

	if !run.canFit {
		return min(height, shown.Column/widestInEm*barlowCap)
	}

	return height * min(1, shown.Column/shown.Natural)
}

func (seen *claimSight) columnSaid(t *testing.T) float64 {
	t.Helper()

	switch seen.window {
	case seen.seam:
		return widthOf(t, "page.names")
	default:
		return widthOf(t, "page.claims")
	}
}

func (seen *claimSight) place(shown *claim) string {
	return fmt.Sprintf("in %s, %d px: %+v", seen.medium, seen.window, *shown)
}

func (seen *claimSight) shows(t *testing.T, said *claimSaid, shown *claim) bool {
	t.Helper()

	return seen.columnSaid(t) == said.column && shown.Value == said.value &&
		shown.Name == said.name &&
		said.name == "type-claim-"+strconv.Itoa(shown.Lines)
}

func (own wideTable) check(t *testing.T, opened *browser.Browser, rule string) {
	t.Helper()

	script, err := os.ReadFile("testdata/browser/wide.js")
	if err != nil {
		t.Fatal(err)
	}

	var got wideTableSeen

	err = errors.Join(
		opened.Evaluate(string(script), nil),
		opened.Evaluate(
			fmt.Sprintf("readWideTable({ columns: %d, rule: %q })", own.columns, rule), &got,
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	want := got.Line
	if own.isAtTheMargin {
		want = got.Margin
	}

	if math.Abs(got.Boxed[0]-want) > 0.5 || got.Heading != got.Boxed[0] || got.Over != 0 {
		t.Errorf("%+v starts at %v px, want %v, its heading at %v, and scrolls %v px",
			own, got.Boxed[0], want, got.Heading, got.Over)
	}

	if isBare := slices.Equal(got.Bare, got.Boxed); own.columns == 2 && !isBare {
		t.Errorf("%+v stands at %v in its box, and at %v with none", own, got.Boxed, got.Bare)
	}
}

func claimContexts() []string {
	return []string{"evidence", "product"}
}

func claimLines() []int {
	return []int{2, 3, 4}
}

func claimNames() []string {
	return []string{"type-claim-2", "type-claim-3", "type-claim-4"}
}

func claimSizes(t *testing.T, medium string) map[string]float64 {
	t.Helper()

	styles, sizes := stylesOf(t, sight{medium: medium}.view()), make(map[string]float64)
	for _, name := range claimNames() {
		sizes[name] = styles[strings.ReplaceAll(name, "-", ".")].size
	}

	return sizes
}

func claimValues() []string {
	return []string{"−51%", "7.34 s", "−7.66 s", "123 Mbit/s", "+896 MiB/s", widestClaim}
}

func claimsInAPage() int {
	return len(claimContexts()) * len(claimLines()) * len(claimNames()) * len(claimValues())
}

func claimsInWebPage(t *testing.T) []claimSaid {
	t.Helper()

	rows := regexp.MustCompile("(?m)^ *\\| `\\.(type-claim-[234])` \\| (`[^|]*) \\| (`[^|]*) \\|$").
		FindAllStringSubmatch(readWebPage(t), -1)
	if len(rows) != len(claimNames()) {
		t.Fatalf("docs/web.md says what fits %d classes, want %d", len(rows), len(claimNames()))
	}

	var said []claimSaid

	for _, row := range rows {
		for index, path := range []string{"page.claims", "page.names"} {
			column := widthOf(t, path)

			for place, value := range strings.Split(row[2+index], ", not ") {
				said = append(said, claimSaid{
					column: column, name: row[1], value: strings.Trim(value, "`"),
					isWhole: place == 0,
				})
			}
		}
	}

	return said
}

func mostWithoutFit(t *testing.T, path string) int {
	t.Helper()

	return int(widthOf(t, path) * rootSize / widestInEm)
}

func widthOf(t *testing.T, path string) float64 {
	t.Helper()

	return lengthsOf(t, sight{medium: "wide"}.view())[path].Value
}

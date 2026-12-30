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
	spaced      = "* { letter-spacing: 0.12em !important; line-height: 1.5 !important; " +
		"word-spacing: 0.16em !important }"
	widestClaim = "+1,234 MiB/s"
	widestInEm  = 7.4
)

type (
	claim struct {
		Context string  `json:"context"`
		Name    string  `json:"name"`
		Value   string  `json:"value"`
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
		reader  string
		size    int
		canFit  bool
	}
	claimSaid struct {
		context string
		name    string
		value   string
		isWhole bool
	}
	claimSight struct {
		sizes     map[string]float64
		medium    string
		window    int
		isStacked bool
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
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run.check(t)
		})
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
		".value { container-type: normal }": {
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

	section, page := webPageSection(t, aboutClaims), examplePage(t)
	seam := lengthsOf(t, sight{medium: "wide"}.view())["window.seam"]

	for _, words := range []string{
		fmt.Sprintf("Write no value wider than %#q, nor longer: %d characters, with one space. ",
			widestClaim, utf8.RuneCountInString(widestClaim)),
		fmt.Sprintf("a claim is at the most %d px in the column of Evidence and Brand in a wide "+
			"window, and %d in that of Product. ", mostWithoutFit(t, "evidence"),
			mostWithoutFit(t, "product")),
		"its proof is at most " + strings.Join(
			attributesIn(page, `max-width: (\d+)rem;`), " or ",
		) + " rem wide",
		fmt.Sprintf("Under %v rem, where the claim stands over its proof, it is `inline-size`. ",
			seam.Value),
	} {
		if !strings.Contains(section, words) {
			t.Errorf("docs/web.md does not say %q", words)
		}
	}

	if strings.Count(widestClaim, " ") != 1 || !slices.Contains(claimValues(), widestClaim) {
		t.Errorf("%q has not one space, or no test draws it", widestClaim)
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

		if run.canFit && run.reader == "" && seen.medium == "wide" {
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

	if !seen.isStacked && (shown.Right > shown.Seam ||
		math.Abs(2*shown.Offset+shown.Height-shown.Proof) > 1) {
		t.Errorf("%s covers its proof, or stands not on its middle", seen.place(shown))
	}
}

func (run *claimRun) checkSize(t *testing.T, seen *claimSight, shown *claim) {
	t.Helper()

	if shown.Height > shown.Proof+0.5 {
		t.Errorf("%s is taller than its proof", seen.place(shown))
	}

	isShort := shown.Read <= 28*rootSize*run.scale()
	if isShort != (seen.medium == "narrow") {
		t.Errorf("%s has a proof of at most 28 rem: %t", seen.place(shown), isShort)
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
		index := slices.IndexFunc(drawn, func(shown claim) bool {
			return shown.Context == said.context && shown.Value == said.value &&
				shown.Name == said.name && said.name == "type-claim-"+strconv.Itoa(shown.Lines)
		})
		if index < 0 {
			t.Errorf("docs/web.md speaks of %+v, which no test draws", said)

			continue
		}

		most := seen.sizes[said.name] * barlowCap * run.scale()
		if isWhole := most-drawn[index].Height < 1; isWhole != said.isWhole {
			t.Errorf("docs/web.md says %+v, and it is drawn at its size: %t", said, isWhole)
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
		Contexts: claimContexts(), Lines: claimLines(), Names: claimNames(), Reader: run.reader,
		Values: claimValues(),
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
	large, small := claimSizes(t, "wide"), claimSizes(t, "narrow")
	seam := int(pixels(lengths["window.seam"]) * run.scale())
	wide := int(pixels(lengths["window.wide"]) * run.scale())

	return []claimSight{
		{medium: "wide", sizes: large, window: wide},
		{medium: "narrow", sizes: small, window: wide - 1},
		{medium: "narrow", sizes: small, window: seam},
		{medium: "narrow", sizes: small, window: seam - 1, isStacked: true},
		{medium: "narrow", sizes: small, window: 320, isStacked: true},
	}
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
	if seen.medium == "narrow" {
		height = min(height, shown.Two)
	}

	if !run.canFit {
		return min(height, shown.Column/widestInEm*barlowCap)
	}

	return height * min(1, shown.Column/shown.Natural)
}

func (seen *claimSight) place(shown *claim) string {
	return fmt.Sprintf("in %s, %d px: %+v", seen.medium, seen.window, *shown)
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
		for column, context := range claimContexts() {
			for index, value := range strings.Split(row[2+column], ", not ") {
				said = append(said, claimSaid{
					context: context, name: row[1], value: strings.Trim(value, "`"),
					isWhole: index == 0,
				})
			}
		}
	}

	return said
}

func mostWithoutFit(t *testing.T, context string) int {
	t.Helper()

	column := pixels(lengthsOf(t, view{"light", context, "wide", "full"})["page.names"])

	return int(column / widestInEm)
}

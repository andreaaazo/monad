// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package tokens

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

const (
	largeText   = 32
	leastWindow = 320
)

type (
	example struct {
		Parts   map[string]string  `json:"parts"`
		Starts  map[string]float64 `json:"starts"`
		Proofs  []float64          `json:"proofs"`
		Results []result           `json:"results"`
		Body    float64            `json:"body"`
		Figure  float64            `json:"figure"`
		Head    float64            `json:"head"`
		Left    float64            `json:"left"`
		Next    float64            `json:"next"`
		Over    float64            `json:"over"`
		Room    float64            `json:"room"`
		Row     float64            `json:"row"`
		Rows    bool               `json:"rows"`
		Table   float64            `json:"table"`
	}
	result struct {
		Above  float64 `json:"above"`
		Apart  float64 `json:"apart"`
		Below  float64 `json:"below"`
		Height float64 `json:"height"`
		Indent float64 `json:"indent"`
	}
	sight struct {
		context string
		medium  string
		claims  string
		side    string
		width   int
	}
)

func TestThePageToCopyHoldsWithThePackageAlone(t *testing.T) {
	t.Parallel()

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	seam, wide := int(pixels(lengths["window.seam"])), int(pixels(lengths["window.wide"]))
	fold, widest := foldOfTheTable(t), int(pixels(lengths["page.widest"]))
	address := fileAddress(t, exampleSite(t))
	opened := openPage(
		t, address, map[string]string{"blink-settings": "preferredColorScheme=1"}, wide,
	)

	for _, seen := range []sight{
		{medium: "wide", claims: "wide", side: "end", width: wide},
		{context: "product", medium: "wide", claims: "wide", side: "end", width: wide},
		{context: "brand", medium: "wide", claims: "wide", side: "end", width: wide},
		{medium: "wide", claims: "wide", side: "end", width: widest},
		{medium: "wide", claims: "wide", side: "end", width: widest + 480},
		{medium: "narrow", claims: "wide", side: "end", width: wide - 1},
		{medium: "narrow", claims: "wide", side: "end", width: (seam + wide) / 2},
		{medium: "narrow", claims: "wide", side: "end", width: seam},
		{medium: "narrow", claims: "narrow", side: "start", width: seam - 1},
		{medium: "narrow", claims: "narrow", side: "start", width: 768},
		{medium: "narrow", claims: "narrow", side: "start", width: fold},
		{medium: "narrow", claims: "narrow", side: "start", width: fold - 1},
		{medium: "narrow", claims: "narrow", side: "start", width: 320},
		{medium: "sheet", claims: "sheet", side: "end", width: seam - 1},
		{medium: "sheet", claims: "sheet", side: "end", width: fold - 1},
	} {
		err := opened.Open(address, seen.width)
		if err != nil {
			t.Fatal(err)
		}

		want := seen.exampleParts(t)
		got := seen.readExample(t, opened, want)

		for part, value := range want {
			if got.Parts[part] != value {
				t.Errorf("%+v: %s is %q, want %q", seen, part, got.Parts[part], value)
			}
		}

		seen.checkPage(t, &got)
		seen.checkResults(t, &got)
		seen.checkTable(t, &got)
	}
}

func TestThePageToCopyIsAsWideAsAPhone(t *testing.T) {
	t.Parallel()

	address := fileAddress(t, exampleSite(t))

	words := fmt.Sprintf("- A page works from %d px, in one column there, and with its text "+
		"at %d%%, ", leastWindow, 100*largeText/rootSize)
	if !strings.Contains(webPageSection(t, "## Text"), words) {
		t.Errorf("docs/web.md does not say %q", words)
	}

	for size, want := range map[int]string{rootSize: "18px", largeText: "36px"} {
		setting := fmt.Sprint("defaultFontSize=", size)
		opened := openPage(t, address, map[string]string{"blink-settings": setting}, 0)

		for _, phone := range []int{phone, leastWindow} {
			var (
				margin string
				width  int
			)

			err := errors.Join(
				opened.OpenOnPhone(address, phone),
				opened.Evaluate("document.documentElement.scrollWidth", &width),
				opened.Evaluate("getComputedStyle(document.body).paddingLeft", &margin),
			)
			if err != nil || width != phone || margin != want {
				t.Errorf("with a text of %d px the page is %d px wide on a phone of %d, by %s: %v",
					size, width, phone, margin, err)
			}
		}
	}
}

func TestTheWebPageSaysWhereItsTableFolds(t *testing.T) {
	t.Parallel()

	folds := regexp.MustCompile(`\(width < (\d+)rem\) \{\s+tr \{ display: grid;`).
		FindStringSubmatch(examplePage(t))
	if len(folds) == 0 {
		t.Fatal("the table of the page to copy folds in no window")
	}

	text := strings.Join(strings.Fields(webPageSection(t, "## Text")), " ")
	words := "then folds, as the one above does under " + folds[1] + " rem. "

	if !strings.Contains(text, words) {
		t.Errorf("docs/web.md does not say %q", words)
	}
}

func TestThePageToCopyKeepsANumberWithItsUnit(t *testing.T) {
	t.Parallel()

	parts := strings.Split(examplePage(t), "<body")
	body := parts[len(parts)-1]

	if parted := attributesIn(body, `>[^<]*?([0-9] +[A-Za-z%]+)`); len(parted) > 0 {
		t.Errorf("the page of docs/web.md may break its line in %q", parted)
	}

	if held := attributesIn(body, `([0-9]&nbsp;[A-Za-z%]+)`); len(held) == 0 {
		t.Error("the page of docs/web.md writes no number with its unit")
	}
}

func TestThePageToCopyGivesEachPartItsClass(t *testing.T) {
	t.Parallel()

	for part, want := range map[string][]string{
		`<td([^>]*)>`: {` class="type-data"`},
		`<th([^>]*)>`: {
			` class="type-label figures"`, ` class="type-label"`, ` class="type-label" scope="row"`,
		},
		`class="claim-box"><div([^>]*)>`: {` class="type-claim-3"`},
	} {
		if held := attributesIn(examplePage(t), part); !slices.Equal(held, want) {
			t.Errorf("the page of docs/web.md has %s with %q, want %q", part, held, want)
		}
	}
}

func TestThePageToCopyRulesTheClassesItWears(t *testing.T) {
	t.Parallel()

	page, given := examplePage(t), attributesIn(readSheet(t), `\.([a-z][a-z0-9-]*)`)
	isGiven := func(class string) bool { return slices.Contains(given, class) }

	rules := strings.Join(attributesIn(page, `(?s)<style>(.*?)</style>`), "")
	ruled := slices.DeleteFunc(attributesIn(rules, `\.([a-z][a-z0-9-]*)`), isGiven)

	worn := strings.Fields(strings.Join(attributesIn(page, `class="([^"]+)"`), " "))
	slices.Sort(worn)
	worn = slices.DeleteFunc(slices.Compact(worn), isGiven)

	if len(worn) == 0 || !slices.Equal(ruled, worn) {
		t.Errorf("the page of docs/web.md rules the classes %q and wears %q", ruled, worn)
	}
}

func TestThePagesToCopyShareNoClassOfTheirOwn(t *testing.T) {
	t.Parallel()

	ruled := func(page string) []string {
		rules := strings.Join(attributesIn(page, `(?s)<style>(.*?)</style>`), "")

		return attributesIn(rules, `\.([a-z][a-z0-9-]*)`)
	}

	for _, name := range []string{"docs/slide.html", "docs/cover.html", "docs/sheet.html"} {
		for _, class := range ruled(readPage(t, name)) {
			if slices.Contains(ruled(examplePage(t)), class) {
				t.Errorf("the page of docs/web.md and %s both rule .%s", name, class)
			}
		}
	}
}

func TestTheWebPageSaysWhichBoxIsAsTallAsItsRow(t *testing.T) {
	t.Parallel()

	claims := webPageSection(t, "### A claim beside its proof")
	said := regexp.MustCompile("`(\\.[a-z-]+)` is as tall as its row, by `(container-type: size)`").
		FindStringSubmatch(claims)

	if len(said) == 0 {
		t.Fatal("docs/web.md does not say which box is as tall as its row")
	}

	rule := regexp.MustCompile(`\n +` + regexp.QuoteMeta(said[1]) + ` \{[^}]* ` + said[2] + `;`)
	if !rule.MatchString(examplePage(t)) {
		t.Errorf("docs/web.md gives %s the rule %s, and its page does not", said[1], said[2])
	}
}

func TestAReaderIsToldWhichStylesLeaveNoWordAlone(t *testing.T) {
	t.Parallel()

	shown, want := view{context: "evidence", medium: "wide"}, make([]string, 0)
	for path := range shown.signedStyles() {
		if shown.drawnStyle(t, path)["text-wrap-style"] == "pretty" {
			want = append(want, className(path))
		}
	}

	slices.Sort(want)

	told := regexp.MustCompile("((?:`[a-z.-]+`(?:, | and | ))+)leave no short word alone")

	for name, text := range map[string]string{
		"docs/web.md": webPageSection(t, "## Text"), "CHANGELOG.md": changelog(t),
	} {
		words := told.FindString(strings.Join(strings.Fields(text), " "))
		if got := attributesIn(words, "`\\.([a-z-]+)`"); !slices.Equal(got, want) {
			t.Errorf("%s says that %q leave no word alone, want %q", name, got, want)
		}
	}
}

func TestTheWebPageNamesTheRulesOfThePageToCopy(t *testing.T) {
	t.Parallel()

	page, section := examplePage(t), webPageSection(t, "## Text")
	claims := webPageSection(t, "### A claim beside its proof")

	for _, rule := range attributesIn(section+claims, "`([a-z-]+: [a-z-]+)`") {
		if !strings.Contains(page, rule+";") {
			t.Errorf("docs/web.md speaks of %s, which its page does not hold", rule)
		}
	}

	boxes := attributesIn(claims, "`\\.([a-z]+(?:-box)?)`")
	if !slices.Equal(boxes, []string{"claim-box", "result"}) {
		t.Errorf("docs/web.md speaks of the classes %q, want the two of its page", boxes)
	}

	if !strings.Contains(claims, "`.type-proof` stands on `.result`") ||
		!strings.Contains(page, `<div class="result type-proof">`) {
		t.Error("docs/web.md or its page does not put .type-proof on .result")
	}

	const others = "h1, table, pre"
	if !strings.Contains(claims, "names `"+others+"`") ||
		strings.Count(page, others+" { margin-inline-start: ") != 2 {
		t.Errorf("docs/web.md or its page does not start %q on the line of the proofs", others)
	}

	const order = "@layer reset, armorer"

	if got := attributesIn(section, "`(@layer [^`]+)`"); !strings.Contains(page, order+";") ||
		!slices.Equal(got, []string{order + ", app;"}) {
		t.Errorf("docs/web.md orders the layers %q, and its page not as %s", got, order)
	}
}

func TestTheWebPageNamesTheColumnOfThePageToCopy(t *testing.T) {
	t.Parallel()

	own, sheet := attributesIn(examplePage(t), `(--[a-z-]+): `), readSheet(t)

	said := slices.DeleteFunc(attributesIn(webPageSection(t, aboutClaims), "`(--[a-z-]+)`"),
		func(property string) bool { return strings.Contains(sheet, " "+property+": ") })
	if !slices.Equal(own, []string{"--claims"}) || !slices.Equal(said, own) {
		t.Errorf("docs/web.md speaks of the columns %q, and its page has %q", said, own)
	}
}

func (seen sight) checkPage(t *testing.T, got *example) {
	t.Helper()

	start := got.Left + seen.startOfText(t, got.Room)
	for part, edge := range got.Starts {
		if math.Abs(edge-start) > 0.5 {
			t.Errorf("%+v: %s starts at %.1f px, want %.1f", seen, part, edge, start)
		}
	}

	if len(got.Proofs) != 3 || slices.Max(got.Proofs)-slices.Min(got.Proofs) > 0.5 {
		t.Errorf("%+v: the proofs are %v px wide, want three of one width", seen, got.Proofs)
	}

	if seen.medium == "sheet" {
		return
	}

	if got.Over > 0 {
		t.Errorf("%+v: a long path and a long command make the page %v px wider", seen, got.Over)
	}

	want := min(pixels(lengthsOf(t, seen.view())["page.widest"]), got.Room)
	if got.Body != want || math.Abs(2*got.Left+got.Body-got.Room) > 0.5 {
		t.Errorf("%+v: the page is %v px wide, from %v of %v", seen, got.Body, got.Left, got.Room)
	}
}

func (seen sight) checkResults(t *testing.T, got *example) {
	t.Helper()

	next := pixels(lengthsOf(t, seen.view())["space.next"])
	if len(got.Results) != 2 || math.Abs(got.Next-next) > 0.5 {
		t.Fatalf("%+v: %d results, %.1f px apart, want 2 and %v", seen, len(got.Results),
			got.Next, next)
	}

	first, second := got.Results[0], got.Results[1]
	if math.Abs(first.Height-second.Height) > 0.5 {
		t.Errorf("%+v: of two claims compared one is %.1f px high, the other %.1f", seen,
			first.Height, second.Height)
	}

	first.check(t, seen)
	second.check(t, seen)
}

func (seen sight) checkTable(t *testing.T, got *example) {
	t.Helper()

	air := 2 * pixels(lengthsOf(t, seen.view())["space.read-row"])
	if math.Abs(got.Row-air) > 0.5 {
		t.Errorf("%+v: a row is %.1f px higher than its lines, want %v", seen, got.Row, air)
	}

	if got.Rows != seen.isFolded(t) {
		t.Errorf("%+v: a value stands under its name: %t", seen, got.Rows)
	}

	wanted := got.Table + 2*pixels(lengthsOf(t, sight{medium: "narrow"}.view())["page.margin"])
	if fold := foldOfTheTable(t); seen.width == fold &&
		(wanted > float64(fold) || wanted <= float64(fold-rootSize)) {
		t.Errorf("%+v: the table wants a window of %.1f px, and folds under %d", seen, wanted, fold)
	}

	if !got.Rows && math.Abs(got.Figure-got.Head) > 0.5 {
		t.Errorf("%+v: the figures end at %.1f px, their head at %.1f", seen, got.Figure, got.Head)
	}
}

func (shown *result) check(t *testing.T, seen sight) {
	t.Helper()

	apart := pixels(lengthsOf(t, seen.view())["space.within"])

	isBeside := math.Abs(shown.Indent) > 0.5
	if isBeside != (seen.side == "end") || math.Abs(shown.Apart-apart) > 0.5 {
		t.Errorf("%+v: a claim is beside its proof: %t, and %.1f px from it, want %v",
			seen, isBeside, shown.Apart, apart)
	}

	isCentred := math.Abs(shown.Above+shown.Below) < 0.5
	isLevel := math.Max(math.Abs(shown.Above), math.Abs(shown.Below)) < 0.5

	if isBeside && !isCentred || seen.claims == "wide" && !isLevel {
		t.Errorf("%+v: a claim starts %.1f px under its proof and ends %.1f px under it",
			seen, shown.Above, shown.Below)
	}
}

func (seen sight) column(t *testing.T, window float64) float64 {
	t.Helper()

	lengths := lengthsOf(t, seen.view())
	most := pixels(lengths["page.claims"])

	if seen.medium == "sheet" {
		return most
	}

	room := min(window, pixels(lengths["page.widest"])) -
		2*seen.margin(t) - pixels(lengths["space.within"]) -
		pixels(lengths["page.measure"])

	return max(pixels(lengths["page.names"]), min(room, most))
}

func (seen sight) exampleParts(t *testing.T) map[string]string {
	t.Helper()

	shown := seen.view()
	parts, colors := make(map[string]string), shown.colors()

	for selector, path := range map[string]string{
		".claim-box>:first-child": "type.claim.3", ".result>:last-child": "type.proof",
		"body": "type.body", "button": "type.label", "h1": "type.title", "pre>code": "type.code",
		"td:last-child": "type.data", "th[scope]": "type.label", "th:last-child": "type.label",
	} {
		for property, value := range shown.forClaims(path, seen.claims).drawnStyle(t, path) {
			parts[selector+" "+property] = value
		}

		parts[selector+" color"] = colors[parts[selector+" color"]]
	}

	delete(parts, "button color")

	parts[".claim-box text-align"] = seen.side

	figures := "end"
	if seen.isFolded(t) {
		figures = "start"
	}

	for _, selector := range []string{"td:last-child", "th:last-child"} {
		parts[selector+" text-align"] = figures
	}

	for _, selector := range []string{"dd", "li", "p", "pre"} {
		parts[selector+" text-wrap-style"] = "pretty"
	}

	for _, selector := range []string{
		"[contenteditable]", ".type-title[contenteditable]", "textarea:disabled",
		".type-title:disabled", "textarea:enabled", "[contenteditable]>.type-body",
	} {
		parts[selector+" text-wrap-style"] = "stable"
	}

	return parts
}

func (seen sight) isFolded(t *testing.T) bool {
	t.Helper()

	return seen.medium != "sheet" && seen.width < foldOfTheTable(t)
}

func foldOfTheTable(t *testing.T) int {
	t.Helper()

	folds := attributesIn(examplePage(t), `@media screen and \(width < ([0-9]+)rem\) \{\s+tr `)
	if len(folds) != 1 {
		t.Fatalf("the table of docs/web.md folds under %q rem, want one width", folds)
	}

	width, err := strconv.Atoi(folds[0])
	if err != nil {
		t.Fatal(err)
	}

	return width * rootSize
}

func (seen sight) margin(t *testing.T) float64 {
	t.Helper()

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	from, to := pixels(lengths["window.seam"]), pixels(lengths["window.wide"])
	least := pixels(lengthsOf(t, sight{medium: "narrow"}.view())["page.margin"])
	grown := min(1, max(0, (float64(seen.width)-from)/(to-from)))

	return least + grown*(pixels(lengths["page.margin"])-least)
}

func (seen sight) readExample(
	t *testing.T, opened *browser.Browser, want map[string]string,
) example {
	t.Helper()

	script, err := os.ReadFile("testdata/browser/example.js")
	if err != nil {
		t.Fatal(err)
	}

	parts, err := json.Marshal(slices.Sorted(maps.Keys(want)))
	if err != nil {
		t.Fatal(err)
	}

	reading := fmt.Sprintf("readExample(%s)", parts)

	err = opened.Evaluate(string(script)+fmt.Sprintf(
		"document.documentElement.dataset.context = %q", seen.view().context,
	), nil)
	if err == nil && seen.medium == "sheet" {
		reading = "onPaper"
		err = errors.Join(
			opened.Evaluate(fmt.Sprintf("readOnPaper(%s)", parts), nil), opened.Print(),
		)
	}

	if err != nil {
		t.Fatal(err)
	}

	var got example

	err = opened.Evaluate(reading, &got)
	if err != nil {
		t.Fatal(err)
	}

	return got
}

func (seen sight) startOfText(t *testing.T, window float64) float64 {
	t.Helper()

	var start float64

	lengths := lengthsOf(t, seen.view())
	if seen.medium != "sheet" {
		start = seen.margin(t)
	}

	if seen.side == "end" {
		start += seen.column(t, window) + pixels(lengths["space.within"])
	}

	return start
}

func (seen sight) view() view {
	return view{"light", cmp.Or(seen.context, "evidence"), seen.medium, "full"}
}

func examplePage(t *testing.T) string {
	t.Helper()

	page := regexp.MustCompile("(?s)```html\n(<!doctype html>.*?)```").
		FindStringSubmatch(readWebPage(t))
	if page == nil {
		t.Fatal("docs/web.md gives no page to copy")
	}

	return page[1]
}

func exampleSite(t *testing.T) string {
	t.Helper()

	site := t.TempDir()

	err := os.CopyFS(filepath.Join(site, "fonts"), os.DirFS("../fonts"))
	if err != nil {
		t.Fatal(err)
	}

	for name, content := range map[string]string{
		"page.html": examplePage(t), "tokens/" + sheetFile: readSheet(t),
	} {
		name = filepath.Join(site, name)

		err = os.MkdirAll(filepath.Dir(name), 0o700)
		if err != nil {
			t.Fatal(err)
		}

		err = os.WriteFile(name, []byte(content), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}

	return filepath.Join(site, "page.html")
}

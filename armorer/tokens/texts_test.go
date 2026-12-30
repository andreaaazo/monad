// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package tokens

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

const longestLine = 80

type (
	// Written is a text of a page as the browser draws it, with the classes that name its style and
	// the longest line of its block.
	written struct {
		Style        map[string]string `json:"style"`
		Changes      string            `json:"changes"`
		Classes      string            `json:"classes"`
		Said         string            `json:"said"`
		Lines        []lined           `json:"lines"`
		Longest      int               `json:"longest"`
		IsCode       bool              `json:"code"`
		IsDrawn      bool              `json:"drawn"`
		IsUnderlined bool              `json:"underlined"`
	}
	// Lined is where one line of a text stands, inside the box of its block.
	lined struct {
		Bottom float64 `json:"bottom"`
		Left   float64 `json:"left"`
		Right  float64 `json:"right"`
		Top    float64 `json:"top"`
	}
	// Themed is a sight in one of the two themes.
	themed struct {
		sight

		isDark bool
	}
	// Mistake is a change to the page to copy, and how each fault said of it starts.
	mistake struct {
		old, now string
		want     []string
	}
)

func TestEachTextOfThePageToCopyFollowsThePageOfType(t *testing.T) {
	t.Parallel()

	address := fileAddress(t, exampleSite(t))
	opened := openPage(t, address, nil, 0)

	for _, seen := range textSights(t) {
		for _, fault := range seen.faultsOfTexts(t, opened, address) {
			t.Errorf("%+v: %s", seen, fault)
		}
	}
}

func TestEachMistakeInATextIsSeen(t *testing.T) {
	t.Parallel()

	site, page := exampleSite(t), examplePage(t)
	address := fileAddress(t, site)
	opened, seen := openPage(t, address, nil, 0), textSights(t)[0]

	for _, one := range slices.Concat(mistakesOfAStyle(), mistakesOfALine(), mistakesOfAPlace()) {
		if strings.Count(page, one.old) != 1 {
			t.Fatalf("the page to copy does not have %q once", one.old)
		}

		err := os.WriteFile(site, []byte(strings.Replace(page, one.old, one.now, 1)), 0o600)
		if err != nil {
			t.Fatal(err)
		}

		got := seen.faultsOfTexts(t, opened, address)
		if !slices.EqualFunc(got, one.want, strings.HasPrefix) {
			t.Fatalf("with %q the page has the faults %q, want %q", one.now, got, one.want)
		}
	}
}

func TestEachSightOfTheTextsSeesAMistakeThatNoOtherSees(t *testing.T) {
	t.Parallel()

	const (
		evidence = `[data-context="evidence"]`
		product  = `[data-context="product"]`
		table    = "    <table>\n"
	)

	sights := textSights(t)
	places := []string{
		"@media (width >= 75rem) { " + evidence + `[data-theme="light"] %s }`,
		"@media (width >= 75rem) { " + product + " %s }",
		`[data-context="brand"] %s`,
		`[data-theme="dark"] %s`,
		"@media (74rem < width < 75rem) { " + evidence + " %s }",
		"@media (74rem < width < 75rem) { " + product + " %s }",
		"@media (55rem < width < 56rem) { %s }",
		"@media (width < 23rem) { %s }",
		"@media print { %s }",
	}
	rules, texts := make([]string, 0, len(places)), make([]string, 0, len(places))

	if len(places) != len(sights) {
		t.Fatalf("%d sights have a mistake of their own, and the page is read in %d", len(places),
			len(sights))
	}

	for index, place := range places {
		rule := fmt.Sprintf(".sight-%d { letter-spacing: 1px; }", index)
		rules = append(rules, fmt.Sprintf(place, rule))
		texts = append(texts, fmt.Sprintf(`<p class="sight-%d">Sight %d</p>`, index, index))
	}

	site := exampleSite(t)
	page := strings.NewReplacer(
		table, strings.Join(texts, "")+table,
		"</head>", "<style>"+strings.Join(rules, " ")+"</style></head>",
	).Replace(examplePage(t))

	err := os.WriteFile(site, []byte(page), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	address := fileAddress(t, site)
	opened := openPage(t, address, nil, 0)

	for index, seen := range sights {
		want := []string{
			fmt.Sprintf(`"Sight %d" in type-body has letter-spacing 1px, want normal`, index),
		}
		if got := seen.faultsOfTexts(t, opened, address); !slices.Equal(got, want) {
			t.Errorf("%+v: the page has the faults %q, want %q", seen, got, want)
		}
	}
}

// AllowedStyles gives, for the class of each style, the values that each property may have.
func (seen *themed) allowedStyles(t *testing.T) map[string]map[string][]string {
	t.Helper()

	shown := seen.view()
	colors, styles := shown.colors(), make(map[string]map[string][]string)

	for path := range shown.signedStyles() {
		allowed := map[string][]string{
			"font-variant-caps": {"normal"}, "hyphens": {"manual"}, "text-align": {"start"},
			"text-transform": {"none"},
		}
		if path == "type.data" || path == "type.label" || strings.HasPrefix(path, claimGroup) {
			allowed["text-align"] = []string{"start", "end"}
		}

		for property, value := range shown.forClaims(path, seen.claims).drawnStyle(t, path) {
			allowed[property] = []string{value}
		}

		allowed["color"] = []string{colors[allowed["color"][0]]}
		for _, ink := range otherInks(path) {
			allowed["color"] = append(allowed["color"], colors[propertyName(ink)])
		}

		allowed["-webkit-text-fill-color"] = allowed["color"]

		delete(allowed, "text-wrap-style")

		styles[className(path)] = allowed
	}

	return styles
}

func (seen *themed) faultsOfTexts(t *testing.T, opened *browser.Browser, address string) []string {
	t.Helper()

	styles := seen.allowedStyles(t)
	faults, texts := make([]string, 0), seen.readTexts(t, opened, address, styles)

	for index := range texts {
		text := &texts[index]
		faults = append(faults, text.faults(styles)...)

		for _, other := range texts[index+1:] {
			if text.covers(&other) {
				faults = append(faults, fmt.Sprintf("%q covers %q", text.Said, other.Said))
			}
		}
	}

	return faults
}

func (seen *themed) readTexts(
	t *testing.T, opened *browser.Browser, address string, styles map[string]map[string][]string,
) []written {
	t.Helper()

	properties := make(map[string]bool)

	for _, allowed := range styles {
		for property := range allowed {
			properties[property] = true
		}
	}

	script, err := os.ReadFile("testdata/browser/texts.js")
	if err != nil {
		t.Fatal(err)
	}

	asked, err := json.Marshal(slices.Collect(maps.Keys(properties)))
	if err != nil {
		t.Fatal(err)
	}

	reading := fmt.Sprintf("readTexts(%s)", asked)

	err = errors.Join(
		opened.Open(address, seen.width),
		opened.Evaluate(string(script)+fmt.Sprintf(
			"Object.assign(document.documentElement.dataset, { context: %q, theme: %q })",
			seen.view().context, seen.view().theme,
		), nil),
	)
	if err == nil && seen.medium == "sheet" {
		reading = "textsOnPaper"
		err = errors.Join(
			opened.Evaluate(fmt.Sprintf("readTextsOnPaper(%s)", asked), nil), opened.Print(),
		)
	}

	if err != nil {
		t.Fatal(err)
	}

	var texts []written

	err = opened.Evaluate(reading, &texts)
	if err != nil {
		t.Fatal(err)
	}

	if len(texts) == 0 {
		t.Fatalf("%+v: the page has no text", seen)
	}

	return texts
}

func (seen *themed) view() view {
	shown := seen.sight.view()
	if seen.isDark {
		shown.theme = "dark"
	}

	return shown
}

func (text *written) covers(other *written) bool {
	for _, one := range text.Lines {
		for _, two := range other.Lines {
			if min(one.Right, two.Right)-max(one.Left, two.Left) > 0 &&
				min(one.Bottom, two.Bottom)-max(one.Top, two.Top) > 0 {
				return true
			}
		}
	}

	return false
}

func (text *written) faults(styles map[string]map[string][]string) []string {
	faults, allowed := make([]string, 0), styles[text.Classes]
	if allowed == nil {
		faults = append(faults, fmt.Sprintf("%q has the classes %q, want the one of its style",
			text.Said, text.Classes))
	}

	for _, property := range slices.Sorted(maps.Keys(allowed)) {
		if value := text.Style[property]; !slices.Contains(allowed[property], value) {
			faults = append(faults, fmt.Sprintf("%q in %s has %s %s, want %s", text.Said,
				text.Classes, property, value, strings.Join(allowed[property], " or ")))
		}
	}

	return slices.Concat(faults, text.faultsOfSight(), text.faultsOfWords())
}

func (text *written) faultsOfSight() []string {
	faults := make([]string, 0)

	if text.Changes != "" {
		faults = append(faults, fmt.Sprintf("%q is changed by %s", text.Said, text.Changes))
	}

	if !text.IsDrawn || slices.ContainsFunc(text.Lines, lined.isOutside) {
		faults = append(faults, fmt.Sprintf("%q is not in sight", text.Said))
	}

	if text.IsUnderlined {
		faults = append(faults, fmt.Sprintf("%q is underlined, and is no link", text.Said))
	}

	return faults
}

func (text *written) faultsOfWords() []string {
	faults := make([]string, 0)

	if text.IsCode {
		return faults
	}

	if text.Longest > longestLine {
		faults = append(faults, fmt.Sprintf("%q has a line of %d characters, want %d at most",
			text.Said, text.Longest, longestLine))
	}

	if strings.Contains(text.Said, "\u00ad") {
		faults = append(faults, fmt.Sprintf("%q has a soft hyphen", text.Said))
	}

	if strings.ContainsAny(text.Said, `"'`) {
		faults = append(faults, fmt.Sprintf("%q has a straight quotation mark", text.Said))
	}

	return faults
}

func (line lined) isOutside() bool {
	return line.Left < 0 || line.Top < 0
}

func textSights(t *testing.T) []themed {
	t.Helper()

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	seam, wide := int(pixels(lengths["window.seam"])), int(pixels(lengths["window.wide"]))

	return []themed{
		{medium: "wide", claims: "wide", width: wide},
		{context: "product", medium: "wide", claims: "wide", width: wide},
		{context: "brand", medium: "wide", claims: "wide", width: wide},
		{isDark: true, medium: "wide", claims: "wide", width: wide},
		{medium: "narrow", claims: "wide", width: wide - 1},
		{context: "product", medium: "narrow", claims: "wide", width: wide - 1},
		{medium: "narrow", claims: "narrow", width: seam - 1},
		{medium: "narrow", claims: "narrow", width: leastWindow},
		{medium: "sheet", claims: "sheet", width: wide},
	}
}

func added(text string, want ...string) mistake {
	const table = "    <table>\n"

	return mistake{old: table, now: text + "\n" + table, want: want}
}

func mistakesOfAStyle() []mistake {
	return []mistake{
		added(`<p style="font-size: 17px; line-height: 28px">Read</p>`,
			`"Read" in type-body has font-size 17px, want `,
			`"Read" in type-body has line-height 28px, want `),
		added(`<p style="line-height: 24px">Read</p>`,
			`"Read" in type-body has line-height 24px, want `),
		added(`<p style="font-weight: 500">Read</p>`,
			`"Read" in type-body has font-weight 500, want 400`),
		added(`<p style="letter-spacing: 1px">Read</p>`,
			`"Read" in type-body has letter-spacing 1px, want normal`),
		added(`<p style="font-family: Barlow">Read</p>`,
			`"Read" in type-body has font-family Barlow, want Inter, `),
		added(`<p style="font-style: italic">Read</p>`,
			`"Read" in type-body has font-style italic, want normal`),
		added(`<p style="text-align: justify">Read</p>`,
			`"Read" in type-body has text-align justify, want start`),
		added(`<p style="text-transform: uppercase">Read</p>`,
			`"Read" in type-body has text-transform uppercase, want none`),
		added(`<p style="font-variant-caps: small-caps">Read</p>`,
			`"Read" in type-body has font-variant-caps small-caps, want normal`),
		added(`<p style="-webkit-text-fill-color: red">Read</p>`,
			`"Read" in type-body has -webkit-text-fill-color rgb(255, 0, 0), want oklch(`),
		added(`<p style="text-align: end">Read</p>`,
			`"Read" in type-body has text-align end, want start`),
		added(`<p class="type-label" style="text-align: end">Read</p>`),
		added(`<p style="hyphens: auto">Read</p>`,
			`"Read" in type-body has hyphens auto, want manual`),
		added(`<p style="color: var(--color-text-secondary)">Read</p>`,
			`"Read" in type-body has -webkit-text-fill-color oklch(`,
			`"Read" in type-body has color oklch(`),
		added(`<p class="type-label" style="color: var(--color-text-secondary)">Read</p>`),
		added(`<p class="type-label" style="color: red">Read</p>`,
			`"Read" in type-label has -webkit-text-fill-color rgb(255, 0, 0), want oklch(`,
			`"Read" in type-label has color rgb(255, 0, 0), want oklch(`),
		added(`<h2>Read</h2>`, `"Read" has the classes "", want the one of its style`),
		added(`<h1>Read</h1><h3>Read</h3><h4>Read</h4><h5>Read</h5><h6>Read</h6>`+
			`<pre>Read</pre><p><button>Read</button><code>Read</code></p>`+
			`<table><tr><th>Read</th></tr></table>`,
			slices.Repeat([]string{`"Read" has the classes "", want `}, 9)...),
		added(`<h2 class="read type-heading">Read</h2>`),
		added(`<h2><b class="type-strong">Read</b></h2>`),
		added(`<p class="type-body type-label">Read</p>`,
			`"Read" has the classes "type-body type-label", want the one of its style`),
		added(`<p class="type-small">Read</p>`,
			`"Read" has the classes "type-small", want the one of its style`),
	}
}

func mistakesOfALine() []mistake {
	return []mistake{
		added(`<p><a href="#read" style="color: inherit">Read</a></p>`),
		added(
			`<p><a href="#read" style="color: inherit"><b class="type-strong">Read</b></a></p>`,
		),
		added(`<p><u>Read</u></p>`, `"Read" is underlined, and is no link`),
		added(`<p><u><b class="type-strong">Read</b></u></p>`,
			`"Read" is underlined, and is no link`),
		added(`<p>“It’s read”</p>`),
		added(`<p>"Read"</p>`, `"\"Read\"" has a straight quotation mark`),
		added(`<p>It's read</p>`, `"It's read" has a straight quotation mark`),
		added(`<p><code class="type-code">"it's"</code></p>`),
		added(`<p style="white-space: nowrap">` + strings.Repeat("m", 80) + `</p>`),
		added(`<p style="white-space: nowrap">` + "\n" + strings.Repeat("m", 80) + "\n</p>"),
		added(`<p style="white-space: nowrap">m<br>` + strings.Repeat("m", 80) + `</p>`),
		added(`<p style="white-space: nowrap">`+strings.Repeat("m", 81)+`</p>`,
			`"`+strings.Repeat("m", 81)+`" has a line of 81 characters, want 80 at most`),
		added(
			`<p style="white-space: nowrap">`+strings.Repeat("m", 40)+` <b class="type-strong">`+
				strings.Repeat("n", 40)+`</b></p>`,
			`"`+strings.Repeat("m", 40)+`" has a line of 81 characters, want 80 at most`,
			`"`+strings.Repeat("n", 40)+`" has a line of 81 characters, want 80 at most`,
		),
		added(`<p style="width: 30rem">` + strings.Repeat("read it ", 40) + `</p>`),
		added(`<p><code class="type-code">` + strings.Repeat("m", 90) + `</code></p>`),
		added(`<p>Read</p><p>Read</p>`),
	}
}

func mistakesOfAPlace() []mistake {
	const rule = "table { border-spacing: 0; }"

	return []mistake{
		added(`<p style="margin: -90px 0 0 36rem">Read</p>`,
			`"with the NixOS default, on the same machine. Median of 3\u00a0boots.`),
		{
			old: rule, now: rule + ` td { position: relative; left: -12rem; }`,
			want: []string{
				`"monados" covers "7.50\u00a0s"`, `"NixOS default" covers "15.20\u00a0s"`,
			},
		},
		added(`<p>re&shy;read</p>`, `"re\u00adread" has a soft hyphen`),
		added(`<p style="display: none">Read</p>`, `"Read" is not in sight`),
		added(`<p style="visibility: hidden">Read</p>`, `"Read" is not in sight`),
		added(`<p style="position: absolute; left: -1px">Read</p>`, `"Read" is not in sight`),
		added(`<p style="position: absolute; left: 0">Read</p>`),
		added(`<p style="position: absolute; top: -9px">Read</p>`, `"Read" is not in sight`),
		added(`<p style="filter: blur(1px); opacity: 0.5; rotate: 1deg; scale: 0.5; `+
			`transform: scale(2); zoom: 2">Read</p>`, `"Read" is changed by filter blur(1px), `+
			`opacity 0.5, rotate 1deg, scale 0.5, transform matrix(2, 0, 0, 2, 0, 0), zoom 2`),
		added(`<div style="opacity: 0.5"><p>Read</p></div>`,
			`"Read" is changed by opacity 0.5`),
	}
}

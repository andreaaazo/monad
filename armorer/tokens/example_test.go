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
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

type (
	example struct {
		Parts  map[string]string `json:"parts"`
		Above  float64           `json:"above"`
		Apart  float64           `json:"apart"`
		Below  float64           `json:"below"`
		Indent float64           `json:"indent"`
		Row    float64           `json:"row"`
		Width  float64           `json:"width"`
	}
	sight struct {
		medium string
		side   string
		width  int
	}
)

func TestThePageOfTheReadmeHoldsWithThePackageAlone(t *testing.T) {
	t.Parallel()

	lengths := lengthsOf(t, sight{medium: "wide"}.view())
	seam, wide := int(pixels(lengths["window.seam"])), int(pixels(lengths["window.wide"]))
	address := fileAddress(t, exampleSite(t))
	opened := openPage(
		t, address, map[string]string{"blink-settings": "preferredColorScheme=1"}, wide,
	)

	for _, seen := range []sight{
		{medium: "wide", side: "end", width: wide},
		{medium: "wide", side: "end", width: wide + 240},
		{medium: "narrow", side: "end", width: wide - 1},
		{medium: "narrow", side: "end", width: seam},
		{medium: "narrow", side: "start", width: seam - 1},
		{medium: "narrow", side: "start", width: 320},
		{medium: "sheet", side: "end", width: seam - 1},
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

		seen.check(t, &got)
	}
}

func TestThePageOfTheReadmeIsAsWideAsAPhone(t *testing.T) {
	t.Parallel()

	const phone = 390

	address := fileAddress(t, exampleSite(t))
	opened := openPage(t, address, nil, 0)

	var width int

	err := errors.Join(
		opened.OpenOnPhone(address, phone),
		opened.Evaluate("document.documentElement.clientWidth", &width),
	)
	if err != nil || width != phone {
		t.Errorf("the page is %d px wide on a phone of %d: %v", width, phone, err)
	}
}

func TestReadmeNamesTheRulesOfItsPage(t *testing.T) {
	t.Parallel()

	page, section := examplePage(t), readmeSection(t, "## Text in a web page")
	claims := readmeSection(t, "### A claim beside its proof")

	for _, rule := range attributesIn(section+claims, "`([a-z-]+: [a-z-]+)`") {
		if !strings.Contains(page, rule+";") {
			t.Errorf("README.md speaks of %s, which its page does not hold", rule)
		}
	}

	boxes := attributesIn(claims, "`\\.([a-z]+)`")
	if !slices.Equal(boxes, []string{"result", "value"}) {
		t.Errorf("README.md speaks of the classes %q, want the two of its page", boxes)
	}

	if !strings.Contains(claims, "`.type-proof` stands on `.result`") ||
		!strings.Contains(page, `<div class="result type-proof">`) {
		t.Error("README.md or its page does not put .type-proof on .result")
	}

	const order = "@layer reset, armorer"

	if got := attributesIn(section, "`(@layer [^`]+)`"); !strings.Contains(page, order+";") ||
		!slices.Equal(got, []string{order + ", app;"}) {
		t.Errorf("README.md orders the layers %q, and its page not as %s", got, order)
	}
}

func (seen sight) check(t *testing.T, got *example) {
	t.Helper()

	lengths := lengthsOf(t, seen.view())

	isBeside, apart := math.Abs(got.Indent) > 0.5, pixels(lengths["space.within"])
	if isBeside != (seen.side == "end") || math.Abs(got.Apart-apart) > 0.5 {
		t.Errorf("%+v: a claim is beside its proof: %t, and %.1f px from it, want %v",
			seen, isBeside, got.Apart, apart)
	}

	isCentred := math.Abs(got.Above+got.Below) < 0.5
	isLevel := math.Max(math.Abs(got.Above), math.Abs(got.Below)) < 0.5

	if isBeside && !isCentred || seen.medium == "wide" && !isLevel {
		t.Errorf("%+v: a claim starts %.1f px under its proof and ends %.1f px under it",
			seen, got.Above, got.Below)
	}

	if air := 2 * pixels(lengths["space.read-row"]); math.Abs(got.Row-air) > 0.5 {
		t.Errorf("%+v: a row is %.1f px higher than its line, want %v", seen, got.Row, air)
	}

	if seen.medium != "sheet" && got.Width > float64(seen.width) {
		t.Errorf("%+v: a long path and a long command make the page %v px wide", seen, got.Width)
	}
}

func (seen sight) exampleParts(t *testing.T) map[string]string {
	t.Helper()

	shown := seen.view()
	parts, colors := make(map[string]string), shown.colors()

	for selector, path := range map[string]string{
		".value>:first-child": "type.claim.3", ".result>:last-child": "type.proof",
		"body": "type.body", "button": "type.label", "h1": "type.title", "pre>code": "type.code",
		"td:last-child": "type.data", "th[scope]": "type.label", "th:last-child": "type.label",
	} {
		for property, value := range shown.drawnStyle(t, path) {
			parts[selector+" "+property] = value
		}

		parts[selector+" color"] = colors[parts[selector+" color"]]
	}

	delete(parts, "button color")

	parts[".value text-align"] = seen.side
	parts["th:last-child text-align"] = "start"

	for _, selector := range []string{
		".value>:first-child", ".result>:last-child", "td:last-child",
	} {
		parts[selector+" text-wrap-style"] = "pretty"
	}

	return parts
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

	err = opened.Evaluate(string(script), nil)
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

func (seen sight) view() view {
	return view{"light", "evidence", seen.medium, "full"}
}

func examplePage(t *testing.T) string {
	t.Helper()

	page := regexp.MustCompile("(?s)```html\n(<!doctype html>.*?)```").
		FindStringSubmatch(readReadme(t))
	if page == nil {
		t.Fatal("README.md gives no page to copy")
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

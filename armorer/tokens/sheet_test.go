// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package tokens

import (
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	property  = `--color-[a-z0-9-]+`
	sheetFile = "generated/armorer.css"
)

func TestTheGuideNamesPropertiesOfTheSheet(t *testing.T) {
	t.Parallel()

	named := regexp.MustCompile(property).FindAllString(readGuide(t), -1)
	if len(named) == 0 {
		t.Fatal("the guide names no property")
	}

	for _, name := range named {
		if !slices.Contains(propertyNames(), name) {
			t.Errorf("the guide names %s, which the sheet does not hold", name)
		}
	}
}

func TestTheTextsNameTheAttributesOfTheSheet(t *testing.T) {
	t.Parallel()

	const name = "`(data-[a-z-]+)`"

	page := readWebPage(t)
	want := attributesIn(readSheet(t), `\[(data-[a-z-]+)`)

	for place, got := range map[string][]string{
		"each release":              attributesIn(changelog(t), name),
		"the guide, each mention":   attributesIn(readGuide(t), name),
		"docs/web.md, in its table": attributesIn(page, "(?m)^\\| "+name+" \\|"),
	} {
		if !slices.Equal(got, want) {
			t.Errorf("%s names the attributes %q, the sheet has %q", place, got, want)
		}
	}
}

func TestSheetSetsNothingElse(t *testing.T) {
	t.Parallel()

	sheet := readSheet(t)

	for pattern, want := range map[string]string{
		`(?m)^ *([a-z][a-z-]*): `: "background-color, color, color-scheme, font-family, " +
			"font-size, font-style, font-variant-ligatures, font-variant-numeric, font-weight, " +
			"letter-spacing, line-height, overflow-wrap, print-color-adjust, text-box, text-fit, " +
			"text-wrap-mode, text-wrap-style",
		`(?m)^ *(.*) !important`: "color-scheme: only dark, color-scheme: only light",
		`(?m)^ *(@media.*) \{`: "@media print, @media screen and (width < 56rem), " +
			"@media screen and (width < 75rem)",
		`(?m)^ *(@supports.*) \{`: "@supports not (text-fit: shrink per-line-all)",
		`(@scope [^{]*) \{`: "@scope ([data-context=\"brand\"]), " +
			"@scope ([data-context=\"product\"]), @scope ([data-context])",
	} {
		if got := strings.Join(attributesIn(sheet, pattern), ", "); got != want {
			t.Errorf("%s finds %q, want %q", pattern, got, want)
		}
	}
}

func TestSheetHoldsTheRolesAndTheLengthsAlone(t *testing.T) {
	t.Parallel()

	declared := regexp.MustCompile(`(?m)^ *(--[^:]+):`).FindAllStringSubmatch(readSheet(t), -1)
	got := make([]string, 0, len(declared))

	for _, name := range declared {
		got = append(got, name[1])
	}

	slices.Sort(got)

	want := slices.Sorted(slices.Values(append(propertyNames(), lengthNames()...)))
	if !slices.Equal(slices.Compact(got), want) {
		t.Errorf("got %q, want %q", slices.Compact(got), want)
	}
}

func TestEachStyleOfAPageHasAClass(t *testing.T) {
	t.Parallel()

	const (
		name  = `[."](type-[a-z0-9-]+)`
		ruled = `(?m)(?:^|[ (])\.([a-z][a-z0-9-]*)`
		told  = "`\\.(type-[a-z0-9-]+)`"
	)

	want := classNames()
	page, changes := readWebPage(t), changelog(t)

	for place, got := range map[string][]string{
		"the sheet":                 attributesIn(readSheet(t), ruled),
		"the guide":                 attributesIn(readGuide(t), name),
		"docs/web.md, in its list":  attributesIn(itemOf(t, page, "The classes are"), told),
		"CHANGELOG.md":              attributesIn(changes, name),
		"CHANGELOG.md, in its list": attributesIn(itemOf(t, changes, "A class of the style"), told),
	} {
		if !slices.Equal(got, want) {
			t.Errorf("%s names the classes %q, want %q", place, got, want)
		}
	}
}

func TestTwoClassesTakeFromEveryOther(t *testing.T) {
	t.Parallel()

	lists := regexp.MustCompile(`:is\(([^)]*)\) \.(type-[a-z0-9-]+) \{`).
		FindAllStringSubmatch(readSheet(t), -1)
	if len(lists) != 2 {
		t.Fatalf("%d classes take from the text around them, want 2", len(lists))
	}

	for _, list := range lists {
		got := attributesIn(list[1], `\.(type-[a-z0-9-]+)`)
		want := slices.DeleteFunc(classNames(), func(name string) bool { return name == list[2] })

		if !slices.Equal(got, want) {
			t.Errorf("%s takes from %q, want %q", list[2], got, want)
		}
	}
}

func TestTheWebPageSaysWhatAClassTakesInsideAnother(t *testing.T) {
	t.Parallel()

	said := regexp.MustCompile("`.type-code` and `.type-strong` take ([^.]*)\\. " +
		"`.type-code` takes (its [a-z]+) too, and `.type-strong` (its [a-z]+),").
		FindStringSubmatch(itemOf(t, readWebPage(t), "Inside an element with another class, "))
	if said == nil {
		t.Fatal("docs/web.md does not say what a class takes inside another")
	}

	parts := strings.NewReplacer(
		"figures", "font-variant-numeric", "line", "line-height", "size", "font-size",
		"spacing", "letter-spacing", "weight", "font-weight",
	)
	inner := regexp.MustCompile(`(?s)\) \.type-(code|strong) \{\n(.*?)\}`)

	got := make(map[string][]string)
	for _, rule := range inner.FindAllStringSubmatch(readSheet(t), -1) {
		got[rule[1]] = attributesIn(rule[2], `([a-z-]+): inherit;`)
	}

	want := map[string][]string{
		"code":   attributesIn(parts.Replace(said[1]+" "+said[2]), `its ([a-z-]+)`),
		"strong": attributesIn(parts.Replace(said[1]+" "+said[3]), `its ([a-z-]+)`),
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("inside another class the sheet takes %q, docs/web.md says %q", got, want)
	}
}

func TestTheWebPageLinksBothFilesOfAText(t *testing.T) {
	t.Parallel()

	got := attributesIn(webPageSection(t, "## Text"), `\]\(([^)]+\.css)\)`)
	if want := []string{"../fonts/fonts.css", "../tokens/" + sheetFile}; !slices.Equal(got, want) {
		t.Errorf("docs/web.md links %q for a text, want %q", got, want)
	}
}

func TestBrandWritesEveryRoleButTheOneTheWebPageNames(t *testing.T) {
	t.Parallel()

	named := regexp.MustCompile("but for `(" + property + ")`").FindStringSubmatch(readWebPage(t))
	if named == nil {
		t.Fatal("docs/web.md names no role that Brand leaves out")
	}

	block := regexp.MustCompile(`(?s)print-color-adjust: exact;\n.*?\}`).FindString(readSheet(t))
	written := regexp.MustCompile(property).FindAllString(block, -1)
	slices.Sort(written)

	want := slices.DeleteFunc(propertyNames(), func(name string) bool {
		return name == named[1]
	})
	if !slices.Equal(written, want) {
		t.Errorf("Brand writes %q, want %q", written, want)
	}
}

func TestPaperInksTheRolesTheWebPageNames(t *testing.T) {
	t.Parallel()

	words := regexp.MustCompile(
		"(?s)- The four states, (.*?), print in the ink of the text.*?That ink is the `(.*?)`",
	).FindStringSubmatch(readWebPage(t))
	if words == nil {
		t.Fatal("docs/web.md does not name the roles that paper inks, and their ink")
	}

	named := regexp.MustCompile(property).FindAllString(words[1], -1)
	slices.Sort(named)

	inked := make([]string, 0, len(named))

	for _, line := range regexp.MustCompile(`(`+property+`): var\(`+words[2]+`\);`).
		FindAllStringSubmatch(readSheet(t), -1) {
		inked = append(inked, line[1])
	}

	if len(named) == 0 || !slices.Equal(inked, named) {
		t.Errorf("paper inks %q, docs/web.md names %q", inked, named)
	}
}

func TestTheWebPageGivesAPartTheInkOfTheSheet(t *testing.T) {
	t.Parallel()

	inks := regexp.MustCompile(`--color-state-.*: var\(.*;`)

	got, want := inks.FindAllString(webPageRules(t), -1), inks.FindAllString(readSheet(t), -1)
	if len(want) != 4 || !slices.Equal(got, want) {
		t.Errorf("docs/web.md gives the states of a part %q, the sheet %q", got, want)
	}
}

func TestTheRulesOfTheWebPageDrawTheseLinesAlone(t *testing.T) {
	t.Parallel()

	want := []string{
		"border: var(--edge-rest) solid var(--color-border-control)",
		"border-color: var(--color-border-control-pressed)",
		"outline: var(--edge-attention) solid var(--color-focus-ring)",
		"outline-offset: var(--edge-focus-gap)",
		"border: var(--edge-rest) var(--edge-disabled) var(--color-border-control-disabled)",
		"border-color: GrayText",
		"border: var(--mark-ring) solid CanvasText",
	}

	got := regexp.MustCompile(`(border|outline|box-shadow)[a-z-]*: [^;]+`).
		FindAllString(webPageRules(t), -1)
	if !slices.Equal(got, want) {
		t.Errorf("the rules of docs/web.md draw the lines %q, want %q", got, want)
	}
}

func TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone(t *testing.T) {
	t.Parallel()

	checkWebPageSays(t, "After the link, this rule keeps the ground of the part on paper")
	checkWebPageSays(t, "the page behind a `<dialog>` that `showModal()` opens")
	checkWebPageSays(t, "A dialog opened in another way gets no veil")

	const want = "@media print, @media screen and (forced-colors: active), " +
		"@media print and (forced-colors: active), @layer armorer.paper, @media print, " +
		"@media screen and (width < 56rem)"

	conditions := regexp.MustCompile(`@[^{;]*[^{; ]`).FindAllString(webPageRules(t), -1)
	if got := strings.Join(conditions, ", "); got != want {
		t.Errorf("the rules of docs/web.md hold under %q, want %q", got, want)
	}

	const selectors = ".button:active, .button:disabled, .button:disabled, .field::placeholder, " +
		".field:disabled, .field:disabled, .filled:active, .filled:focus-visible, " +
		".filled:hover, .wide-table::before, .wide-table::before, :root ::selection, " +
		"[data-context=\"product\"], dialog:modal::backdrop, dialog:modal::backdrop"

	var found []string

	opening := regexp.MustCompile(`([^{};]+)\{`)
	for _, rule := range opening.FindAllStringSubmatch(webPageRules(t), -1) {
		for selector := range strings.SplitSeq(rule[1], ",") {
			selector = strings.TrimSpace(selector)
			if strings.ContainsAny(selector, ":[") && !strings.HasPrefix(selector, "@") {
				found = append(found, selector)
			}
		}
	}

	slices.Sort(found)

	if got := strings.Join(found, ", "); got != selectors {
		t.Errorf("the rules of docs/web.md draw %q, want %q", got, selectors)
	}
}

func TestSheetOrdersItsLayersAndPrefersLight(t *testing.T) {
	t.Parallel()

	for _, line := range []string{
		"\n@layer armorer.theme, armorer.context;\n",
		"\n  :root {\n    color-scheme: only light dark;\n",
	} {
		if strings.Count(readSheet(t), line) != 1 {
			t.Errorf("not once: %q", line)
		}
	}
}

func TestTheWebPageSaysWhichClassesOfForcedColorsAreYours(t *testing.T) {
	t.Parallel()

	section := webPageSection(t, "### In forced colors")
	told := webPageSection(t, "### Links and native controls") + readSheet(t)
	rules := regexp.MustCompile("```css.*?```").FindString(section)

	list := regexp.MustCompile("((?:`[^`]+`(?:, | and ))*`[^`]+`) are classes of your own").
		FindString(section)
	got := attributesIn(list, "`\\.([a-z-]+)`")
	want := slices.DeleteFunc(attributesIn(rules, `\.([a-z-]+)`), func(class string) bool {
		return regexp.MustCompile(`\.` + class + `\b`).MatchString(told)
	})

	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("docs/web.md says that %q are of the reader, its rule takes %q", got, want)
	}
}

func className(path string) string {
	return strings.TrimPrefix(propertyName(path), "--")
}

func classNames() []string {
	styles := view{context: "evidence", medium: "wide"}.signedStyles()
	names := make([]string, 0, len(styles))

	for path := range styles {
		names = append(names, className(path))
	}

	slices.Sort(names)

	return names
}

func propertyName(path string) string {
	return "--" + strings.ReplaceAll(roleName(path), ".", "-")
}

func propertyNames() []string {
	paths := signedRolePaths()
	names := make([]string, 0, len(paths))

	for _, path := range paths {
		names = append(names, propertyName(path))
	}

	slices.Sort(names)

	return names
}

func readSheet(t *testing.T) string {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS("."), sheetFile)
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func checkWebPageSays(t *testing.T, words string) {
	t.Helper()

	if !strings.Contains(strings.Join(strings.Fields(readWebPage(t)), " "), words) {
		t.Fatalf("docs/web.md does not say: %s", words)
	}
}

func webPageKeptStates(t *testing.T) string {
	t.Helper()

	checkWebPageSays(t, "after the link, inside `@layer armorer.paper` and `@media print`, on "+
		"`:root` and `[data-context=\"brand\"]`, with the lines of the four states that "+
		"hold `light-dark()` in `armorer.css`")

	states := regexp.MustCompile(`--color-state-.*light-dark\(.*;`).FindAllString(readSheet(t), -1)
	if len(states) != 4 {
		t.Fatalf("the sheet has the states %q with light-dark(), want four", states)
	}

	return `@layer armorer.paper { @media print { :root, [data-context="brand"] { ` +
		strings.Join(states, " ") + " } } }"
}

func webPageLayers(t *testing.T) string {
	t.Helper()

	order := regexp.MustCompile("`(@layer [^`]*\\bapp\\b[^`]*;)`").
		FindStringSubmatch(readWebPage(t))
	if order == nil {
		t.Fatal("docs/web.md orders no layer named app")
	}

	return order[1]
}

func webPageRules(t *testing.T) string {
	t.Helper()

	blocks := regexp.MustCompile("(?s)```css\n(.*?)```").FindAllStringSubmatch(readWebPage(t), -1)

	rules := make([]string, 0, len(blocks))
	for _, block := range blocks {
		rules = append(rules, block[1])
	}

	return strings.Join(rules, "\n")
}

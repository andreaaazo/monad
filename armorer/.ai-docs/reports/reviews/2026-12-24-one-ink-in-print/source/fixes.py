# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys

root = sys.argv[1]


def edit(p, *pairs):
    t = open(f"{root}/{p}").read()
    for a, b in pairs:
        assert t.count(a) == 1, (p, a, t.count(a))
        t = t.replace(a, b)
    open(f"{root}/{p}", "w").write(t)


p = f"{root}/README.md"
t = open(p).read()
a = t.index("- A PDF that a browser makes is a print too")
b = t.index("- The margins of a Brand page")
t = (
    t[:a]
    + """- A PDF that a browser makes is a print too, that of a slide included: its states take the ink
  of the text. To keep their colours there, those of the light theme and of Brand, set them
  again in the document of the slides alone: after the link, inside `@layer armorer.paper` and
  `@media print`, on `:root` and `[data-context="brand"]`, with the four lines of `armorer.css`
  that hold `light-dark()`. Copy them again when the changelog changes one.
"""
    + t[b:]
)
a = t.index("A part of the page that sets its own ink")
b = t.index("## Proposed first trial")
t = (
    t[:a]
    + """A part of the page with a ground and an ink of its own, `--color-text-primary`, sets its four
states too, beside them: on a screen, and in a PDF that keeps their colours, those of the theme
cannot be read on a ground of the other scheme. On paper this rule keeps the ground, and gives
the ink to each state that the part does not set. Here `.part` is that part:

```css
@layer armorer.paper {
  @media print {
    .part {
      print-color-adjust: exact;
      --color-state-error: var(--color-text-primary);
      --color-state-info: var(--color-text-primary);
      --color-state-success: var(--color-text-primary);
      --color-state-warning: var(--color-text-primary);
    }
  }
}
```

"""
    + t[b:]
)
open(p, "w").write(t)
edit(
    "tokens/testdata/browser/page.html",
    (
        "        border: 1px solid var(--color-state-error);\n",
        "        --color-state-warning: rgb(1, 2, 3);\n        border: 1px solid var(--color-state-error);\n",
    ),
    (
        '    <style id="rules"></style>\n',
        '    <style>@layer armorer.theme { .part { print-color-adjust: economy; } }</style>\n    <style id="rules"></style>\n',
    ),
)
edit(
    "tokens/testdata/browser/page.js",
    (
        '    const keptOnPaper = lookWith(asked.get("kept"));\n',
        '    rules.textContent = asked.get("kept");\n    const keptOnPaper = lookWith(":root { --color-state-error: rgb(1, 2, 3) }");\n',
    ),
)
edit(
    "tokens/browser_test.go",
    (
        """	parts[".part border-color"] = "rgb(7, 8, 9)"

	for _, state := range []string{"error", "info", "success", "warning"} {""",
        """	parts[".part border-color"] = "rgb(7, 8, 9)"
	parts[".part print-color-adjust"] = "exact"

	for _, state := range []string{"error", "info", "success"} {""",
    ),
    (
        """		".part>.warning color":                     "--color-state-warning",
""",
        """		".part>.warning color":                     "rgb(1, 2, 3)",
		".part print-color-adjust":                 "economy",
""",
    ),
    (
        """	for _, shown := range seen.KeptOnPaper {
		want := shown.onPaper()
		want.medium = "wide"

		shown.checkRoles(t, "on paper", want)
	}
""",
        """	checkWritten(t, seen.KeptOnPaper)

	for _, shown := range seen.KeptOnPaper {
		want := shown.onPaper()
		want.medium = "wide"

		if shown.Section.Context != "brand" {
			if got := shown.Colors["--color-state-error"]; got != "rgb(1, 2, 3)" {
				t.Errorf("%s: the error of a product is %s", shown.place("on paper"), got)
			}

			shown.Colors["--color-state-error"] = want.colors()["--color-state-error"]
		}

		shown.checkRoles(t, "on paper", want)
	}
""",
    ),
    (
        """	for _, shown := range seen.InkedOnPaper {
""",
        """	checkWritten(t, seen.InkedOnPaper)

	for _, shown := range seen.InkedOnPaper {
""",
    ),
    (
        """func (shown view) colors() map""",
        """func checkWritten(t *testing.T, looks []*look) {
	t.Helper()

	layered := 0

	for _, shown := range looks {
		if strings.Contains(shown.Product, "@layer app {") {
			layered++
		}
	}

	if layered != 12 {
		t.Errorf("got %d combinations with a product in a layer, want 12", layered)
	}
}

func (shown view) colors() map""",
    ),
)
edit("tokens/browser_test.go", ('\t"slices"\n', '\t"slices"\n\t"strings"\n'))
p = f"{root}/tokens/sheet_test.go"
t = open(p).read()
a = t.index("	const told =")
b = t.index("	if !strings.Contains(strings.Join(strings.Fields(readReadme")
t = (
    t[:a]
    + """	const told = "inside `@layer armorer.paper` and `@media print`, on `:root` and " +
		"`[data-context=\\"brand\\"]`, with the four lines of `armorer.css` that hold `light-dark()`"

"""
    + t[b:]
)
a = t.index("""	root := regexp.MustCompile(`(?s):root \\{""")
b = t.index("func readmeLayers")
t = (
    t[:a]
    + """	states := regexp.MustCompile(`--color-state-.*light-dark\\(.*;`).FindAllString(readSheet(t), -1)
	if len(states) != 4 {
		t.Fatalf("the sheet has the states %q with light-dark(), want four", states)
	}

	return `@layer armorer.paper { @media print { :root, [data-context="brand"] { ` +
		strings.Join(states, " ") + " } } }"
}

func TestReadmeRulesHoldTheirConditions(t *testing.T) {
	t.Parallel()

	got := regexp.MustCompile(`@media [^{]*`).FindAllString(readmeRules(t), -1)
	want := []string{
		"@media screen and (forced-colors: active) ", "@media print and (forced-colors: active) ",
		"@media print ",
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

"""
    + t[b:]
)
open(p, "w").write(t)

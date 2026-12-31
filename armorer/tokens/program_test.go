// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const programPage = "docs/program.md"

func TestAProgramIsToldTheSizeOfEachUnit(t *testing.T) {
	t.Parallel()

	unit := membersInSchema(t, "length", "unit")["unit"]
	sizes := map[any]string{
		"px": "\\bpx`?(:| as) .*CSS counts it, the `?dp`? of Android and the `?pt`? of iOS, " +
			"never (as )?one of the display: on a display of scale (\\S+), 16 px take (\\S+) " +
			"of its pixels\\. .* the canvas, on a sheet 1/96 of an inch\\.",
		"rem": "\\brem`?(:| as) 16 px, enlarged as the system of the reader enlarges a text of " +
			"that size\\b.* [Nn]ever (as )?the size of the font of the system\\b",
	}

	for _, name := range unit.Enum {
		for _, words := range []string{unit.Description, rowOfMember(t, "fontSize")} {
			size, known := sizes[name]
			told := regexp.MustCompile(size).FindStringSubmatch(words)

			if !known || len(told) == 0 {
				t.Errorf("%q does not give the size of a %v", words, name)
			} else if name == "px" && !slices.Equal(told[3:], []string{"2", "32"}) {
				t.Errorf("%q does not count 16 px on a display of scale 2", words)
			}
		}
	}
}

func TestAProgramIsToldTheSizeOfARemInEachCase(t *testing.T) {
	t.Parallel()

	const root = 16.0

	size := stylesOf(t, view{"light", "evidence", "wide", "full"})["type.body"].size
	schema := numbersTold(
		t, membersInSchema(t, "length", "unit")["unit"].Description,
		`For (\S+) rem: where the system has one number for every text, as (\S+), (\S+) px, `+
			`never rounded; where it has none, (\S+) px; where it enlarges each size .* give it `+
			`(\S+) and draw .*; where the toolkit has already enlarged .*, (\S+) px\.`,
	)
	want := []float64{size / root, 1.5, size * 1.5, size, size, size}

	if !slices.Equal(schema, want) {
		t.Errorf("the schema of the views gives a rem the sizes %v, want %v", schema, want)
	}

	page := numbersTold(
		t, pageOfTheStyles(t),
		"For the (\\S+) `rem` of `type.body` in a window: - where the system has one number .*, "+
			`multiply by it: at (\S+) the size is (\S+) px, and at (\S+) it is (\S+), `+
			`never rounded; - where it has none, .* the size is (\S+) px; `+
			`- where it enlarges each size .*, `+
			`as Android from 14, iOS and Windows do, give it (\S+) and draw .*: `+
			`at its scale of (\S+), Android gives (\S+) for (\S+) and (\S+) for (\S+); `+
			`- where the toolkit has already enlarged .*, `+
			`the size is (\S+) px, and a window is wide from (\S+) of its pixels`,
	)
	wide := lengthsOf(t, view{"light", "evidence", "wide", "full"})["window.wide"].Value
	want = []float64{
		size / root, 1.5, size * 1.5, 1.25, size * 1.25, size, size,
		2, 30, size, 100, 100, size, wide * root,
	}

	if !slices.Equal(page, want) {
		t.Errorf("docs/program.md gives a rem the sizes %v, want %v", page, want)
	}
}

func TestAProgramIsToldTheShareOfTheSpace(t *testing.T) {
	t.Parallel()

	for name, told := range map[string][]float64{
		"the schema of the views": numbersTold(
			t, membersInSchema(t, "style", "letterSpacing")["letterSpacing"].Description,
			`and is never enlarged by itself: (\S+) px on letters of (\S+) px is (\S+) px `+
				`on the same letters drawn at (\S+)\.`,
		),
		"the row of docs/program.md": numbersTold(
			t, rowOfMember(t, "letterSpacing"),
			"and is never enlarged by itself: the (-\\S+) px of `type.claim.3` in a wide window, "+
				`on letters of (\S+) px, are (\S+) px where those letters are drawn at (\S+)\.`,
		),
	} {
		if drawn := told[0] / told[1] * told[3]; math.Abs(drawn-told[2]) > 1e-9 {
			t.Errorf("%s gives a space of %v, its share is %v", name, told[2], drawn)
		}
	}

	claim := stylesOf(t, view{"light", "evidence", "wide", "full"})["type.claim.3"]

	want := fmt.Sprintf("the %v px of `type.claim.3` in a wide window, on letters of %v px, ",
		claim.tracking, claim.size)
	if row := rowOfMember(t, "letterSpacing"); !strings.Contains(row, want) {
		t.Errorf("docs/program.md does not measure %q in %q", want, row)
	}
}

func TestAProgramIsToldEachRuleWhole(t *testing.T) {
	t.Parallel()

	style := membersInSchema(t, "style", "fontFamily", "fontSize", "ligatures")
	optical := `\bopsz\b[^.]* in px\b`

	for name, rule := range map[string]struct{ words, form string }{
		"the family of a font, in the schema": {
			style["fontFamily"].ItemsArray[0].Description,
			`: the name 16 of OpenType, or the name 1 where there is no 16\.`,
		},
		"the axis opsz, in the schema":      {style["fontSize"].Description, optical},
		"the axis opsz, in docs/program.md": {rowOfMember(t, "fontSize"), optical},
		"the features off, in the schema": {
			style["ligatures"].Description,
			`: .* with the features liga and calt off\. With no member, .* but for the feature ` +
				`liga where letterSpacing is not 0\.`,
		},
		"the features off, in docs/program.md": {
			rowOfMember(t, "ligatures"),
			"^`none` turns off the features `liga` and `calt`: .* Without it, leaves them on, " +
				"but for `liga` where `letterSpacing` is not 0:",
		},
		"the scale of GTK 3": {
			pageOfTheStyles(t),
			fmt.Sprintf("in GTK 3, is `gtk-xft-dpi` over %d, and 1 where it is -1\\.", 96*1024),
		},
	} {
		if !regexp.MustCompile(rule.form).MatchString(rule.words) {
			t.Errorf("%s is not told by %q: %q", name, rule.form, rule.words)
		}
	}
}

func TestAProgramIsToldWhereEachValueStands(t *testing.T) {
	t.Parallel()

	style := membersInSchema(t, "style", "ink", "letterSpacing", "lineHeight")
	page := pageOfTheStyles(t)

	for name, rule := range map[string]struct{ words, form string }{
		"the ink, in the schema": {
			style["ink"].Description, `a name in the tokens of the same view\b`,
		},
		"the ink, in docs/program.md": {rowOfMember(t, "ink"), "in the `tokens` of the same view:"},
		"a member that is not held": {
			page, `take every member of it, and nothing from another view\.`,
		},
		"the space, in the schema": {
			style["letterSpacing"].Description, `after each letter, with its unit;`,
		},
		"the line, in the schema": {
			style["lineHeight"].Description,
			`in font sizes: .* Never a multiple of the line that the font asks for\.`,
		},
		"a face in WOFF2": {page, `Pango, .* skips such a file, .* Unpack it to TTF first`},
	} {
		if !regexp.MustCompile(rule.form).MatchString(rule.words) {
			t.Errorf("%s is not told by %q: %q", name, rule.form, rule.words)
		}
	}
}

func TestAProgramIsToldWhatAToolkitLeavesOut(t *testing.T) {
	t.Parallel()

	style := membersInSchema(
		t, "style", "figures", "fontSize", "fontWeight", "ligatures", "lineHeight", "trim",
	)

	for member, names := range map[string][]string{
		"figures":    {"tnum", "pnum"},
		"fontSize":   {"opsz"},
		"fontWeight": {"wght"},
		"ligatures":  {"liga", "calt"},
		"lineHeight": {"ascent", "descent", "hhea"},
		"trim":       {"capitals", "first", "last"},
	} {
		for _, name := range names {
			word := regexp.MustCompile(`\b` + name + `\b`)

			if !word.MatchString(style[member].Description) {
				t.Errorf("the schema of the views does not name %s in %s", name, member)
			}

			if !word.MatchString(rowOfMember(t, member)) {
				t.Errorf("docs/program.md does not name %s in the row of %s", name, member)
			}
		}
	}
}

func TestAProgramIsToldTheFeatureOfEachKindOfFigures(t *testing.T) {
	t.Parallel()

	figures := membersInSchema(t, "style", "figures")["figures"]

	for _, words := range []string{figures.Description, rowOfMember(t, "figures")} {
		for value, want := range map[string]string{"tabular": "tnum", "proportional": "pnum"} {
			after := regexp.MustCompile(value + `.*?\b([tp]num)\b`).FindStringSubmatch(words)
			if len(after) == 0 || after[1] != want {
				t.Errorf("%q does not give %s the feature %s", words, value, want)
			}
		}
	}
}

func TestThePageOfAProgramGivesTheValuesOfEachMember(t *testing.T) {
	t.Parallel()

	style := membersInSchema(t, "style", "figures", "fontWeight", "ligatures", "trim", "wrap")
	style["fontSize"] = membersInSchema(t, "length", "unit")["unit"]

	for _, member := range []string{"fontFamily", "ink", "letterSpacing", "lineHeight"} {
		style[member] = &jsonschema.Schema{}
	}

	for member, features := range map[string][]string{
		"figures": {"tnum", "pnum"},
		"fontFamily": {
			"Inter", "Inter Variable", "fonts/", "fonts/barlow/Barlow-Medium.woff2",
			"fonts/fonts.css",
		},
		"fontSize": {"dp", "opsz", "pt"}, "fontWeight": {"wght"}, "ink": {"tokens"},
		"letterSpacing": {"type.claim.3"},
		"ligatures":     {"liga", "liga", "calt", "calt", "letterSpacing"},
		"lineHeight":    {"QTextDocument", "hhea", "type.nameplate"}, "trim": nil, "wrap": nil,
	} {
		want := slices.Clone(features)
		for _, value := range valuesOf(style[member]) {
			want = append(want, fmt.Sprint(value))
		}

		slices.Sort(want)

		if got := namesInQuotes(rowOfMember(t, member)); !slices.Equal(got, want) {
			t.Errorf("docs/program.md gives %s the names %q, want %q", member, got, want)
		}
	}
}

func TestThePageOfAProgramNamesWhatOneMeets(t *testing.T) {
	t.Parallel()

	section := pageOfTheStyles(t)
	for member := range membersInSchema(t, "style") {
		section = strings.Replace(section, "| `"+member+"` | "+rowOfMember(t, member), "", 1)
	}

	want := []string{
		"devicePixelRatio", "gtk-xft-dpi", "input", "layout.canvas.height", "layout.canvas.width",
		"org.gnome.desktop.interface",
		"page.claims", "page.margin", "page.measure", "page.names", "rem", "rem", "space.within",
		"text-scaling-factor", "tokens/", "tokens/medium/", "type.body", "type.body",
	}
	if got := namesInQuotes(section); !slices.Equal(got, want) {
		t.Errorf("docs/program.md tells a program the names %q, want %q", got, want)
	}
}

func TestThePageOfAProgramTellsWhoTakesWhichNameOfAFace(t *testing.T) {
	t.Parallel()

	const form = "`%s` is for a program that loads the files: a page takes `%s`"

	want := make([]string, 0, 1)

	for name, family := range facesOfTheViews() {
		if family[0] != name {
			want = append(want, fmt.Sprintf(form, family[0], name))
		}
	}

	slices.Sort(want)

	said := regexp.MustCompile(strings.ReplaceAll(form, "%s", "[^`]+"))
	if got := said.FindAllString(rowOfMember(t, "fontFamily"), -1); !slices.Equal(got, want) {
		t.Errorf("docs/program.md says %q, want %q", got, want)
	}
}

func TestThePageOfAProgramNamesTheFileOfEachWeightOfBarlow(t *testing.T) {
	t.Parallel()

	files := map[dtcg.FontWeight]string{500: "fonts/barlow/Barlow-Medium.woff2"}
	row := rowOfMember(t, "fontFamily")
	named := regexp.MustCompile(`\]\(\.\./(fonts/barlow/[^)]+)\).* reports (\d+) `).
		FindStringSubmatch(row)

	for _, face := range signedFaces() {
		want := []string{files[face.weight], strconv.Itoa(int(face.weight))}
		if face.family[0] == "Barlow" && (len(named) == 0 || !slices.Equal(named[1:], want)) {
			t.Errorf("docs/program.md loads %q for the weights of Barlow, want %q", named, want)
		}
	}
}

func TestThePageOfAProgramSaysWhichViewsHoldAStyleMore(t *testing.T) {
	t.Parallel()

	page := pageOfTheStyles(t)

	for _, shown := range views() {
		want := len(view{"light", "evidence", "wide", "full"}.signedStyles())
		if strings.Contains(page, "those of a "+shown.medium+" one more. ") {
			want++
		}

		if got := len(shown.signedStyles()); got != want {
			t.Errorf("%+v holds %d styles, docs/program.md says %d", shown, got, want)
		}
	}
}

func TestThePageOfAProgramPutsTheLettersInTheirLine(t *testing.T) {
	t.Parallel()

	const (
		barlowAscent, barlowDescent = 1.0, 0.2
		interHeight                 = (1984.0 + 494.0) / 2048.0
	)

	styles := stylesOf(t, view{"light", "evidence", "wide", "full"})
	body, name := styles["type.body"], styles["type.nameplate"]
	ascent := name.size * barlowAscent
	stands := (name.line-name.size*(barlowAscent+barlowDescent))/2 + ascent

	for _, want := range []string{
		" at the ascent of the font plus half of what the height has over the ascent and the " +
			"descent together, ",
		fmt.Sprintf(" a line of %.0f px becomes one of %.0f. ",
			body.line, body.line*interHeight),
		fmt.Sprintf(" at %.1f px of the %.0f of `type.nameplate` in a wide window. ",
			stands, name.line),
		fmt.Sprintf(" QML at the ascent, %.0f px, and `QTextDocument` at four fifths of the "+
			"height, %.0f.", ascent, name.line*4/5),
	} {
		if row := rowOfMember(t, "lineHeight"); !strings.Contains(row, want) {
			t.Errorf("docs/program.md does not measure %q in %q", want, row)
		}
	}
}

func TestThePageOfAProgramGivesTheSizeOfEachCanvas(t *testing.T) {
	t.Parallel()

	told := numbersTold(
		t, pageOfTheStyles(t),
		`A canvas is (\S+) by (\S+) px for a slide, (\S+) by (\S+) for a cover and `+
			`(\S+) by (\S+) for a page of A4 `,
	)
	want := make([]float64, 0, len(told))

	for _, medium := range []string{"slide", "cover", "sheet"} {
		lengths := lengthsOf(t, view{"light", "evidence", medium, "full"})
		want = append(want,
			lengths["layout.canvas.width"].Value, lengths["layout.canvas.height"].Value)
	}

	if !slices.Equal(told, want) {
		t.Errorf("docs/program.md gives the canvases %v, the tokens %v", told, want)
	}
}

func TestThePageAndTheChangelogNameEachMemberOfAColor(t *testing.T) {
	t.Parallel()

	members := slices.Collect(maps.Keys(membersInSchema(t, "color")))
	page := pageOfTheViews(t)

	want := append([]string{
		"tokens/generated/armorer.views.json", "tokens/armorer.views.schema.json",
		"views", "input", "tokens", "hex", "deprecated",
	}, members...)
	slices.Sort(want)

	names := namesInQuotes(itemOf(t, changelog(t), "The views of the roles"))
	if !slices.Equal(names, want) {
		t.Errorf("CHANGELOG.md names %q for the views, want %q", names, want)
	}

	for _, member := range members {
		if member != "colorSpace" && !strings.Contains(page, "| `"+member+"` |") {
			t.Errorf("docs/program.md does not tell a program the member %s", member)
		}
	}
}

func TestThePageOfAProgramTellsWhatTheFileCannot(t *testing.T) {
	t.Parallel()

	want := []string{
		"[`tokens/generated/armorer.views.json`](../tokens/generated/armorer.views.json) gives " +
			"the roles of color and the styles of the text to a program, as an application or a " +
			"script. ",
		"Its `views` are a list. ",
		"Each view is one choice of theme, context and medium, the `input`, and holds every role " +
			"and every style for it in `tokens`. ",
		"The error on a dark page of a product, in a wide window, is `color.state.error` in the " +
			"view whose `input` is " +
			"`{\"context\": \"product\", \"medium\": \"wide\", \"theme\": \"dark\"}`, " +
			"`#EABFB9`. ",
		"Find a view by its whole `input`, never by its place in the list. ",
		"Two views that are equal today may differ tomorrow. ",
		"Which one to take is in [Choose the view](../README.md#choose-the-view). ",
		"Nothing checks what your program does with them. ",
		"| Member of a color | What it holds | | --- | --- | " +
			"| `components` | The exact color, in OKLCH: lightness, chroma, and hue in degrees. ",
		"| | `hex` | The same color in sRGB, rounded to 8 bits a channel, for a program that " +
			"does not take OKLCH, such as one in Qt. ",
		"| | `alpha` | How much of what is behind it the color covers, over 0 and under 1, " +
			"mixed in sRGB. ",
		"Only a color that lets something through has it, and neither `components` nor `hex` " +
			"says it: a program that leaves it out hides what is behind. ",
		"| - On a screen, where the reader forces the colors of the system, take those, and none " +
			"of the views: for a slide shown there too. ",
		"On a sheet, and for a slide or a cover that a program writes to a file, take those of " +
			"the views. ",
		"- In Brand a toolkit draws its own controls in their dark form. ",
		"- What [On paper](web.md#on-paper) says of the sign and the words of a state, and " +
			"of the ground and the proof of a Brand page, holds here too. ",
		"- What each role is for is in the [list of the roles](../tokens/generated/roles.md), " +
			"and not in the views. ",
		"Some are for one size or weight of text alone. ",
		"What joins several is in [Color](color.md). ",
		"- The file holds the colors and the [styles of the text](#the-styles-of-the-text) " +
			"alone, today. ",
		"The rest of what a token can be is in [`tokens/`](../tokens/). ",
		"There some names end in `$root`: [Color](color.md) says which. ",
		"- From version 1.0.0, when a name changes, the old one stays in each view until the " +
			"next major version, and holds the same. ",
		"`deprecated`, beside `views`, says what to take in its place: without it, they hold " +
			"no old name. ",
		"- The shape of the file is in " +
			"[`tokens/armorer.views.schema.json`](../tokens/armorer.views.schema.json). ",
		"When it may change is in " +
			"[What a version promises](../README.md#what-a-version-promises).",
	}

	got := strings.SplitAfter(pageOfTheViews(t), ". ")

	for index, sentence := range got {
		if index == len(want) {
			t.Fatalf("docs/program.md says more: %q", sentence)
		}

		if sentence != want[index] {
			t.Fatalf("docs/program.md says %q, want %q", sentence, want[index])
		}
	}

	if len(got) < len(want) {
		t.Errorf("docs/program.md does not say %q", want[len(got)])
	}
}

func TestThePageOfAProgramLooksUpAColorThatTheViewsHold(t *testing.T) {
	t.Parallel()

	lookup := regexp.MustCompile("`([^`]+)` in the view whose `input` is `([^`]+)`, `(#\\w+)`")

	found := lookup.FindAllStringSubmatch(pageOfTheViews(t), -1)
	if len(found) != 1 {
		t.Fatalf("docs/program.md looks up %d colors, want 1", len(found))
	}

	input := make(map[string]string)

	err := json.Unmarshal([]byte(found[0][2]), &input)
	if err != nil {
		t.Fatal(err)
	}

	if got := tokensOf(t, resolvedViews(t), input)[found[0][1]]["hex"]; got != found[0][3] {
		t.Errorf("docs/program.md gives %s for %s, the views %v", found[0][3], found[0][1], got)
	}
}

func TestAProgramIsToldWhichClaimStandsBesideItsProof(t *testing.T) {
	t.Parallel()

	narrow, lengths := claimSizes(t, "narrow"), lengthsOf(t, sight{medium: "narrow"}.view())
	size, seam := narrow["type-claim-2"], lengths["window.seam"]

	for name, own := range narrow {
		if own != size {
			t.Errorf("%s is %v px in a narrow view, and .type-claim-2 %v", name, own, size)
		}
	}

	words := fmt.Sprintf("- A narrow view holds one size for every claim, %v px, for a claim that "+
		"stands over its proof. In a window of %v rem or more a claim stands beside its proof: ",
		size, seam.Value)
	if !strings.Contains(pageOfTheStyles(t), words) {
		t.Errorf("docs/program.md does not say %q", words)
	}
}

func TestTheSchemaSaysWhatEachValueOfAStyleIs(t *testing.T) {
	t.Parallel()

	members := []string{"figures", "ligatures", "trim", "wrap"}
	for name, member := range membersInSchema(t, "style", members...) {
		for _, value := range valuesOf(member) {
			if !strings.Contains(member.Description, fmt.Sprintf("%v: ", value)) {
				t.Errorf("the schema of the views does not say what %v is in %s", value, name)
			}
		}
	}
}

func valuesOf(member *jsonschema.Schema) []any {
	if member.Const != nil {
		return []any{*member.Const}
	}

	return member.Enum
}

func rowOfMember(t *testing.T, member string) string {
	t.Helper()

	page := pageOfTheStyles(t)

	_, rest, isThere := strings.Cut(page, "| `"+member+"` | ")
	if !isThere {
		t.Fatalf("docs/program.md has no row for %s", member)
	}

	return strings.SplitN(rest, " |", 2)[0]
}

func pageOfTheViews(t *testing.T) string {
	t.Helper()

	return pageSection(t, programPage, "# A program that reads no CSS")
}

func pageOfTheStyles(t *testing.T) string {
	t.Helper()

	return pageSection(t, programPage, "## The styles of the text")
}

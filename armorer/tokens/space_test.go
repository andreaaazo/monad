// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestDistancesAreCountedInLines(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		line := lengths["space.next"]

		for path, lines := range map[string]float64{
			"space.group": 2, "space.part": 4, "space.within": 0.5, "space.within-control": 0.25,
		} {
			want := dtcg.Dimension{Value: lines * line.Value, Unit: line.Unit}
			if lengths[path] != want {
				t.Errorf("%s in %+v is %v, want %v lines of %v",
					path, shown, lengths[path], lines, line)
			}
		}
	}
}

func TestARowThatIsReadKeepsASeventhOfALineOnEachSide(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		line, side := lengths["space.next"], lengths["space.read-row"]

		want := dtcg.Dimension{Value: line.Value / 7, Unit: line.Unit}
		if !isNear(side, want, 0.0005) {
			t.Errorf("space.read-row in %+v is %v, want a seventh of %v", shown, side, line)
		}
	}
}

func TestARowIsAsHighAsWhatItDoes(t *testing.T) {
	t.Parallel()

	for _, medium := range []string{"wide", "narrow"} {
		shown := view{"light", "evidence", medium, "full"}
		lengths, data := lengthsOf(t, shown), stylesOf(t, shown)["type.data"]

		if read := data.line + 2*pixels(lengths["space.read-row"]); math.Abs(read-36) > 0.01 {
			t.Errorf("a row that is only read is %v px high in %+v, want 36", read, shown)
		}

		if pressed := pixels(lengths["target.least"]); pressed != 44 {
			t.Errorf("a row that is pressed is %v px high in %+v, want 44", pressed, shown)
		}
	}
}

func TestALineGrowsByWholePixelsWithWhatHappens(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		thinner := dtcg.Dimension{Unit: dtcg.Pixel}

		for _, path := range []string{
			"edge.rest", "edge.attention", "edge.pressed", "edge.current",
		} {
			edge := lengths[path]
			if edge.Unit != dtcg.Pixel || edge.Value != math.Trunc(edge.Value) ||
				edge.Value <= thinner.Value {
				t.Errorf("%s in %+v is %v, after one of %v", path, shown, edge, thinner)
			}

			thinner = edge
		}
	}
}

func TestTextStandsInsideTheMargins(t *testing.T) {
	t.Parallel()

	rooms := map[string]string{
		"narrow": "window.seam", "sheet": "layout.canvas.width", "wide": "window.wide",
	}

	for _, shown := range views() {
		most, isRead := lengthsOf(t, shown)[rooms[shown.medium]]
		if !isRead {
			continue
		}

		if text := shown.textWidth(t); text.Unit != most.Unit || text.Value > most.Value {
			t.Errorf("the text in %+v asks %v, and there is %v", shown, text, most)
		}
	}
}

func TestAPageHoldsItsWidestText(t *testing.T) {
	t.Parallel()

	for _, medium := range []string{"wide", "narrow"} {
		shown := view{"light", "evidence", medium, "full"}
		text, widest := shown.textWidth(t), lengthsOf(t, shown)["page.widest"]

		if text.Unit != widest.Unit || text.Value > widest.Value {
			t.Errorf("the text in %+v asks %v, and page.widest is %v", shown, text, widest)
		}
	}
}

func TestAWindowFoldsBeforeItIsNarrow(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		seam, wide := lengths["window.seam"], lengths["window.wide"]

		if seam.Unit != wide.Unit || seam.Value <= 0 || seam.Value >= wide.Value {
			t.Errorf("in %+v the widths are %v and %v", shown, seam, wide)
		}
	}
}

func TestLengthsMeanTheSameInEachView(t *testing.T) {
	t.Parallel()

	words := make(map[string]string)
	for _, token := range resolve(t, nil) {
		words[token.Path] = token.Description
	}

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			_, isLength := shown.lengths()[token.Path]
			isOther := shown.medium == "cover" &&
				slices.Contains([]string{"data.run-small.thickness", "space.next"}, token.Path)

			if isLength && (token.Description != words[token.Path]) != isOther {
				t.Errorf("%s in %+v is %q, in a window %q",
					token.Path, shown, token.Description, words[token.Path])
			}
		}
	}
}

func TestTheWordsSayWhereAWideWindowStarts(t *testing.T) {
	t.Parallel()

	wide := lengthsOf(t, view{"light", "evidence", "wide", "full"})["window.wide"].Value
	schema := resolvedFile().readSchema(t).Properties["views"].Items.Properties["input"]
	documents := new(struct {
		Modifiers map[string]struct {
			Description string `json:"description"`
		} `json:"modifiers"`
	})
	decodeFile(t, documentName, documents)

	queries := attributesIn(webPageSection(t, "## Space and shape"), "`(@media [^`]*)`")
	want := fmt.Sprintf("@media screen and (width >= %vrem)", wide)

	if !slices.Equal(queries, []string{want}) {
		t.Errorf("docs/web.md gives the queries %q, want %q", queries, want)
	}

	for name, text := range map[string]string{
		"the changelog":               strings.Join(strings.Fields(changelog(t)), " "),
		"the document":                documents.Modifiers["medium"].Description,
		"the queries of docs/web.md":  strings.Join(queries, " "),
		"the schema of the views":     schema.Properties["medium"].Description,
		"README.md, beside the views": readmeOfTheChoices(t),
	} {
		said := regexp.MustCompile(`([0-9.]+) ?rem\b`).FindAllStringSubmatch(text, -1)
		if len(said) == 0 {
			t.Errorf("%s does not say where a wide window starts", name)
		}

		for _, width := range said {
			if width[1] != strconv.FormatFloat(wide, 'f', -1, 64) {
				t.Errorf("%s says %s, window.wide is %v", name, width[0], wide)
			}
		}
	}

	want = fmt.Sprintf(
		" is %v px as CSS counts them, enlarged as the browser or the system of the reader "+
			"enlarges a text of 16 px: %v where it draws that text at 24. ",
		wide*16,
		wide*24,
	)
	if !strings.Contains(readmeOfTheChoices(t), want) {
		t.Errorf("README.md does not give the pixels of a wide window: %q", want)
	}
}

func TestTheWebPageNamesEachLengthOfTheSheet(t *testing.T) {
	t.Parallel()

	rows := regexp.MustCompile("(?m)^\\| `--[^|]+").FindAllString(readWebPage(t), -1)

	for name, text := range map[string]string{
		"docs/web.md, its table": strings.Join(rows, " "), "the guide, whole": readGuide(t),
	} {
		got := regexp.MustCompile(`--(data|edge|mark|page|space|target|window)-[a-z0-9-]+`).
			FindAllString(text, -1)
		slices.Sort(got)

		if got = slices.Compact(got); !slices.Equal(got, lengthNames()) {
			t.Errorf("%s names %q, the sheet holds %q", name, got, lengthNames())
		}
	}
}

func TestTheGuideSpellsAPropertyAfterItsToken(t *testing.T) {
	t.Parallel()

	spelt := regexp.MustCompile("`([a-z0-9.]+)` is `(--[a-z0-9-]+)`").
		FindAllStringSubmatch(strings.Join(strings.Fields(readGuide(t)), " "), -1)
	if len(spelt) == 0 {
		t.Error("the guide does not say how the property of a token is called")
	}

	for _, name := range spelt {
		if name[2] != propertyName(name[1]) {
			t.Errorf("the guide calls %s %s", name[1], name[2])
		}
	}
}

func TestTheWebPageGivesTheDistancesFromAQuarterOfALineToFour(t *testing.T) {
	t.Parallel()

	row := regexp.MustCompile("(?m)^\\| `--space-.*").FindString(readWebPage(t))
	lengths := lengthsOf(t, view{"light", "evidence", "wide", "full"})
	names := regexp.MustCompile("`--(space)-([a-z-]+)`").FindAllStringSubmatch(row, -1)
	lines := make([]float64, 0, len(names))

	for _, name := range names {
		distance := lengths[name[1]+"."+name[2]].Value
		lines = append(lines, distance/lengths["space.next"].Value)
	}

	if want := []float64{0.25, 0.5, 1, 2, 4}; !slices.Equal(lines, want) {
		t.Errorf("docs/web.md names distances of %v lines, want %v", lines, want)
	}

	said := regexp.MustCompile("[a-z ]+").FindAllString(row[strings.LastIndex(row, ":"):], -1)
	for index, words := range []string{" a quarter of ", " half ", " a line ", " two ", " four "} {
		if index >= len(said) || !strings.HasPrefix(said[index], words) {
			t.Errorf("docs/web.md gives the distances as %q, want %q at %d", said, words, index)
		}
	}
}

func TestTheMediaOfAPageAreNamed(t *testing.T) {
	t.Parallel()

	signed := string((view{medium: "wide"}).signedSpaces()["page.margin"].Extensions)
	names := regexp.MustCompile("`[a-z]+`")
	want := names.FindAllString(strings.ReplaceAll(signed, `"`, "`"), -1)

	for name, text := range map[string]string{
		"CHANGELOG.md": changelog(t), "README.md, whole": readReadme(t),
	} {
		text = strings.Join(strings.Fields(text), " ")
		member := regexp.MustCompile("(so in|The member) `[a-z]+`").FindString(text)

		lists := regexp.MustCompile("for (`[a-z]+`(, | and )?)+ alone:").FindAllString(text, -1)
		if len(lists) != 2 {
			t.Errorf("%s has %d lists of media, want those of page and data", name, len(lists))
		}

		for _, media := range lists {
			if got := names.FindAllString(member+media, -1); !slices.Equal(got, want) {
				t.Errorf("%s gives the member and the media %q, want %q", name, got, want)
			}
		}
	}
}

func TestTheDistanceOfAControlSendsToTheOneOfItsEdge(t *testing.T) {
	t.Parallel()

	want := tokensThatSay(t, "an edge and the text it holds")
	if len(want) != 1 {
		t.Fatalf("%q part an edge from the text it holds, want one", want)
	}

	for _, shown := range views() {
		words := ""

		for _, token := range resolve(t, shown.input()) {
			if token.Path == "space.within-control" {
				words = token.Description
			}
		}

		if got := namesIn(words); !slices.Equal(got, want) {
			t.Errorf("space.within-control in %+v sends to %q, want %q", shown, got, want)
		}
	}
}

func TestReadmeNamesTokensThatAreThere(t *testing.T) {
	t.Parallel()

	paths := make([]string, 0)

	for _, medium := range []string{"wide", "slide"} {
		for _, token := range resolve(t, view{"light", "evidence", medium, "full"}.input()) {
			paths = append(paths, roleName(token.Path))
		}
	}

	for _, name := range changelogName().FindAllStringSubmatch(readReadme(t), -1) {
		group, isGroup := strings.CutSuffix(name[1], "*")

		if !slices.ContainsFunc(paths, func(path string) bool {
			return path == name[1] || isGroup && strings.HasPrefix(path, group)
		}) {
			t.Errorf("README.md names %s, which is no token", name[1])
		}
	}
}

func TestReadmeNamesEachGroupOfTheLengths(t *testing.T) {
	t.Parallel()

	for path := range (view{medium: "wide"}).lengths() {
		group, _, _ := strings.Cut(path, ".")
		part := path[:strings.LastIndex(path, ".")]

		if !slices.ContainsFunc([]string{path, group + ".*", part + ".*"}, func(name string) bool {
			return strings.Contains(readReadme(t), "`"+name+"`")
		}) {
			t.Errorf("README.md names neither %s nor its group", path)
		}
	}
}

func TestTheWebPageGivesTheWidthsOfAWindow(t *testing.T) {
	t.Parallel()

	got, want := make(map[string]string), make(map[string]string)

	section := webPageSection(t, "## Space and shape")
	for _, width := range regexp.MustCompile("(From|Under) ([0-9.]+) rem, `(window\\.[a-z]+)`").
		FindAllStringSubmatch(section, -1) {
		got[width[3]] = width[1] + " " + width[2] + "rem"
	}

	for path, length := range (view{medium: "wide"}).lengths() {
		if strings.HasPrefix(path, "window.") {
			want[path] = "Under " + length
		}
	}

	want["window.wide"] = "From " + (view{medium: "wide"}).lengths()["window.wide"]

	if !maps.Equal(got, want) {
		t.Errorf("docs/web.md gives the widths %v, want %v", got, want)
	}

	count := []string{"no width", "one width", "two widths", "three widths"}[len(want)]
	if !strings.Contains(section, "- A page changes its form at "+count+". ") {
		t.Errorf("docs/web.md does not say that a page changes its form at %s", count)
	}
}

func TestAWebPageAndAProgramAreToldHowTheMarginGrows(t *testing.T) {
	t.Parallel()

	narrow, wide := (view{medium: "narrow"}).lengths(), (view{medium: "wide"}).lengths()
	number := func(length string) string { return strings.TrimSuffix(length, "rem") }

	want := fmt.Sprintf(
		"- The margin of a window is %s rem up to %s rem, and grows evenly from there to %s at %s",
		number(narrow["page.margin"]), number(wide["window.seam"]), number(wide["page.margin"]),
		number(wide["window.wide"]),
	)
	if !strings.Contains(webPageSection(t, "## Space and shape"), want) {
		t.Errorf("docs/web.md does not say %q", want)
	}

	want = fmt.Sprintf("- Between %s rem and %s `page.margin` goes evenly from its narrow value ",
		number(wide["window.seam"]), number(wide["window.wide"]))
	if !strings.Contains(pageOfTheStyles(t), want) {
		t.Errorf("docs/program.md does not say %q", want)
	}
}

func TestTheWebPageGivesTheMarginOfASheet(t *testing.T) {
	t.Parallel()

	want := "`@page { margin: " + view{medium: "sheet"}.lengths()["page.margin"] + "; }`"
	if !strings.Contains(webPageSection(t, "## Space and shape"), want) {
		t.Errorf("docs/web.md does not give a sheet %s", want)
	}
}

func TestTheColumnOfTheClaimsHoldsTheOneOfTheNames(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)

		names, claims := lengths["page.names"], lengths["page.claims"]
		if names.Unit != claims.Unit || names.Value > claims.Value {
			t.Errorf("in %+v the names take %v, and the claims %v", shown, names, claims)
		}
	}
}

func TestNoContextChangesALength(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		lengths := lengthsOf(t, shown)
		usual := lengthsOf(t, view{shown.theme, "evidence", shown.medium, shown.motion})

		for path := range shown.lengths() {
			if lengths[path] != usual[path] {
				t.Errorf("%s in %+v is %v, in evidence %v", path, shown, lengths[path], usual[path])
			}
		}
	}

	if !strings.Contains(webPageSection(t, "## Space and shape"), " No context changes one. ") {
		t.Error("docs/web.md does not say that no context changes a length")
	}
}

func (shown view) lengths() map[string]string {
	lengths := map[string]string{
		"edge.attention": "2px", "edge.current": "4px", "edge.disabled": "dashed",
		"edge.focus-gap": "2px", "edge.pressed": "3px", "edge.rest": "1px",
		"mark.choice": "1.5rem",
		"page.claims": "33rem", "page.margin": "3.5rem", "page.measure": "32rem",
		"page.names": "20rem", "page.widest": "90rem",
		"space.group": "3.5rem", "space.next": "1.75rem", "space.part": "7rem",
		"space.read-row": "0.25rem",
		"space.within":   "0.875rem", "space.within-control": "0.4375rem",
		"target.least": "2.75rem",
		"window.seam":  "56rem", "window.wide": "75rem",
	}

	maps.Copy(lengths, map[string]map[string]string{
		"cover": {
			"space.group": "140px", "space.next": "70px", "space.part": "280px",
			"space.read-row": "10px", "space.within": "35px", "space.within-control": "17.5px",
		},
		"narrow": {"page.margin": "1.125rem"},
		"sheet": {
			"page.claims": "290px", "page.margin": "48px", "page.measure": "395px",
			"page.names":  "290px",
			"space.group": "50px", "space.next": "25px", "space.part": "100px",
			"space.read-row": "3.571px", "space.within": "12.5px", "space.within-control": "6.25px",
		},
		"slide": {
			"space.group": "112px", "space.next": "56px", "space.part": "224px",
			"space.read-row": "8px", "space.within": "28px", "space.within-control": "14px",
		},
	}[shown.medium])

	maps.Copy(lengths, shown.marks())

	return lengths
}

func (shown view) signedSpaces() map[string]dtcg.Token {
	const onAPage = `{"` + extensionsName + `":{"media":["wide","narrow","sheet"]}}`

	tokens := make(map[string]dtcg.Token)

	for path, text := range shown.lengths() {
		token := dtcg.Token{Path: path, Value: dtcg.StrokeStyle(text)}

		for _, unit := range []dtcg.Unit{dtcg.Pixel, dtcg.Rem} {
			length, err := strconv.ParseFloat(strings.TrimSuffix(text, string(unit)), 64)
			if err == nil {
				token.Value = dtcg.Dimension{Value: length, Unit: unit}
			}
		}

		if isOfAPage(path) {
			token.Extensions = jsontext.Value(onAPage)
		}

		tokens[path] = token
	}

	return tokens
}

func (shown view) textWidth(t *testing.T) dtcg.Dimension {
	t.Helper()

	lengths, column := lengthsOf(t, shown), "page.claims"
	if shown.medium == "narrow" {
		column = "page.names"
	}

	width := lengths["page.margin"]

	for _, path := range []string{"page.margin", column, "space.within", "page.measure"} {
		if lengths[path].Unit != width.Unit {
			t.Errorf("%s in %+v is %v, page.margin %v", path, shown, lengths[path], width)
		}

		width.Value += lengths[path].Value
	}

	return width
}

func lengthNames() []string {
	names := make([]string, 0)

	for path := range (view{medium: "wide"}).lengths() {
		if !strings.HasPrefix(path, "window.") {
			names = append(names, propertyName(path))
		}
	}

	slices.Sort(names)

	return names
}

func lengthsOf(t *testing.T, shown view) map[string]dtcg.Dimension {
	t.Helper()

	lengths := make(map[string]dtcg.Dimension)

	for _, token := range resolve(t, shown.input()) {
		if length, isLength := token.Value.(dtcg.Dimension); isLength {
			lengths[token.Path] = length
		}
	}

	return lengths
}

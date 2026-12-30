// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	dataName      = "data.tokens.json"
	documentName  = "armorer.resolver.json"
	markName      = "mark.tokens.json"
	primitiveName = "primitive.tokens.json"
	spaceName     = "space.tokens.json"
)

type (
	pins struct{ light, dark string }
	sums struct{ axis, core, label, step float64 }
	view struct{ theme, context, medium, motion string }
)

//nolint:gochecknoglobals // Every test reads the same files, which none of them changes.
var loadOnce = sync.OnceValues(func() (*dtcg.Document, error) {
	return dtcg.Load(".", documentName)
})

func TestTokensAreTheSignedOnes(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		t.Run(shown.name(), func(t *testing.T) {
			t.Parallel()

			got := undescribed(resolve(t, shown.input()))
			want := shown.signed()

			paths := maps.Clone(got)
			maps.Copy(paths, want)

			for path := range paths {
				if !reflect.DeepEqual(got[path], want[path]) {
					t.Errorf("%s: got %+v, want %+v", path, got[path], want[path])
				}
			}
		})
	}
}

func TestTokensAreDescribedAndInsideSRGB(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			color, isColor := dtcg.WithAlpha(token.Value)
			if token.Description == "" || isColor && !oklch.InSRGB(color.Color) {
				t.Errorf("%+v in %+v has no description, or is outside sRGB", token, shown)
			}
		}
	}
}

func TestBrandColorsServeOnlyTheRolesTheirCardsName(t *testing.T) {
	t.Parallel()

	got := make(map[string][]string)

	for _, shown := range views() {
		tokens := resolve(t, shown.input())

		for _, token := range tokens {
			if strings.HasPrefix(token.Path, "primitive.brand.") {
				named := rolesIn(tokens, colorOf(t, token.Value))
				got[token.Path] = append(got[token.Path], named...)
			}
		}
	}

	for path, roles := range got {
		got[path] = slices.Compact(slices.Sorted(slices.Values(roles)))
	}

	want := map[string][]string{
		"primitive.brand.accent":    nil,
		"primitive.brand.paper":     nil,
		"primitive.brand.primary":   {"color.mark.node"},
		"primitive.brand.secondary": {"color.border.structure"},
		"primitive.brand.void":      {"color.mark.ring", "color.surface.page"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the brand colors serve %q, want %q", got, want)
	}
}

func TestTheViewsOfTheTestsAreEveryChoice(t *testing.T) {
	t.Parallel()

	permutations, err := load(t).Permutations()
	if err != nil {
		t.Fatal(err)
	}

	unread := make(map[string]int)
	for _, permutation := range permutations {
		unread[fmt.Sprint(permutation.Input)]++
	}

	for _, shown := range views() {
		unread[fmt.Sprint(shown.input())]--
	}

	for input, times := range unread {
		if times > 0 {
			t.Errorf("%s is read by no test", input)
		}

		if times < 0 {
			t.Errorf("%s is read more times than the document gives it", input)
		}
	}
}

func TestModifiersAreTheSignedOnes(t *testing.T) {
	t.Parallel()

	want := []dtcg.Modifier{
		{Name: "theme", Default: "light", Contexts: []string{"dark", "light"}},
		{Name: "context", Default: "evidence", Contexts: []string{"brand", "evidence", "product"}},
		{Name: "medium", Default: "wide", Contexts: []string{
			"cover", "narrow", "sheet", "slide", "wide",
		}},
		{Name: "motion", Default: "full", Contexts: []string{"full", "reduced"}},
	}
	if got := load(t).Modifiers(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}

	chosen := view{"light", "evidence", "wide", "full"}
	if !reflect.DeepEqual(resolve(t, nil), resolve(t, chosen.input())) {
		t.Error("no input is not light with evidence in a window, with its motion")
	}
}

func TestSetsAndModifiersAreDescribed(t *testing.T) {
	t.Parallel()

	type described struct {
		Description string `json:"description"`
	}

	document := new(struct {
		Modifiers map[string]described `json:"modifiers"`
		Sets      map[string]described `json:"sets"`
	})
	decodeFile(t, documentName, document)

	for _, group := range []map[string]described{document.Modifiers, document.Sets} {
		for name, member := range group {
			if member.Description == "" {
				t.Errorf("%s has no description", name)
			}
		}
	}

	if !strings.Contains(document.Modifiers["theme"].Description, "then light") {
		t.Error("the description of theme does not name its fallback")
	}
}

func TestDocumentNamesEveryTokenFile(t *testing.T) {
	t.Parallel()

	files := make([]string, 0)

	err := fs.WalkDir(os.DirFS("."), ".", func(path string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(path, ".tokens.json") {
			files = append(files, path)
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	if named := namedFiles(t); !slices.Equal(named, files) {
		t.Errorf("the document names %q, the folder holds %q", named, files)
	}
}

func TestChromaticNamesSayHueAndLightness(t *testing.T) {
	t.Parallel()

	for _, token := range resolve(t, nil) {
		if strings.HasPrefix(token.Path, "primitive.chromatic.") &&
			!isChromaticName(token.Path, colorOf(t, token.Value)) {
			t.Errorf("%s holds %+v", token.Path, token.Value)
		}
	}

	if !isChromaticName("primitive.chromatic.274.58", dtcg.Color{Lightness: 0.58, Hue: 273.5}) {
		t.Error("the rounded hue is refused")
	}

	for _, color := range []dtcg.Color{
		{Lightness: 0.58, Hue: 273.49},
		{Lightness: 0.58, Hue: 274.5},
		{Lightness: 0.5801, Hue: 274},
		{Lightness: 0.5799, Hue: 274},
	} {
		if isChromaticName("primitive.chromatic.274.58", color) {
			t.Errorf("primitive.chromatic.274.58 takes %+v", color)
		}
	}
}

func TestEachScreenKeepsTheColorsOfAWideWindow(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		if shown.medium == "sheet" {
			continue
		}

		window := view{shown.theme, shown.context, "wide", shown.motion}
		screen := undescribed(resolve(t, window.input()))

		for _, token := range resolve(t, shown.input()) {
			if _, isColor := dtcg.WithAlpha(token.Value); isColor &&
				token.Value != screen[token.Path].Value {
				t.Errorf("%s in %+v is not the color of the screen", token.Path, shown)
			}
		}
	}
}

func TestMeasuresOfEachCanvasAddUp(t *testing.T) {
	t.Parallel()

	for medium, want := range map[string]sums{
		"cover": {axis: 530, core: 28, label: 614, step: 12},
		"sheet": {axis: 382, core: 8, label: 362, step: 4},
		"slide": {axis: 1220, core: 18, label: 616, step: 8},
	} {
		measures := make(map[string]float64)

		for _, token := range resolve(t, dtcg.Input{"medium": medium}) {
			if measure, isMeasure := token.Value.(dtcg.Dimension); isMeasure {
				measures[token.Path] = measure.Value
			}
		}

		axis := measures["layout.margin"] + measures["layout.thing"] + 3*measures["mark.node"]
		got := sums{
			axis:  axis,
			core:  measures["mark.node"] - 2*measures["mark.ring"],
			label: measures["layout.canvas.width"] - axis - measures["layout.margin"],
			step:  4 * measures["mark.tie"],
		}

		if got != want {
			t.Errorf("a %s has %+v, want %+v", medium, got, want)
		}
	}
}

func TestMeasuresMeanTheSameOnEachCanvas(t *testing.T) {
	t.Parallel()

	sheet := make(map[string]string)
	for _, token := range resolve(t, dtcg.Input{"medium": "sheet"}) {
		sheet[token.Path] = token.Description
	}

	for _, medium := range []string{"cover", "slide"} {
		for _, token := range resolve(t, dtcg.Input{"medium": medium}) {
			if _, isMeasure := signedMeasures()[medium][token.Path]; isMeasure &&
				token.Description != sheet[token.Path] {
				t.Errorf("%s is %q on a %s, %q on a sheet",
					token.Path, token.Description, medium, sheet[token.Path])
			}
		}
	}
}

func TestCanvasesKeepTheirShape(t *testing.T) {
	t.Parallel()

	slide, sheet := signedMeasures()["slide"], signedMeasures()["sheet"]
	if want := slide["layout.canvas.width"] * 9 / 16; slide["layout.canvas.height"] != want {
		t.Errorf("a slide is %v high, want 16 by 9", slide["layout.canvas.height"])
	}

	for side, length := range map[string]float64{"width": 210, "height": 297} {
		if want := math.Round(length * 96 / 25.4); sheet["layout.canvas."+side] != want {
			t.Errorf("the %s of A4 is %v", side, sheet["layout.canvas."+side])
		}
	}
}

func TestRoleNamesFollowTheGrammar(t *testing.T) {
	t.Parallel()

	for _, name := range allRoleNames(t) {
		if !isRoleName(name) {
			t.Errorf("%s is outside the grammar", name)
		}
	}

	for _, name := range []string{
		"color.border.control", "color.border.control.hover", "color.border.layer.front",
		"color.data.series.4",
		"data.group.gap", "data.run-small.thickness", "data.run.gap",
		"layout.canvas.width", "layout.margin", "mark.node",
		"motion.arrive", "motion.line.rest.3", "motion.line.start.1", "motion.line.width",
		"edge.disabled", "mark.choice", "page.margin", "space.read-row", "space.within",
		"space.within-small", "target.least", "window.wide",
		"type.body", "type.claim.4", "type.claim.unclear",
	} {
		if !isRoleName(name) {
			t.Errorf("%s is refused", name)
		}
	}

	for _, name := range []string{
		"color.border.control.hover.pressed", "color.border.control.selected",
		"color.border.layer.behind", "color.border.layer.front.1", "color.border.layer.front.hover",
		"color.data.series.0", "color.data.series.10", "color.data.series.one",
		"color.hue.control", "color.border", "color.text.violet", "color.border.control2",
		"color.surface.raised.selected", "color.state.error.pressed.hover", "colors.border.control",
		"data", "data.run", "data.run-small", "data.run-large.gap", "data.run-.gap",
		"data.run.gap.2", "data.run.size", "data.run2.gap", "data.sheet.gap",
		"data.violet.gap", "datas.run.gap",
		"data.dark-small.height", "data.sheet-small.gap", "data.violet-small.gap",
		"layout", "layout.canvas.width.least", "layout.margin.84", "layout.slide", "mark.node2",
		"layout.brand", "layout.canvas.depth", "layout.dark", "mark.node.width",
		"color.surface.dark", "color.action.brand",
		"mark.sheet", "mark.violet", "marks.node",
		"motion", "motion.arrive.240", "motion.arrive.evidence", "motion.arrive2", "motion.brand",
		"motion.full", "motion.line.rest", "motion.line.rest.0", "motion.line.rest.4",
		"motion.line.rest.10", "motion.line.width.1", "motion.reduced", "motions.arrive",
		"edge", "edge.active", "edge.hover", "edge.off", "edge.rest.2", "page.margin.2",
		"page.margin2", "page.product", "page.wide", "pages.margin", "space.14", "space.next-small",
		"space.next.wide", "space.read", "space.small", "space.within-large", "spaces.next",
		"target.44", "target.brand", "window.narrow", "window.wide.2", "windows.wide",
		"type", "type.body.2", "type.body.hover", "type.claim.1", "type.claim.5", "type.claim.58",
		"type.claim.barlow", "type.claim.large", "type.claim.3.wide", "type.cover", "type.product",
		"type.semibold", "type.title2", "types.body",
	} {
		if isRoleName(name) {
			t.Errorf("%s is taken", name)
		}
	}
}

func TestRolesMeanTheSameInBothThemes(t *testing.T) {
	t.Parallel()

	words := func(theme string) map[string]string {
		described := make(map[string]string)
		for _, token := range resolve(t, dtcg.Input{"theme": theme}) {
			described[token.Path] = token.Description
		}

		return described
	}

	light, dark := words("light"), words("dark")
	for path := range light {
		if _, known := dark[path]; !known {
			t.Errorf("%s is in light alone", path)
		}
	}

	for path, description := range dark {
		if got, known := light[path]; !known || got != description {
			t.Errorf("%s is %q in light, %q in dark", path, got, description)
		}
	}
}

func TestPrimitivesWrittenByHandCarryNoMeasure(t *testing.T) {
	t.Parallel()

	for _, description := range textsOf(t, primitiveName, "$description") {
		if strings.ContainsAny(description, "0123456789%") {
			t.Errorf("%q carries a measure", description)
		}
	}
}

func TestChangelogNamesTheRoles(t *testing.T) {
	t.Parallel()

	roles := allRoleNames(t)
	stands := namesThatStand(changelog(t))

	for _, role := range roles {
		if !stands[role] {
			t.Errorf("%s has no line in the changelog, or its last one removes it", role)
		}
	}

	for name, standing := range stands {
		if standing && !slices.Contains(roles, name) {
			t.Errorf("%s is in the changelog, neither a role nor removed", name)
		}
	}
}

func TestChangelogSpeaksOfNamesThatStand(t *testing.T) {
	t.Parallel()

	if lost := namesThatDoNotStand(changelog(t)); len(lost) > 0 {
		t.Errorf("the changelog speaks of %q, which do not stand", lost)
	}

	got := namesThatDoNotStand("# Changelog\n\nIt names `color.g`.\n" +
		"\n## [3]\n\n### Changed\n\n- `color.d`, `color.c`, `color.a`, `color.b`, `color.e`.\n" +
		"\n### Added\n\n- `color.c`.\n\n### Removed\n\n- `color.e`.\n" +
		"\n### Fixed\n\n- `color.f`.\n- The choice `h`: `i`, `j`.\n" +
		"\n## [2]\n\n### Removed\n\n- `color.b`.\n" +
		"\n## [1]\n\n### Added\n\n- `color.a`, `color.b`.\n- The choice `h`: `j`.\n")
	want := []string{"color.d", "color.b", "color.f", "choice.h.i", "color.g"}

	if !slices.Equal(got, want) {
		t.Errorf("names that do not stand: got %q, want %q", got, want)
	}
}

func TestChangelogSaysWhereANarrowWindowStarts(t *testing.T) {
	t.Parallel()

	want := []string{
		"Added: The choice `medium`: `wide`, a window of 75 rem or more; `narrow`, a window " +
			"under 75 rem;",
		"Changed: `wide`, of the choice `medium`, is a window of 75 rem or more: it was every " +
			"window. Under that, take `narrow` in the views.",
	}
	got := make([]string, 0, len(want))

	for section := range strings.SplitSeq(changelog(t), "\n#") {
		heading, entries, _ := strings.Cut(section, "\n")

		for entry := range strings.SplitSeq(entries, "\n- ") {
			entry = strings.Join(strings.Fields(entry), " ")
			if strings.Contains(entry, "`narrow`") && strings.Contains(entry, " rem") {
				got = append(got, strings.Trim(heading, "# ")+": "+entry)
			}
		}
	}

	if !slices.EqualFunc(got, want, strings.HasPrefix) {
		t.Errorf("the changelog says %q, want %q", got, want)
	}
}

func TestChangelogNamesTheChoices(t *testing.T) {
	t.Parallel()

	want := make([]string, 0)

	for _, modifier := range load(t).Modifiers() {
		for _, name := range modifier.Contexts {
			want = append(want, "choice."+modifier.Name+"."+name)
		}
	}

	slices.Sort(want)

	if got := choicesThatStand(changelog(t)); !slices.Equal(got, want) {
		t.Errorf("the changelog gives the choices %q, want %q", got, want)
	}
}

func TestChangelogNamesTheDefaultOfEachChoice(t *testing.T) {
	t.Parallel()

	text := strings.Join(strings.Fields(changelog(t)), " ")

	for _, modifier := range load(t).Modifiers() {
		said := regexp.MustCompile(
			"- The choice `" + modifier.Name + "`: [^.]*\\. With none made, ([a-z]+)\\.",
		).FindStringSubmatch(text)
		if len(said) != 2 || said[1] != modifier.Default {
			t.Errorf(
				"the changelog gives %s the default %q, want %s",
				modifier.Name,
				said,
				modifier.Default,
			)
		}
	}
}

func TestNewestReleaseSaysWhichChoicesStand(t *testing.T) {
	t.Parallel()

	got := choicesThatStand("# Changelog\n" +
		"\n## [2]\n\n### Removed\n\n- The choice `a`: `b`.\n" +
		"\n### Added\n\n- The choice `d-1`: `G`, as `color.e`,\n`f`;\n\n  or `h 2`.\n- Not `i`.\n" +
		"\n## [1]\n\n### Added\n\n- The choice `a`: `b`, `c`.\n#### Not `j`\n")
	want := []string{"choice.a.c", "choice.d-1.G", "choice.d-1.f", "choice.d-1.h 2"}

	if !slices.Equal(got, want) {
		t.Errorf("choices that stand: got %q, want %q", got, want)
	}
}

func TestNewestReleaseSaysWhichNamesStand(t *testing.T) {
	t.Parallel()

	got := namesThatStand("# Changelog\n" +
		"\n## [2]\n\n### Removed\n\n- `color.a`.\n\n### Added\n\n- `color.b`, for `color.a`.\n" +
		"\n## [1]\n\n### Added\n\n- `color.a`, `color.c`.\n" +
		"\n### Changed\n\n- `color.a`, `color.e`.\n" +
		"\n### Deprecated\n\n- `color.f`.\n" +
		"\n### Removed\n\n- `color.b`, `color.d`.\n")

	want := map[string]bool{"color.a": false, "color.b": true, "color.c": true, "color.d": false}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRingIsTheGroundOnDarkAndInkOnPaper(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		same := "color.surface.page"
		if shown.theme == "light" && shown.context != "brand" {
			same = "color.text.primary"
		}

		tokens := undescribed(resolve(t, shown.input()))
		ring := colorOf(t, tokens["color.mark.ring"].Value)
		if ring != colorOf(t, tokens[same].Value) {
			t.Errorf("the ring in %+v is %+v, not %s", shown, ring, same)
		}
	}
}

func TestRolesKeepTheOrderTheirDescriptionsSay(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		tokens := undescribed(resolve(t, shown.input()))
		page := colorOf(t, tokens["color.surface.page"].Value).Lightness
		fromPage := func(role string) float64 {
			return math.Abs(colorOf(t, tokens["color."+role].Value).Lightness - page)
		}

		for _, pair := range [][2]string{
			{"action.primary.$root", "action.primary.hover"},
			{"action.primary.hover", "action.primary.pressed"},
			{"text.primary", "data.series.$root"},
		} {
			if fromPage(pair[0]) <= fromPage(pair[1]) {
				t.Errorf("%s in %+v is not nearer the page than %s", pair[1], shown, pair[0])
			}
		}

		if colorOf(t, tokens["color.surface.raised"].Value).Lightness <= page {
			t.Errorf("the raised surface in %+v is not lighter than the page", shown)
		}
	}
}

func TestNamesOfEachGroupAreReadInDescriptions(t *testing.T) {
	t.Parallel()

	want := []string{
		"color.text.link", "data.run-small.gap", "edge.gap", "layout.margin", "mark.node",
		"motion.line.rest.1", "page.margin", "space.read-row", "target.least", "type.claim.3",
		"window.wide",
	}

	got := namesIn("As " + strings.Join(want, ", beside ") + ". The mark.")
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDescriptionsNameRolesThatExist(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		tokens := resolve(t, shown.input())

		for _, token := range tokens {
			for _, name := range namesIn(token.Description) {
				if !slices.ContainsFunc(tokens, func(other dtcg.Token) bool {
					return roleName(other.Path) == name
				}) {
					t.Errorf("%s names %s, which is no role", token.Path, name)
				}
			}
		}
	}
}

func TestEachFileHoldsItsOwnKind(t *testing.T) {
	t.Parallel()

	kinds := map[string][]string{
		"context":     {"color", "page", "type"},
		dataName:      {"data"},
		"generated":   {"primitive"},
		"medium":      {"color", "data", "layout", "mark", "page", "space", "type"},
		markName:      {"mark"},
		"motion":      {"motion"},
		primitiveName: {"primitive"},
		spaceName:     {"edge", "page", "space", "target", "window"},
		"theme":       {"color"},
		typeName:      {"type"},
	}

	for _, name := range namedFiles(t) {
		folder, _, _ := strings.Cut(name, "/")
		want := kinds[folder]

		for member := range readFile(t, name) {
			if !strings.HasPrefix(member, "$") && !slices.Contains(want, member) {
				t.Errorf("%s holds %s, not only %q", name, member, want)
			}
		}
	}
}

func TestEachFileTypesItsTokens(t *testing.T) {
	t.Parallel()

	for _, name := range namedFiles(t) {
		if bare := untyped(readFile(t, name)); len(bare) > 0 {
			t.Errorf("%s gives no type to %v, nor to a group of theirs", name, bare)
		}
	}
}

func TestEachMediumIsOneFile(t *testing.T) {
	t.Parallel()

	document := new(struct {
		Modifiers map[string]struct {
			Contexts map[string][]struct {
				Ref string `json:"$ref"`
			} `json:"contexts"`
		} `json:"modifiers"`
	})
	decodeFile(t, documentName, document)

	for medium, files := range document.Modifiers["medium"].Contexts {
		if len(files) > 1 {
			t.Errorf("%s names %v: the last file would hide a token of the others", medium, files)
		}

		for _, file := range files {
			if want := "medium/" + medium + ".tokens.json"; file.Ref != want {
				t.Errorf("%s is in %s, want %s", medium, file.Ref, want)
			}
		}
	}
}

func TestEachCanvasWritesItsOwnMeasures(t *testing.T) {
	t.Parallel()

	for medium, measures := range signedMeasures() {
		written := readFile(t, "medium/"+medium+".tokens.json")
		shown := view{medium: medium}
		paths := slices.AppendSeq(slices.Collect(maps.Keys(measures)), maps.Keys(shown.marks()))

		for _, path := range paths {
			if shown.takes(path) && !holds(written, strings.Split(path, ".")) {
				t.Errorf("%s is not in the file of the %s", path, medium)
			}
		}
	}
}

func (shown view) input() dtcg.Input {
	return dtcg.Input{
		"theme": shown.theme, "context": shown.context, "medium": shown.medium,
		"motion": shown.motion,
	}
}

func (shown view) name() string {
	return shown.theme + " " + shown.context + " " + shown.medium + " " + shown.motion
}

func (shown view) pin(path string, signed pins) string {
	switch {
	case shown.context == "brand" && (path == "color.mark.ring" || path == "color.surface.page"):
		return "primitive.brand.void"
	case shown.context == "brand" || shown.theme == "dark":
		return "primitive." + signed.dark
	default:
		return "primitive." + signed.light
	}
}

func (shown view) signed() map[string]dtcg.Token {
	colors := signedColors()
	tokens := make(map[string]dtcg.Token)

	for path, color := range colors {
		tokens[path] = dtcg.Token{Path: path, Value: color}
	}

	for path, signed := range signedRoles() {
		alias := shown.pin(path, signed)
		tokens[path] = dtcg.Token{Path: path, Alias: alias, Value: colors[alias]}
	}

	if shown.medium == "sheet" {
		for _, path := range []string{
			"color.state.error", "color.state.info", "color.state.success", "color.state.warning",
		} {
			tokens[path] = dtcg.Token{
				Path: path, Alias: "color.text.primary", Value: tokens["color.text.primary"].Value,
			}
		}
	}

	for path, pixels := range signedMeasures()[shown.medium] {
		tokens[path] = dtcg.Token{Path: path, Value: dtcg.Dimension{Value: pixels, Unit: "px"}}
	}

	for path, curve := range signedCurves() {
		tokens[path] = dtcg.Token{Path: path, Value: curve}
	}

	for path, value := range signedFonts() {
		tokens[path] = dtcg.Token{Path: path, Value: value}
	}

	maps.Copy(tokens, shown.signedMotions())
	maps.Copy(tokens, shown.signedSpaces())
	maps.Copy(tokens, shown.signedStyles())

	return tokens
}

func allRoleNames(t *testing.T) []string {
	t.Helper()

	names := make([]string, 0)

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			if isRole(token.Path) {
				names = append(names, roleName(token.Path))
			}
		}
	}

	slices.Sort(names)

	return slices.Compact(names)
}

func namesThatDoNotStand(changelog string) []string {
	lost := make([]string, 0)
	older := make(map[string]bool)

	releases := strings.Split(choicesByName(changelog), "\n## ")
	for _, release := range slices.Backward(releases) {
		here := namesInRelease(release)

		for _, name := range changelogName().FindAllStringSubmatch(release, -1) {
			if _, named := here[name[1]]; !named && !older[name[1]] {
				lost = append(lost, name[1])
			}
		}

		maps.Copy(older, here)
	}

	return lost
}

func changelog(t *testing.T) string {
	t.Helper()

	content, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func changelogName() *regexp.Regexp {
	return regexp.MustCompile(
		"`((?:choice|color|data|edge|layout|mark|motion|page|space|target|type|window)\\.[^`]+)`",
	)
}

func decodeFile(t *testing.T, name string, target any) {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS("."), name)
	if err != nil {
		t.Fatal(err)
	}

	err = json.Unmarshal(content, target)
	if err != nil {
		t.Fatal(err)
	}
}

func choicesByName(changelog string) string {
	entry := regexp.MustCompile("^- The choice `([^`]+)`")
	word := regexp.MustCompile("`([^`.]+)`")
	lines := make([]string, 0)
	choice := ""

	for line := range strings.Lines(changelog) {
		head := entry.FindStringSubmatch(line)

		switch {
		case head != nil:
			choice = head[1]
			line = strings.TrimPrefix(line, head[0])
		case strings.ContainsAny(line[:1], "-#"):
			choice = ""
		default:
		}

		if choice != "" {
			line = word.ReplaceAllString(line, "`choice."+choice+".$1`")
		}

		lines = append(lines, line)
	}

	return strings.Join(lines, "")
}

func choicesThatStand(changelog string) []string {
	choices := make([]string, 0)

	for name, standing := range namesThatStand(choicesByName(changelog)) {
		if standing && strings.HasPrefix(name, "choice.") {
			choices = append(choices, name)
		}
	}

	slices.Sort(choices)

	return choices
}

func colorOf(t *testing.T, value dtcg.Value) dtcg.Color {
	t.Helper()

	color, isColor := value.(dtcg.Color)
	if !isColor {
		t.Fatalf("got %+v, want a color", value)
	}

	return color
}

func holds(group members, path []string) bool {
	if len(path) == 0 {
		return true
	}

	inner, isGroup := group[path[0]].(members)

	return isGroup && holds(inner, path[1:])
}

func isChromaticName(name string, color dtcg.Color) bool {
	hundredths := math.Round(color.Lightness * 100)

	path := fmt.Sprintf("primitive.chromatic.%.0f.%.0f", math.Round(color.Hue), hundredths)

	return name == path && color.Lightness == hundredths/100
}

func isRole(path string) bool {
	return !strings.HasPrefix(path, "primitive.")
}

func isRoleName(name string) bool {
	words := []string{
		"barlow", "bold", "inter", "jetbrains", "large", "literata", "medium", "mono", "regular",
		"semibold", "small",
		"amber", "black", "blue", "brown", "cyan", "gold", "gray", "green", "grey", "indigo",
		"lime", "magenta", "orange", "pink", "purple", "red", "teal", "turquoise", "violet",
		"white", "yellow",
	}

	return regexp.MustCompile(
		`^(color\.(action|border|data|focus|mark|state|surface|text)`+
			`\.[a-z]+(\.[1-9])?(\.(front|hover|pressed))?|`+
			`data\.[a-z]+(-small)?\.(gap|height|thickness)|`+
			`layout\.[a-z]+(\.(height|width))?|mark\.[a-z]+|`+
			`motion\.([a-z]+|line\.(clearance|width|(rest|start)\.[1-3]))|`+
			`edge\.(attention|current|disabled|gap|pressed|rest)|page\.[a-z]+|`+
			`space\.(group|next|part|read-row|within(-small)?)|target\.[a-z]+|`+
			`type\.([a-z]+|claim\.([2-4]|[a-z]+))|window\.(seam|stack|wide))$`,
	).MatchString(name) && !slices.ContainsFunc(strings.Split(name, "."), func(part string) bool {
		part = strings.TrimSuffix(part, "-small")

		return slices.Contains(words, part) || slices.ContainsFunc(views(), func(shown view) bool {
			return name != "window.wide" && slices.Contains(strings.Fields(shown.name()), part)
		})
	})
}

func load(t *testing.T) *dtcg.Document {
	t.Helper()

	document, err := loadOnce()
	if err != nil {
		t.Fatal(err)
	}

	return document
}

func namedFiles(t *testing.T) []string {
	t.Helper()

	files := slices.DeleteFunc(
		textsOf(t, documentName, "$ref"),
		func(reference string) bool { return strings.HasPrefix(reference, "#") },
	)
	slices.Sort(files)

	return slices.Compact(files)
}

func namesIn(description string) []string {
	return regexp.MustCompile(
		`(color|data|edge|layout|mark|motion|page|space|target|type|window)`+
			`(\.[a-z0-9]+(-[a-z0-9]+)*)+`,
	).FindAllString(description, -1)
}

func namesInRelease(release string) map[string]bool {
	names := changelogName()
	stands := make(map[string]bool)
	kind := ""

	for line := range strings.Lines(release) {
		if strings.HasPrefix(line, "### ") {
			kind = strings.TrimSpace(line)
		}

		if kind != "### Added" && kind != "### Removed" {
			continue
		}

		for _, name := range names.FindAllStringSubmatch(line, -1) {
			standing, known := stands[name[1]]
			stands[name[1]] = kind != "### Removed" && (standing || !known)
		}
	}

	return stands
}

func namesThatStand(changelog string) map[string]bool {
	stands := make(map[string]bool)

	for release := range strings.SplitSeq(changelog, "\n## ") {
		older := namesInRelease(release)
		maps.Copy(older, stands)
		stands = older
	}

	return stands
}

func objectsOf(root members) []members {
	objects := make([]members, 0)
	pending := []any{root}

	for len(pending) > 0 {
		node := pending[0]
		pending = pending[1:]

		switch value := node.(type) {
		case members:
			objects = append(objects, value)
			pending = slices.AppendSeq(pending, maps.Values(value))
		case []any:
			pending = append(pending, value...)
		default:
		}
	}

	return objects
}

func pathsIn(group members) []string {
	paths := make([]string, 0)

	for name, member := range group {
		inner, isGroup := member.(members)

		switch {
		case !isGroup || strings.HasPrefix(name, "$"):
		case inner["$value"] != nil:
			paths = append(paths, name)
		default:
			for _, path := range pathsIn(inner) {
				paths = append(paths, name+"."+path)
			}
		}
	}

	return paths
}

func readFile(t *testing.T, name string) members {
	t.Helper()

	file := make(members)
	decodeFile(t, name, &file)

	return file
}

func resolve(t *testing.T, input dtcg.Input) []dtcg.Token {
	t.Helper()

	tokens, err := load(t).Resolve(input)
	if err != nil {
		t.Fatal(err)
	}

	for index := range tokens {
		if len(tokens[index].Extensions) > 0 {
			err = tokens[index].Extensions.Canonicalize()
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	return tokens
}

func roleName(path string) string {
	return strings.TrimSuffix(path, ".$root")
}

func rolesIn(tokens []dtcg.Token, color dtcg.Color) []string {
	paths := make([]string, 0)

	for _, token := range tokens {
		if isRole(token.Path) && token.Value == color {
			paths = append(paths, token.Path)
		}
	}

	return paths
}

func signedColors() map[string]dtcg.Color {
	colors := map[string]dtcg.Color{
		"primitive.brand.accent":    {Lightness: 0.664587963, Chroma: 0.094639557, Hue: 58.81},
		"primitive.brand.paper":     {Lightness: 0.9934, Chroma: 0.00448, Hue: 314.81},
		"primitive.brand.primary":   {Lightness: 0.709587963, Chroma: 0.176901996, Hue: 298.81},
		"primitive.brand.secondary": {Lightness: 0.619587963, Chroma: 0.072021312, Hue: 273.81},
		"primitive.brand.void":      {Lightness: 0.1015, Chroma: 0.0087, Hue: 273.81},
		"primitive.neutral.16":      {Lightness: 0.16, Chroma: 0.0107, Hue: 276.5},
		"primitive.neutral.19":      {Lightness: 0.19, Chroma: 0.0118, Hue: 277.88},
		"primitive.neutral.20":      {Lightness: 0.2, Chroma: 0.0121, Hue: 278.34},
		"primitive.neutral.24":      {Lightness: 0.24, Chroma: 0.0135, Hue: 280.18},
		"primitive.neutral.30":      {Lightness: 0.3, Chroma: 0.0155, Hue: 282.93},
		"primitive.neutral.38":      {Lightness: 0.38, Chroma: 0.0183, Hue: 286.61},
		"primitive.neutral.41":      {Lightness: 0.41, Chroma: 0.0188, Hue: 287.99},
		"primitive.neutral.50":      {Lightness: 0.5, Chroma: 0.0166, Hue: 292.13},
		"primitive.neutral.52":      {Lightness: 0.52, Chroma: 0.0161, Hue: 293.05},
		"primitive.neutral.58":      {Lightness: 0.58, Chroma: 0.0146, Hue: 295.81},
		"primitive.neutral.60":      {Lightness: 0.6, Chroma: 0.0141, Hue: 296.73},
		"primitive.neutral.66":      {Lightness: 0.66, Chroma: 0.0126, Hue: 299.48},
		"primitive.neutral.70":      {Lightness: 0.7, Chroma: 0.0117, Hue: 301.32},
		"primitive.neutral.76":      {Lightness: 0.76, Chroma: 0.0102, Hue: 304.08},
		"primitive.neutral.77":      {Lightness: 0.77, Chroma: 0.0099, Hue: 304.54},
		"primitive.neutral.81":      {Lightness: 0.81, Chroma: 0.009, Hue: 306.38},
		"primitive.neutral.86":      {Lightness: 0.86, Chroma: 0.0077, Hue: 308.68},
		"primitive.neutral.90":      {Lightness: 0.9, Chroma: 0.0068, Hue: 310.52},
		"primitive.neutral.93":      {Lightness: 0.93, Chroma: 0.006, Hue: 311.9},
		"primitive.neutral.95":      {Lightness: 0.95, Chroma: 0.0055, Hue: 312.81},
		"primitive.neutral.96":      {Lightness: 0.96, Chroma: 0.0053, Hue: 313.27},
		"primitive.neutral.99":      {Lightness: 0.99, Chroma: 0.0046, Hue: 314.65},
	}
	maps.Copy(colors, signedFamilies())

	return colors
}

func signedMeasures() map[string]map[string]float64 {
	return map[string]map[string]float64{
		"cover": {
			"layout.canvas.height": 630, "layout.canvas.width": 1200,
			"layout.margin": 56, "layout.thing": 366,
			"mark.node": 36, "mark.ring": 4, "mark.tie": 3,
		},
		"sheet": {
			"layout.canvas.height": 1123, "layout.canvas.width": 794,
			"layout.margin": 50, "layout.thing": 296,
			"mark.node": 12, "mark.ring": 2, "mark.tie": 1,
		},
		"slide": {
			"layout.canvas.height": 1080, "layout.canvas.width": 1920,
			"layout.margin": 84, "layout.thing": 1064,
			"mark.node": 24, "mark.ring": 3, "mark.tie": 2,
		},
	}
}

func signedRoles() map[string]pins {
	return map[string]pins{
		"color.action.destructive.pressed": {light: "chromatic.27.42", dark: "chromatic.27.84"},
		"color.action.primary.$root":       {light: "neutral.20", dark: "neutral.95"},
		"color.action.primary.hover":       {light: "neutral.30", dark: "neutral.90"},
		"color.action.primary.pressed":     {light: "neutral.38", dark: "neutral.86"},
		"color.border.control.$root":       {light: "neutral.60", dark: "neutral.70"},
		"color.border.control.hover":       {light: "neutral.20", dark: "neutral.95"},
		"color.border.control.pressed":     {light: "neutral.20", dark: "neutral.95"},
		"color.border.layer.front":         {light: "neutral.20", dark: "neutral.95"},
		"color.border.structure":           {light: "brand.secondary", dark: "chromatic.274.72"},
		"color.data.series.$root":          {light: "neutral.41", dark: "neutral.70"},
		"color.data.series.1":              {light: "neutral.41", dark: "neutral.86"},
		"color.data.series.2":              {light: "neutral.50", dark: "neutral.81"},
		"color.data.series.3":              {light: "neutral.58", dark: "neutral.76"},
		"color.data.series.4":              {light: "neutral.66", dark: "neutral.70"},
		"color.data.step":                  {light: "neutral.20", dark: "neutral.95"},
		"color.focus.ring":                 {light: "neutral.20", dark: "neutral.95"},
		"color.mark.change":                {light: "neutral.20", dark: "neutral.95"},
		"color.mark.node":                  {light: "brand.primary", dark: "brand.primary"},
		"color.mark.ring":                  {light: "neutral.20", dark: "neutral.19"},
		"color.state.error":                {light: "chromatic.27.47", dark: "chromatic.27.84"},
		"color.state.info":                 {light: "neutral.20", dark: "neutral.95"},
		"color.state.success":              {light: "chromatic.150.45", dark: "chromatic.150.84"},
		"color.state.warning":              {light: "chromatic.80.45", dark: "chromatic.80.84"},
		"color.surface.highlight":          {light: "neutral.20", dark: "neutral.95"},
		"color.surface.page":               {light: "neutral.96", dark: "neutral.19"},
		"color.surface.pressed":            {light: "neutral.93", dark: "neutral.16"},
		"color.surface.raised":             {light: "neutral.99", dark: "neutral.24"},
		"color.text.disabled":              {light: "neutral.52", dark: "neutral.77"},
		"color.text.display":               {light: "neutral.38", dark: "neutral.90"},
		"color.text.inverse":               {light: "neutral.99", dark: "neutral.19"},
		"color.text.placeholder":           {light: "neutral.52", dark: "neutral.77"},
		"color.text.primary":               {light: "neutral.20", dark: "neutral.95"},
		"color.text.secondary":             {light: "neutral.38", dark: "neutral.86"},
	}
}

func textsOf(t *testing.T, name, member string) []string {
	t.Helper()

	texts := make([]string, 0)

	for _, object := range objectsOf(readFile(t, name)) {
		if text, isText := object[member].(string); isText {
			texts = append(texts, text)
		}
	}

	return texts
}

func undescribed(tokens []dtcg.Token) map[string]dtcg.Token {
	byPath := make(map[string]dtcg.Token)

	for _, token := range tokens {
		token.Description = ""
		byPath[token.Path] = token
	}

	return byPath
}

func untyped(group members) []members {
	bare := make([]members, 0)

	switch {
	case group["$type"] != nil:
		return nil
	case group["$value"] != nil:
		return []members{group}
	default:
	}

	for _, member := range group {
		if inner, isGroup := member.(members); isGroup {
			bare = append(bare, untyped(inner)...)
		}
	}

	return bare
}

func views() []view {
	shown := make([]view, 0, 60)

	for _, motion := range []string{"full", "reduced"} {
		for _, medium := range []string{"wide", "narrow", "sheet", "slide", "cover"} {
			for _, theme := range []string{"light", "dark"} {
				for _, context := range []string{"evidence", "product", "brand"} {
					shown = append(shown, view{theme, context, medium, motion})
				}
			}
		}
	}

	return shown
}

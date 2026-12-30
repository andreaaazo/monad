// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	askedOnPaper  = 75
	barlowCap     = 700.0 / 1000
	interCap      = 1490.0 / 2048
	largeOver     = 36
	leastLine     = 1.5
	leastOnPaper  = 16
	leastSeen     = 18
	looseUpTo     = 24
	missOnPaper   = 73.8
	missedOnPaper = "color.action.destructive.pressed"
	phone         = 390
	rootSize      = 16
	slideWindow   = 1280
	typeName      = "type.tokens.json"
)

type (
	signedFace struct {
		roles, before, after string
		family               dtcg.FontFamily
		weight               dtcg.FontWeight
	}
	signedSize struct {
		roles, ink           string
		size, line, tracking float64
	}
	textStyle struct {
		ink, words                 string
		tokens                     []dtcg.Token
		size, line, seen, tracking float64
		weight                     int
	}
)

func TestClaimsAreNeverTallerThanTheirWordsSay(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		styles := stylesOf(t, shown)
		proof := styles["type.proof"]

		for lines := 2; lines <= 4; lines++ {
			path := fmt.Sprintf("type.claim.%d", lines)
			claim := styles[path]

			if got := linesOfTheProof(claim.words); got != lines {
				t.Errorf("%s in %+v says that its proof has %d lines", path, shown, got)
			}

			if most := tallest(&proof, lines); claim.size > most {
				t.Errorf("%s in %+v has %v px, over %v", path, shown, claim.size, most)
			}
		}
	}
}

func TestClaimsHaveTheSizeOfTheirProof(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		styles := stylesOf(t, shown)
		proof := styles["type.proof"]
		want := []float64{tallest(&proof, 2), tallest(&proof, 2), tallest(&proof, 2)}

		if shown.medium == "wide" || shown.medium == "slide" {
			want = []float64{tallest(&proof, 2), tallest(&proof, 3), tallest(&proof, 4)}
		}

		got := []float64{
			styles["type.claim.2"].size, styles["type.claim.3"].size, styles["type.claim.4"].size,
		}
		if !slices.Equal(got, want) {
			t.Errorf("the claims in %+v have %v px, want %v", shown, got, want)
		}

		if unclear := styles["type.claim.unclear"].size; unclear >= got[0] {
			t.Errorf("a claim that is not clear has %v px in %+v, a win %v", unclear, shown, got[0])
		}
	}
}

func TestTextIsLargeEnoughToRead(t *testing.T) {
	t.Parallel()

	eachStyle(t, func(t *testing.T, shown view, path string, style textStyle) {
		t.Helper()

		if style.seen < leastSeen && (shown.medium != "sheet" || style.seen < leastOnPaper) {
			t.Errorf("%s is seen at %v px, too small", path, style.seen)
		}

		if style.seen <= looseUpTo && style.tracking < 0 {
			t.Errorf("%s is tighter than its face at %v px", path, style.seen)
		}
	})
}

func TestLinesLeaveRoomToRead(t *testing.T) {
	t.Parallel()

	eachStyle(t, func(t *testing.T, shown view, path string, style textStyle) {
		t.Helper()

		if whole := math.Round(style.line); math.Abs(style.line-whole) > 0.005 {
			t.Errorf("a line of %s is %v px, no whole one", path, style.line)
		}

		if style.line < style.size {
			t.Errorf("a line of %s is %v px, under its text of %v", path, style.line, style.size)
		}

		if isRead(path) && shown.medium != "cover" && style.line < leastLine*style.size {
			t.Errorf("a line of %s is %v px for a text of %v", path, style.line, style.size)
		}
	})
}

func TestHeadingStandsOnTheLineOfTheText(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		styles := stylesOf(t, shown)

		got, want := math.Round(styles["type.heading"].line), math.Round(styles["type.body"].line)
		if shown.medium == "cover" {
			want = 64
		}

		if got != want {
			t.Errorf("a line of a heading in %+v is %v px, want %v", shown, got, want)
		}
	}
}

func TestDistancesAreCountedInLinesOfTheText(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		line := stylesOf(t, shown)["type.body"].line
		if next := pixels(lengthsOf(t, shown)["space.next"]); math.Abs(next-line) > 0.005 {
			t.Errorf("space.next in %+v is %v px, a line of the text %v", shown, next, line)
		}
	}
}

func TestInkFollowsTheSizeAsSeen(t *testing.T) {
	t.Parallel()

	eachStyle(t, func(t *testing.T, _ view, path string, style textStyle) {
		t.Helper()

		want := "color.text.primary"
		if style.seen > largeOver {
			want = "color.text.display"
		}

		if style.ink != want {
			t.Errorf("%s is seen at %v px in %s, want %s", path, style.seen, style.ink, want)
		}
	})
}

func TestTextHasTheContrastOfItsSize(t *testing.T) {
	t.Parallel()

	rules, err := contrast.ReadPairs(contrastRules().read(t))
	if err != nil {
		t.Fatal(err)
	}

	eachStyle(t, func(t *testing.T, shown view, path string, style textStyle) {
		t.Helper()

		for _, ink := range append(otherInks(path), style.ink) {
			pairs, fault := style.in(ink, rules).Measure(shown.input(), style.tokens)
			if fault != nil || len(pairs) == 0 {
				t.Errorf("%s in %s has no ground: %v", path, ink, fault)
			}

			got, want := missesOf(pairs), shown.acceptedMisses(path, ink)
			if !slices.Equal(got, want) {
				t.Errorf("%s in %s misses %q, want %q", path, ink, got, want)
			}
		}
	})
}

func TestTextStaysLegibleWhileItIsSelected(t *testing.T) {
	t.Parallel()

	rules, err := contrast.ReadPairs(contrastRules().read(t))
	if err != nil {
		t.Fatal(err)
	}

	eachStyle(t, func(t *testing.T, shown view, path string, style textStyle) {
		t.Helper()

		pairs, fault := style.in("color.text.inverse", rules).Measure(shown.input(), style.tokens)
		if fault != nil {
			t.Fatal(fault)
		}

		index := slices.IndexFunc(pairs, func(pair contrast.Pair) bool {
			return pair.Ground == "color.surface.highlight"
		})
		if index < 0 || math.Abs(pairs[index].Lc) < pairs[index].Least {
			t.Errorf("%s is lost while it is selected: %+v", path, pairs)
		}
	})
}

func TestEachInkOfATextHasAStyle(t *testing.T) {
	t.Parallel()

	rules, err := contrast.ReadPairs(contrastRules().read(t))
	if err != nil {
		t.Fatal(err)
	}

	taken, left := takenInks(t), make([]string, 0)

	for _, rule := range rules.Rules {
		if rule.Use != contrast.Nontext && !slices.Contains(taken, rule.Token) {
			left = append(left, rule.Token)
		}
	}

	if want := []string{"color.text.placeholder"}; !slices.Equal(left, want) {
		t.Errorf("no style takes %q, want %q", left, want)
	}
}

func TestPairsHaveTheWeightsOfTheStyles(t *testing.T) {
	t.Parallel()

	styled := make(map[string][]int)

	for path, style := range stylesOf(t, view{"light", "evidence", "wide", "full"}) {
		for _, ink := range otherInks(path) {
			styled[ink] = append(styled[ink], style.weight)
		}
	}

	paired := weightsOfTheText(t)

	for ink, want := range styled {
		slices.Sort(want)

		if got := paired[ink]; !slices.Equal(got, want) {
			t.Errorf("%s is measured at the weights %v, its styles have %v", ink, got, want)
		}
	}
}

func TestReadersOfTheStylesAreToldTheirNumbers(t *testing.T) {
	t.Parallel()

	inks := make(map[string]string)
	for _, token := range resolve(t, nil) {
		inks[token.Path] = token.Description
	}

	readme, page, changes := readReadme(t), readWebPage(t), changelog(t)
	label := float64(stylesOf(t, view{"light", "evidence", "wide", "full"})["type.label"].weight)
	light, dark := lcIn(t, "light", "evidence"), lcIn(t, "dark", "evidence")
	brand := lcIn(t, "light", "brand")

	for words, want := range map[string][]float64{
		itemOf(t, readme, "The styles of the text"): {3, slideWindow, phone, largeOver},
		itemOf(t, page, "Three texts"): {
			brand("text.inverse", "action.destructive.pressed"), askedOnPaper, leastOnPaper,
			leastOnPaper, light("text.placeholder", "surface.page"), 70,
			brand("text.placeholder", "surface.raised"),
			largeOver, light("text.display", "white"), 90,
		},
		itemOf(t, page, "The class of a text"): {largeOver},
		itemOf(t, page, "Selected text"): {
			largeOver, 90, light("text.inverse", "surface.highlight"),
			dark("text.inverse", "surface.highlight"),
		},
		itemOf(t, changes, "`color.text.primary` and"): {largeOver, slideWindow, label},
		inks["color.text.primary"]:                     {largeOver},
		inks["color.text.display"]:                     {largeOver, 90},
	} {
		if got := numbersIn(t, words); !slices.Equal(got, want) {
			t.Errorf("%q gives %v, want %v", words, got, want)
		}
	}
}

func TestTheGuideCallsALargeTextOneOverTheSameSize(t *testing.T) {
	t.Parallel()

	want := []string{strconv.Itoa(largeOver)}
	if got := attributesIn(readGuide(t), `text\s+over ([0-9.]+) px`); !slices.Equal(got, want) {
		t.Errorf("the guide calls large a text over %q px, want %q", got, want)
	}
}

func TestReadersOfTheStylesAreToldTheirNames(t *testing.T) {
	t.Parallel()

	styles := stylesOf(t, view{"light", "evidence", "wide", "full"})
	readme := itemOf(t, readReadme(t), "The styles of the text")

	if got := linesOfTheProof(readme); got != 3 {
		t.Errorf("README.md gives type.claim.3 a proof of %d lines", got)
	}

	got, want := make([]string, 0), []string{
		"tokens/" + documentName, "tokens/" + typeName, "tokens/" + extensionsOfTokens().schema,
	}

	for _, name := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(readme, -1) {
		if _, isStyle := styles[name[1]]; !isStyle {
			got = append(got, name[1])
		}
	}

	for _, name := range namedFiles(t) {
		folder, _, isInFolder := strings.Cut(name, "/")
		if readFile(t, name)["type"] != nil && isInFolder {
			want = append(want, folder, "tokens/"+folder+"/")
		}
	}

	slices.Sort(got)
	slices.Sort(want)

	if want = slices.Compact(want); !slices.Equal(got, want) {
		t.Errorf("README.md sends to %q for the styles, they are in %q", got, want)
	}
}

func TestReadersAreToldWhereATitleIsLarger(t *testing.T) {
	t.Parallel()

	for _, words := range []string{
		fmt.Sprint(readFile(t, documentName)["modifiers"]),
		itemOf(t, changelog(t), "The styles of the text"),
		itemOf(t, readWebPage(t), "A title"),
	} {
		said := regexp.MustCompile(`[^.]*(have a larger title|is larger in)[^.]*`).FindString(words)
		said = strings.ToLower(said)

		for _, shown := range views() {
			calm := stylesOf(t, view{shown.theme, "evidence", shown.medium, shown.motion})
			isLarger := stylesOf(t, shown)["type.title"].size > calm["type.title"].size

			isSaid := strings.Contains(said, shown.context) && strings.Contains(said, shown.medium)
			if isLarger != isSaid {
				t.Errorf("a title in %+v is larger: %t, and %q", shown, isLarger, said)
			}
		}
	}
}

func TestDescriptionsNameEachInkOfTheirStyle(t *testing.T) {
	t.Parallel()

	eachStyle(t, func(t *testing.T, _ view, path string, style textStyle) {
		t.Helper()

		if got, want := style.namedInks(), otherInks(path); !slices.Equal(got, want) {
			t.Errorf("%s says that it takes %q beside its ink, the test tries %q", path, got, want)
		}
	})
}

func TestStylesAliasTheirFaceAndTheirWeight(t *testing.T) {
	t.Parallel()

	for _, name := range namedFiles(t) {
		styles, isGroup := readFile(t, name)["type"].(members)
		if !isGroup {
			continue
		}

		for _, value := range facesIn(styles) {
			if !strings.HasPrefix(value, "{primitive.family.") &&
				!strings.HasPrefix(value, "{primitive.weight.") {
				t.Errorf("%s writes %s in a style", name, value)
			}
		}
	}
}

func TestStylesMeanTheSameInEveryView(t *testing.T) {
	t.Parallel()

	words := make(map[string]string)

	for _, shown := range views() {
		for path, style := range stylesOf(t, shown) {
			if words[path] == "" {
				words[path] = style.words
			}

			if style.words != words[path] {
				t.Errorf("%s is %q in %+v, and %q before", path, style.words, shown, words[path])
			}
		}
	}
}

func TestFacesAreTheOnesOfTheProject(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile("../fonts/fonts.json")
	if err != nil {
		t.Fatal(err)
	}

	fonts := new(struct {
		Families map[string]any `json:"families"`
	})

	err = json.Unmarshal(content, fonts)
	if err != nil {
		t.Fatal(err)
	}

	want := make([]string, 0, len(fonts.Families))
	for name := range fonts.Families {
		want = append(want, "primitive.family."+name)
	}

	slices.Sort(want)

	got := make([]string, 0)

	for _, token := range resolve(t, nil) {
		if family, isFamily := token.Value.(dtcg.FontFamily); isFamily {
			name := strings.ReplaceAll(strings.ToLower(family[0]), " ", "-")
			got = append(got, "primitive.family."+name)

			if token.Path != got[len(got)-1] {
				t.Errorf("%s is %q", token.Path, family)
			}
		}
	}

	if !slices.Equal(got, want) {
		t.Errorf("the tokens name %q, the folder of the fonts holds %q", got, want)
	}
}

func (shown view) acceptedMisses(path, ink string) []string {
	isDark := shown.theme == "dark" || shown.context == "brand"
	if shown.medium != "sheet" || !isDark || path != "type.label" || ink != "color.text.inverse" {
		return nil
	}

	return []string{fmt.Sprintf("%v for %v on %s", missOnPaper, askedOnPaper, missedOnPaper)}
}

func (shown view) signedStyles() map[string]dtcg.Token {
	sizes := signedSizes()["wide"]
	if shown.context != "evidence" {
		sizes = append(sizes, signedSizes()["the title of a work"]...)
	}

	if shown.medium != "wide" {
		sizes = append(sizes, signedSizes()[shown.medium]...)
	}

	unit := dtcg.Rem
	if shown.medium != "wide" && shown.medium != "narrow" {
		unit = dtcg.Pixel
	}

	styles := make(map[string]dtcg.Token)

	for _, sized := range sizes {
		for role := range strings.FieldsSeq(sized.roles) {
			styles["type."+role] = sized.token(role, unit)
		}
	}

	return styles
}

func (sized *signedSize) token(role string, unit dtcg.Unit) dtcg.Token {
	faces := signedFaces()
	face := faces[slices.IndexFunc(faces, func(face signedFace) bool {
		return slices.Contains(strings.Fields(face.roles), role)
	})]
	settings := face.before + `"ink":"color.text.` + sized.ink + `"` + face.after

	return dtcg.Token{
		Path:       "type." + role,
		Extensions: []byte(`{"` + extensionsName + `":{` + settings + `}}`),
		Value: dtcg.Typography{
			FontFamily: face.family, FontWeight: face.weight, LineHeight: sized.line,
			FontSize:      dtcg.Dimension{Value: sized.size, Unit: unit},
			LetterSpacing: dtcg.Dimension{Value: sized.tracking, Unit: unit},
		},
	}
}

func (style *textStyle) in(ink string, all *contrast.Pairs) *contrast.Pairs {
	own := &contrast.Pairs{Nontext: all.Nontext}

	for _, rule := range all.Rules {
		if rule.Token != ink || rule.Use == contrast.Nontext {
			continue
		}

		rule.Size, rule.Weight, rule.Why = int(style.seen), style.weight, ""

		if !slices.ContainsFunc(own.Rules, func(other contrast.Rule) bool {
			return reflect.DeepEqual(other, rule)
		}) {
			own.Rules = append(own.Rules, rule)
		}
	}

	return own
}

func (style *textStyle) namedInks() []string {
	named := regexp.MustCompile(`color(\.[a-z0-9]+)+`).FindAllString(style.words, -1)

	if regexp.MustCompile(`ink of a state|a state may take its ink`).MatchString(style.words) {
		for _, token := range style.tokens {
			if strings.HasPrefix(token.Path, "color.state.") {
				named = append(named, token.Path)
			}
		}
	}

	slices.Sort(named)

	return named
}

func eachStyle(t *testing.T, check func(t *testing.T, shown view, path string, style textStyle)) {
	t.Helper()

	for _, shown := range views() {
		t.Run(shown.name(), func(t *testing.T) {
			t.Parallel()

			for path, style := range stylesOf(t, shown) {
				check(t, shown, path, style)
			}
		})
	}
}

func facesIn(styles members) []string {
	written := make([]string, 0)

	for _, object := range objectsOf(styles) {
		for _, member := range []string{"fontFamily", "fontWeight"} {
			if value, isWritten := object[member]; isWritten {
				written = append(written, fmt.Sprint(value))
			}
		}
	}

	return written
}

func isRead(path string) bool {
	return slices.Contains([]string{
		"type.body", "type.code", "type.data", "type.proof", "type.strong", "type.voice",
	}, path)
}

func otherInks(path string) []string {
	return map[string][]string{
		"type.label": {
			"color.state.error", "color.state.info", "color.state.success", "color.state.warning",
			"color.text.disabled", "color.text.inverse", "color.text.secondary",
		},
		"type.strong": {
			"color.state.error", "color.state.info", "color.state.success", "color.state.warning",
		},
	}[path]
}

func itemOf(t *testing.T, content, start string) string {
	t.Helper()

	_, rest, isThere := strings.Cut(content, "\n- "+start)
	if !isThere {
		t.Fatalf("no item starts with %q", start)
	}

	return strings.Join(strings.Fields(regexp.MustCompile(`\n(- |\n)`).Split(rest, 2)[0]), " ")
}

func lcIn(t *testing.T, theme, context string) func(ink, ground string) float64 {
	t.Helper()

	shown := map[string]oklch.RGB{"white": {255, 255, 255}}

	for _, token := range resolve(t, view{theme, context, "sheet", "full"}.input()) {
		if color, isColor := token.Value.(dtcg.Color); isColor {
			shown[strings.TrimPrefix(token.Path, "color.")], _ = oklch.ToRGB(color)
		}
	}

	return func(ink, ground string) float64 {
		return math.Round(math.Abs(contrast.Lc(shown[ink], shown[ground]))*10) / 10
	}
}

func linesOfTheProof(words string) int {
	said := regexp.MustCompile(`proof (?:has|of) (two|three|four) lines`).FindStringSubmatch(words)
	if len(said) == 0 {
		return 0
	}

	return map[string]int{"two": 2, "three": 3, "four": 4}[said[1]]
}

func missesOf(pairs []contrast.Pair) []string {
	misses := make([]string, 0)

	for _, pair := range pairs {
		if !pair.Holds() {
			miss := fmt.Sprintf("%.1f for %v on %s", pair.Lc, pair.Least, pair.Ground)
			misses = append(misses, miss)
		}
	}

	return misses
}

func numbersIn(t *testing.T, words string) []float64 {
	t.Helper()

	found := regexp.MustCompile(`\b\d+(\.\d+)?\b`).FindAllString(words, -1)
	numbers := make([]float64, 0, len(found))

	for _, digits := range found {
		number, err := strconv.ParseFloat(digits, 64)
		if err != nil {
			t.Fatal(err)
		}

		numbers = append(numbers, number)
	}

	return numbers
}

func pixels(length dtcg.Dimension) float64 {
	if length.Unit == dtcg.Rem {
		return length.Value * rootSize
	}

	return length.Value
}

func signedFaces() []signedFace {
	barlow := dtcg.FontFamily{"Barlow", "Barlow fallback", "sans-serif"}
	inter := dtcg.FontFamily{"Inter", "Inter fallback", "sans-serif"}

	return []signedFace{
		{
			roles: "claim.2 claim.3 claim.4 claim.unclear", family: barlow, weight: 500,
			before: `"figures":"proportional",`, after: `,"trim":"cap alphabetic"`,
		},
		{roles: "heading name", family: barlow, weight: 500},
		{roles: "title", family: barlow, weight: 500, after: `,"wrap":"balance"`},
		{roles: "body proof", family: inter, weight: 400},
		{roles: "data", family: inter, weight: 400, before: `"figures":"tabular",`},
		{roles: "label", family: inter, weight: 500},
		{roles: "strong", family: inter, weight: 600},
		{
			roles:  "voice",
			family: dtcg.FontFamily{"Literata", "Literata fallback", "serif"},
			weight: 400,
		},
		{
			roles:  "code",
			family: dtcg.FontFamily{"JetBrains Mono", "JetBrains Mono fallback", "monospace"},
			weight: 400,
			after:  `,"ligatures":"none"`,
		},
	}
}

func signedFonts() map[string]dtcg.Value {
	return map[string]dtcg.Value{
		"primitive.family.barlow": dtcg.FontFamily{
			"Barlow",
			"Barlow fallback",
			"sans-serif",
		},
		"primitive.family.inter": dtcg.FontFamily{"Inter", "Inter fallback", "sans-serif"},
		"primitive.family.jetbrains-mono": dtcg.FontFamily{
			"JetBrains Mono",
			"JetBrains Mono fallback",
			"monospace",
		},
		"primitive.family.literata": dtcg.FontFamily{
			"Literata",
			"Literata fallback",
			"serif",
		},
		"primitive.weight.medium":   dtcg.FontWeight(500),
		"primitive.weight.regular":  dtcg.FontWeight(400),
		"primitive.weight.semibold": dtcg.FontWeight(600),
	}
}

func signedSizes() map[string][]signedSize {
	const read = "body code data label proof strong"

	return map[string][]signedSize{
		"the title of a work": {{"title", "display", 3.625, 1.1034, -0.03625}},
		"wide": {
			{read, "primary", 1.125, 1.5556, 0},
			{"heading", "primary", 1.5, 1.1667, 0},
			{"voice", "primary", 1.5, 1.5, 0},
			{"title", "primary", 1.875, 1.2, 0},
			{"name", "display", 8.625, 1.0145, -0.1725},
			{"claim.2", "display", 3.625, 1, -0.03625},
			{"claim.3", "display", 6.125, 1, -0.1225},
			{"claim.4", "display", 8.625, 1, -0.1725},
		},
		"narrow": {
			{"title", "primary", 1.875, 1.2, 0},
			{"name", "display", 3, 1.0833, -0.03},
			{"claim.3 claim.4", "display", 3.625, 1, -0.03625},
		},
		"sheet": {
			{read, "primary", 16, 1.5625, 0},
			{"heading", "primary", 21, 1.1905, 0},
			{"voice", "primary", 21, 1.5238, 0},
			{"title", "primary", 27, 1.1852, 0},
			{"name", "display", 85, 1.0353, -1.7},
			{"claim.2 claim.3 claim.4", "display", 52, 1, -0.52},
		},
		"slide": {
			{read, "primary", 36, 1.5556, 0},
			{"heading", "primary", 48, 1.1667, 0},
			{"voice", "primary", 48, 1.5, 0},
			{"title", "display", 60, 1.2, 0},
			{"name", "display", 276, 1.0145, -5.52},
			{"claim.2", "display", 117, 1, -1.17},
			{"claim.3", "display", 197, 1, -3.94},
			{"claim.4", "display", 277, 1, -5.54},
		},
		"cover": {
			{read + " voice", "primary", 56, 1.25, 0},
			{"heading", "primary", 56, 1.1429, 0},
			{"name title", "primary", 92, 1.087, 0},
			{"claim.2 claim.3 claim.4", "display", 158, 1, -1.58},
			{"claim.unclear", "display", 112, 1, -1.12},
		},
	}
}

func stylesOf(t *testing.T, shown view) map[string]textStyle {
	t.Helper()

	scale := map[string]float64{
		"cover": phone / 1200.0, "narrow": 1, "sheet": 1, "slide": slideWindow / 1920.0, "wide": 1,
	}[shown.medium]
	styles := make(map[string]textStyle)
	tokens := resolve(t, shown.input())

	for _, token := range tokens {
		style, isStyle := token.Value.(dtcg.Typography)
		if !isStyle {
			continue
		}

		var held map[string]map[string]string

		err := json.Unmarshal(token.Extensions, &held)
		if err != nil {
			t.Fatalf("%s in %+v: %v", token.Path, shown, err)
		}

		size := pixels(style.FontSize)
		styles[token.Path] = textStyle{
			ink: held[extensionsName]["ink"], words: token.Description, tokens: tokens,
			size: size, line: size * style.LineHeight, seen: size * scale,
			tracking: pixels(style.LetterSpacing), weight: int(style.FontWeight),
		}
	}

	return styles
}

func takenInks(t *testing.T) []string {
	t.Helper()

	taken := make([]string, 0)

	for _, shown := range views() {
		for path, style := range stylesOf(t, shown) {
			taken = append(append(taken, style.ink), otherInks(path)...)
		}
	}

	return taken
}

func tallest(proof *textStyle, lines int) float64 {
	return math.Floor((float64(lines-1)*proof.line + interCap*proof.size) / barlowCap)
}

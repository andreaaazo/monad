// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	body       = contrast.Body
	dim        = contrast.Dim
	shape      = contrast.Nontext
	spot       = contrast.Spot
	text       = contrast.Text
	unmeasured = 0
)

type signedPair struct {
	token, ground      string
	use                contrast.Use
	size, weight       int
	least              float64
	light, dark, brand float64
}

func TestPairsAreTheSignedOnes(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		t.Run(shown.name(), func(t *testing.T) {
			t.Parallel()

			got := measure(t, shown.input(), resolve(t, shown.input()))
			want := shown.signedPairs(t)

			for index := range got {
				got[index].Lc = math.Round(got[index].Lc*10) / 10
			}

			added, lost := onlyIn(got, want), onlyIn(want, got)
			if len(added)+len(lost) > 0 {
				t.Errorf("measured, not signed: %+v; signed, not measured: %+v", added, lost)
			}
		})
	}
}

func TestPairsHold(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		if refused := refusedPairs(t, shown.input(), resolve(t, shown.input())); len(refused) > 0 {
			t.Errorf("in %+v these do not hold: %+v", shown, refused)
		}
	}
}

func TestEveryRoleHasPair(t *testing.T) {
	t.Parallel()

	paired := make(map[string]bool)

	for _, shown := range views() {
		for _, pair := range measure(t, shown.input(), resolve(t, shown.input())) {
			paired[pair.Token], paired[pair.Ground] = true, true
		}
	}

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			_, isColor := dtcg.WithAlpha(token.Value)
			isVeil := token.Path == "color.surface.veil"
			if isColor && isRole(token.Path) && !paired[token.Path] && !isVeil {
				t.Errorf("%s in %+v has no pair", token.Path, shown)
			}
		}
	}
}

func TestEveryWordBehindADialogRecedes(t *testing.T) {
	t.Parallel()

	resolved := make(map[view][]dtcg.Token)
	for _, shown := range views() {
		resolved[shown] = resolve(t, shown.input())
	}

	for page, tokens := range resolved {
		for _, part := range page.parts() {
			most := mostLcBehindADialog(t, veilOf(tokens), part, resolved[part])
			if !recedes(most) {
				t.Errorf("a word of a part %+v of a page %+v has Lc %.1f", part, page, most)
			}
		}
	}

	for _, said := range []string{
		"Behind a dialog the words have Lc 30 at the most, on purpose, " +
			"those in `color.text.primary` too",
		"`color.surface.veil` does it",
	} {
		page := strings.Join(strings.Fields(readPage(t, "docs/colour.md")), " ")
		if !strings.Contains(page, said) {
			t.Errorf("docs/colour.md does not say: %s", said)
		}
	}
}

func TestAWeakerVeilIsRefused(t *testing.T) {
	t.Parallel()

	if !recedes(30) || recedes(30.1) {
		t.Error("the most a word may have behind a dialog is not Lc 30")
	}

	for _, weaker := range []struct {
		theme string
		alpha float64
		want  int
	}{
		{"light", 0.78, 6},
		{"dark", 0.59, 2},
	} {
		page := view{weaker.theme, "evidence", "wide", "full"}
		veil := veilOf(resolve(t, page.input()))
		veil.Alpha = weaker.alpha

		refused := 0

		for _, part := range page.parts() {
			if !recedes(mostLcBehindADialog(t, veil, part, resolve(t, part.input()))) {
				refused++
			}
		}

		if refused != weaker.want {
			t.Errorf("a veil of %v in %s is refused over %d parts, want %d",
				weaker.alpha, weaker.theme, refused, weaker.want)
		}
	}
}

func TestSeededFaultsAreRefused(t *testing.T) {
	t.Parallel()

	signed := signedColors()

	for _, seed := range []struct {
		name  string
		theme string
		role  string
		want  []string
		color dtcg.Color
	}{
		{
			name:  "the ring as light as the node",
			theme: "light",
			role:  "color.mark.ring",
			color: signed["primitive.brand.primary"],
			want:  []string{"color.mark.node on color.mark.ring"},
		},
		{
			name:  "the edge of a control one step past its last",
			theme: "light",
			role:  "color.border.control.$root",
			color: signed["primitive.neutral.66"],
			want:  []string{"color.border.control.$root on color.surface.pressed"},
		},
		{
			name:  "the edge of a control at its last step",
			theme: "light",
			role:  "color.border.control.$root",
			color: dtcg.Color{Lightness: 0.65, Chroma: 0.0129, Hue: 299.02},
			want:  nil,
		},
		{
			name:  "the edge of the layer in front as grey as what is behind it",
			theme: "light",
			role:  "color.border.layer.front",
			color: signed["primitive.neutral.60"],
			want:  []string{"color.border.layer.front to color.border.control.$root"},
		},
		{
			name:  "the edge of the layer in front just too near what is behind it",
			theme: "light",
			role:  "color.border.layer.front",
			color: dtcg.Color{Lightness: 0.274, Chroma: 0.0121, Hue: 278.34},
			want:  []string{"color.border.layer.front to color.border.control.$root"},
		},
		{
			name:  "the edge of the layer in front as near as it may be",
			theme: "light",
			role:  "color.border.layer.front",
			color: dtcg.Color{Lightness: 0.271, Chroma: 0.0121, Hue: 278.34},
			want:  nil,
		},
		{
			name:  "the edge of a disabled control as loud as a live one",
			theme: "light",
			role:  "color.border.control.disabled",
			color: signed["primitive.neutral.60"],
			want: []string{
				"color.border.control.disabled on color.surface.page",
				"color.border.control.disabled on color.surface.raised",
			},
		},
		{
			name:  "the edge of a disabled control just over its most",
			theme: "light",
			role:  "color.border.control.disabled",
			color: dtcg.Color{Lightness: 0.7608, Chroma: 0.0099, Hue: 304.54},
			want:  []string{"color.border.control.disabled on color.surface.raised"},
		},
		{
			name:  "the edge of a disabled control at its most",
			theme: "light",
			role:  "color.border.control.disabled",
			color: dtcg.Color{Lightness: 0.7631, Chroma: 0.0099, Hue: 304.54},
			want:  nil,
		},
		{
			name:  "the edge of a disabled control just under its least",
			theme: "dark",
			role:  "color.border.control.disabled",
			color: dtcg.Color{Lightness: 0.58, Chroma: 0.0146, Hue: 295.81},
			want:  []string{"color.border.control.disabled on color.surface.raised"},
		},
		{
			name:  "the first series as the faintest",
			theme: "dark",
			role:  "color.data.series.1",
			color: dtcg.Color{Lightness: 0.69, Chroma: 0.0119, Hue: 300.86},
			want:  []string{"color.data.series.1 to color.data.series.2"},
		},
		{
			name:  "the third series as strong as the second",
			theme: "light",
			role:  "color.data.series.3",
			color: signed["primitive.neutral.50"],
			want:  []string{"color.data.series.2 to color.data.series.3"},
		},
		{
			name:  "the fourth series as strong as the third",
			theme: "light",
			role:  "color.data.series.4",
			color: signed["primitive.neutral.58"],
			want:  []string{"color.data.series.3 to color.data.series.4"},
		},
		{
			name:  "the step nearer to its runs",
			theme: "light",
			role:  "color.data.step",
			color: dtcg.Color{Lightness: 0.22, Chroma: 0.0128, Hue: 279.26},
			want:  []string{"color.data.step to color.data.series.$root"},
		},
		{
			name:  "a hint as strong as secondary text",
			theme: "dark",
			role:  "color.text.placeholder",
			color: signed["primitive.neutral.86"],
			want:  []string{"color.text.secondary to color.text.placeholder"},
		},
		{
			name:  "a pressed fill equal to the one at rest",
			theme: "light",
			role:  "color.action.primary.pressed",
			color: signed["primitive.neutral.20"],
			want:  []string{"color.action.primary.$root to color.action.primary.pressed"},
		},
		{
			name:  "an error too pale for a label, not for a strong word",
			theme: "light",
			role:  "color.state.error",
			color: dtcg.Color{Lightness: 0.476, Chroma: 0.1, Hue: 27},
			want:  []string{"color.state.error on color.surface.pressed"},
		},
		{
			name:  "an error too pale for a strong word too",
			theme: "light",
			role:  "color.state.error",
			color: dtcg.Color{Lightness: 0.56, Chroma: 0.1, Hue: 27},
			want: []string{
				"color.state.error on color.surface.pressed",
				"color.state.error on color.surface.page",
				"color.state.error on color.surface.pressed",
			},
		},
		{
			name:  "a destructive fill too dark for its label",
			theme: "dark",
			role:  "color.action.destructive.pressed",
			color: dtcg.Color{Lightness: 0.818, Chroma: 0.05, Hue: 27},
			want:  []string{"color.text.inverse on color.action.destructive.pressed"},
		},
	} {
		t.Run(seed.name, func(t *testing.T) {
			t.Parallel()

			input := dtcg.Input{"theme": seed.theme, "context": "evidence"}
			tokens := resolve(t, input)

			recolor(t, tokens, seed.role, seed.color)

			pairs, gaps := refusedPairs(t, input, tokens), refusedGaps(t, tokens)
			got := make([]string, 0, len(pairs)+len(gaps))

			for _, pair := range pairs {
				got = append(got, pair.Token+" on "+pair.Ground)
			}

			for _, gap := range gaps {
				got = append(got, gap.From+" to "+gap.To)
			}

			if !slices.Equal(got, seed.want) {
				t.Errorf("refused %q, want %q", got, seed.want)
			}
		})
	}
}

func TestDescriptionsSayTheLightestWeightOfTheirText(t *testing.T) {
	t.Parallel()

	weights := weightsOfTheText(t)
	said := regexp.MustCompile(`weight \d+( or heavier)?`)

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			var want []string
			if held := weights[token.Path]; !shown.takesTheInk(token.Path) && len(held) > 0 &&
				held[0] > 400 {
				want = []string{fmt.Sprintf("weight %d or heavier", held[0])}
			}

			if got := said.FindAllString(token.Description, -1); !slices.Equal(got, want) {
				t.Errorf("%s in %+v says %q, want %q", token.Path, shown, got, want)
			}
		}
	}
}

func TestContrastSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	contrastRules().takes(t, []schemaCase{
		{name: "just above no contrast", edit: func(file, _, _ members) { file["nontext"] = 0.1 }},
		{name: "a contrast of 100", edit: func(file, _, _ members) { file["nontext"] = 100 }},
		{name: "the largest and lightest text", edit: func(_, text, _ members) {
			text["size"], text["weight"] = 200, 100
		}},
		{name: "the heaviest text", edit: func(_, text, _ members) { text["weight"] = 900 }},
		{name: "a spot text", edit: func(_, text, _ members) { text["use"] = "spot" }},
		{name: "a dim edge", edit: func(_, _, shape members) { shape["use"] = "dim" }},
		{name: "one rule, of the shortest reason", edit: func(file, text, _ members) {
			file["rules"], text["why"] = []any{text}, "?"
		}},
		{name: "one ground", edit: func(_, _, shape members) {
			shape["on"] = []any{"color.data.series.$root"}
		}},
		{name: "every choice in one", edit: func(_, _, shape members) {
			shape["when"] = []any{members{
				"context": "product", "medium": "sheet", "theme": "light",
			}}
		}},
	})
}

func TestContrastSchemaRefusesEachFault(t *testing.T) {
	t.Parallel()

	set := func(name string, value any) edit {
		return func(file, _, _ members) { file[name] = value }
	}
	setText := func(name string, value any) edit {
		return func(_, text, _ members) { text[name] = value }
	}
	setShape := func(name string, value any) edit {
		return func(_, _, shape members) { shape[name] = value }
	}
	page := "color.surface.page"

	contrastRules().refuses(t, []schemaCase{
		{name: "another schema", edit: set("$schema", "./other.schema.json")},
		{name: "unknown member", edit: set("description", "The pairs.")},
		{name: "nontext as text", edit: set("nontext", "45")},
		{name: "nontext 0", edit: set("nontext", 0)},
		{name: "nontext past 100", edit: set("nontext", 100.1)},
		{name: "no dim", edit: func(file, _, _ members) { delete(file, "dim") }},
		{name: "dim as a number", edit: set("dim", 40)},
		{name: "dim with no least", edit: set("dim", members{"most": 40})},
		{name: "dim with no most", edit: set("dim", members{"least": 30})},
		{name: "dim of 0", edit: set("dim", members{"least": 0, "most": 40})},
		{name: "dim to 0", edit: set("dim", members{"least": 30, "most": 0})},
		{name: "dim from past 100", edit: set("dim", members{"least": 100.1, "most": 40})},
		{name: "dim past 100", edit: set("dim", members{"least": 30, "most": 100.1})},
		{name: "unknown member of dim", edit: set("dim", members{
			"least": 30, "most": 40, "why": "The edge.",
		})},
		{name: "rules as members", edit: set("rules", members{})},
		{name: "no rule in the list", edit: set("rules", make([]any, 0))},
		{name: "a rule that is a path", edit: set("rules", []any{page})},
		{name: "a rule written twice", edit: func(file, text, _ members) {
			file["rules"] = []any{text, maps.Clone(text)}
		}},
		{name: "unknown member of a rule", edit: setText("fg", page)},
		{name: "token is a number", edit: setText("token", 1)},
		{name: "token in braces", edit: setText("token", "{color.text.primary}")},
		{name: "token is a primitive", edit: setText("token", "primitive.neutral.20")},
		{name: "token is every role", edit: setText("token", "color")},
		{name: "token inside another name", edit: setText("token", "my.color.text.primary")},
		{name: "token with slashes", edit: setText("token", "color/text/primary")},
		{name: "token with a capital", edit: setText("token", "color.Text.primary")},
		{name: "token ends in a dot", edit: setText("token", "color.text.")},
		{name: "token past its root", edit: setText("token", "color.data.series.$root.1")},
		{name: "on is a path", edit: setText("on", page)},
		{name: "on is empty", edit: setText("on", make([]any, 0))},
		{name: "a ground twice", edit: setText("on", []any{page, page})},
		{name: "a ground that is a number", edit: setText("on", []any{1})},
		{name: "a ground in braces", edit: setText("on", []any{"{color.surface.page}"})},
		{name: "a ground that is a primitive", edit: setText("on", []any{"primitive.brand.void"})},
		{name: "a ground inside another name", edit: setText("on", []any{"my." + page})},
		{name: "a ground with slashes", edit: setText("on", []any{"color/surface/page"})},
		{name: "a ground with a capital", edit: setText("on", []any{"color.Surface.page"})},
		{name: "a ground past its root", edit: setText("on", []any{page + ".$root.x"})},
		{name: "unknown use", edit: setText("use", "large")},
		{name: "size as text", edit: setText("size", "18")},
		{name: "half a pixel", edit: setText("size", 18.5)},
		{name: "size of 17", edit: setText("size", 17)},
		{name: "size of 201", edit: setText("size", 201)},
		{name: "weight as text", edit: setText("weight", "400")},
		{name: "weight between two", edit: setText("weight", 450)},
		{name: "weight of 0", edit: setText("weight", 0)},
		{name: "weight of 1000", edit: setText("weight", 1000)},
		{name: "why is a number", edit: setText("why", 1)},
		{name: "why is empty", edit: setText("why", "")},
		{name: "size of what is no text", edit: setShape("size", 18)},
		{name: "size of what is dim", edit: func(_, _, shape members) {
			shape["use"], shape["size"], shape["weight"] = "dim", 18, 400
		}},
		{name: "weight of what is no text", edit: setShape("weight", 400)},
		{name: "when is one choice", edit: setShape("when", members{"theme": "dark"})},
		{name: "when is empty", edit: setShape("when", make([]any, 0))},
		{name: "a choice twice", edit: setShape("when", []any{
			members{"theme": "dark"}, members{"theme": "dark"},
		})},
		{name: "a choice that is a name", edit: setShape("when", []any{"dark"})},
		{name: "a choice of nothing", edit: setShape("when", []any{members{}})},
		{name: "unknown modifier", edit: setShape("when", []any{members{"density": "high"}})},
		{name: "unknown theme", edit: setShape("when", []any{members{"theme": "brand"}})},
		{name: "unknown context", edit: setShape("when", []any{members{"context": "dark"}})},
		{name: "unknown medium", edit: setShape("when", []any{members{"medium": "print"}})},
		{name: "no schema", edit: func(file, _, _ members) { delete(file, "$schema") }},
		{name: "no nontext", edit: func(file, _, _ members) { delete(file, "nontext") }},
		{name: "no rules", edit: func(file, _, _ members) { delete(file, "rules") }},
		{name: "no ground", edit: func(_, text, _ members) { delete(text, "on") }},
		{name: "no token", edit: func(_, text, _ members) { delete(text, "token") }},
		{name: "no use", edit: func(_, text, _ members) { delete(text, "use") }},
		{name: "no use of a shape", edit: func(_, _, shape members) { delete(shape, "use") }},
		{name: "no why", edit: func(_, text, _ members) { delete(text, "why") }},
		{name: "no size of a text", edit: func(_, text, _ members) { delete(text, "size") }},
		{name: "no weight of a text", edit: func(_, text, _ members) { delete(text, "weight") }},
	})
}

func TestContrastSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	contrastRules().describes(t, []string{
		"", "/$schema", "/dim", "/dim/least", "/dim/most", "/nontext", "/rules", "/rules/*",
		"/rules/*/on", "/rules/*/on/*", "/rules/*/size", "/rules/*/token", "/rules/*/use",
		"/rules/*/weight", "/rules/*/when", "/rules/*/when/*", "/rules/*/when/*/context",
		"/rules/*/when/*/medium", "/rules/*/when/*/theme", "/rules/*/why",
	})
}

func TestContrastSchemaSaysWhatEachUseIs(t *testing.T) {
	t.Parallel()

	use := contrastRules().readSchema(t).Properties["rules"].Items.Properties["use"]
	for _, value := range use.Enum {
		if !strings.Contains(use.Description, fmt.Sprintf(" %v: ", value)) {
			t.Errorf("the schema does not say what %v is", value)
		}
	}
}

func TestContrastSchemaNamesTheChoicesOfTheDocument(t *testing.T) {
	t.Parallel()

	choices := contrastRules().readSchema(t).Properties["rules"].Items.Properties["when"].Items

	got := make(map[string][]any)
	for name, choice := range choices.Properties {
		got[name] = choice.Enum
	}

	want := make(map[string][]any)

	for _, modifier := range choicesOfTheViews(t) {
		for _, context := range modifier.Contexts {
			want[modifier.Name] = append(want[modifier.Name], context)
		}
	}

	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("the schema names %v, the document but for %s %v", got, choiceLeftOut, want)
	}
}

func (shown view) signedPairs(t *testing.T) []contrast.Pair {
	t.Helper()

	pairs := make([]contrast.Pair, 0)

	for _, signed := range signedPairs() {
		if shown.medium == "sheet" && strings.HasPrefix(signed.token, "state.") {
			signed.light, signed.dark, signed.brand = inkOn(t, signed.ground)
		}

		measured := signed.light

		switch {
		case shown.context == "brand":
			measured = signed.brand
		case shown.theme == "dark":
			measured = signed.dark
		default:
		}

		if measured != unmeasured {
			pairs = append(pairs, contrast.Pair{
				Token: "color." + signed.token, Ground: "color." + signed.ground, Use: signed.use,
				Size: signed.size, Weight: signed.weight,
				Lc: measured, Least: signed.least, Most: signed.most(),
			})
		}
	}

	return pairs
}

func (signed *signedPair) most() float64 {
	switch {
	case signed.use == dim:
		return 40
	case signed.size > 36:
		return 90
	default:
		return math.Inf(1)
	}
}

func contrastRules() decision {
	return decision{
		file:   "contrast.json",
		schema: "contrast.schema.json",
		parts: func(file members) (text, shape any) {
			rules, isList := file["rules"].([]any)
			if !isList {
				return nil, nil
			}

			for _, rule := range rules {
				inner, isRule := rule.(members)

				switch {
				case !isRule:
				case text == nil && inner["use"] == "text":
					text = rule
				case shape == nil && inner["when"] != nil:
					shape = rule
				default:
				}
			}

			return text, shape
		},
	}
}

func weightsOfTheText(t *testing.T) map[string][]int {
	t.Helper()

	rules, err := contrast.ReadPairs(contrastRules().read(t))
	if err != nil {
		t.Fatal(err)
	}

	weights := make(map[string][]int)

	for _, rule := range rules.Rules {
		if (rule.Use == text || rule.Use == spot) && rule.Size == 18 {
			weights[rule.Token] = append(weights[rule.Token], rule.Weight)
			slices.Sort(weights[rule.Token])
		}
	}

	return weights
}

func (shown view) takesTheInk(role string) bool {
	return shown.medium == "sheet" && strings.HasPrefix(role, "color.state.")
}

func (shown view) parts() []view {
	if shown.context == "brand" {
		return []view{shown}
	}

	return slices.DeleteFunc(views(), func(part view) bool {
		return part.medium != shown.medium || part.motion != shown.motion
	})
}

func mostLcBehindADialog(
	t *testing.T, veil dtcg.Translucent, part view, tokens []dtcg.Token,
) float64 {
	t.Helper()

	behind := undescribed(tokens)
	over, isOver := oklch.ToRGB(veil.Color)

	seen := func(path string, round func(float64) float64) oklch.RGB {
		shown, isShown := oklch.ToRGB(colorOf(t, behind[path].Value))
		if !isOver || !isShown || veil.Alpha == 0 {
			t.Fatalf("no veil, or no color of sRGB, over %s", path)
		}

		for index, channel := range over {
			mixed := veil.Alpha*float64(channel) + (1-veil.Alpha)*float64(shown[index])
			shown[index] = uint8(round(mixed))
		}

		return shown
	}

	var most float64

	for _, pair := range measure(t, part.input(), tokens) {
		if pair.Size == 0 {
			continue
		}

		most = max(
			most,
			math.Abs(contrast.Lc(seen(pair.Token, math.Floor), seen(pair.Ground, math.Ceil))),
			math.Abs(contrast.Lc(seen(pair.Token, math.Ceil), seen(pair.Ground, math.Floor))),
		)
	}

	return most
}

func measure(t *testing.T, input dtcg.Input, tokens []dtcg.Token) []contrast.Pair {
	t.Helper()

	rules, err := contrast.ReadPairs(contrastRules().read(t))
	if err != nil {
		t.Fatal(err)
	}

	pairs, err := rules.Measure(input, tokens)
	if err != nil {
		t.Fatal(err)
	}

	return pairs
}

func onlyIn(some, others []contrast.Pair) []contrast.Pair {
	return slices.DeleteFunc(slices.Clone(some), func(pair contrast.Pair) bool {
		return slices.Contains(others, pair)
	})
}

func recedes(lc float64) bool {
	return lc <= 30
}

func refusedPairs(t *testing.T, input dtcg.Input, tokens []dtcg.Token) []contrast.Pair {
	t.Helper()

	return slices.DeleteFunc(measure(t, input, tokens), func(pair contrast.Pair) bool {
		return pair.Holds()
	})
}

func recolor(t *testing.T, tokens []dtcg.Token, role string, color dtcg.Color) {
	t.Helper()

	place := slices.IndexFunc(tokens, func(token dtcg.Token) bool { return token.Path == role })
	if place < 0 {
		t.Fatalf("%s is no token", role)
	}

	tokens[place].Value = color
}

func inkOn(t *testing.T, ground string) (light, dark, brand float64) {
	t.Helper()

	pairs := signedPairs()

	place := slices.IndexFunc(pairs, func(pair signedPair) bool {
		return pair.token == "text.primary" && pair.ground == ground
	})
	if place < 0 {
		t.Fatalf("no row of text.primary on %s", ground)
	}

	return pairs[place].light, pairs[place].dark, pairs[place].brand
}

func signedPairs() []signedPair {
	return []signedPair{
		{"text.primary", "surface.page", body, 18, 400, 75, 96.8, -96, -96.7},
		{"text.primary", "surface.page", text, 18, 400, 75, 96.8, -96, -96.7},
		{"text.primary", "surface.raised", text, 18, 400, 75, 102.8, -94.7, -94.7},
		{"text.primary", "surface.pressed", text, 18, 400, 75, 91, -96.4, -96.4},
		{"text.primary", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"text.primary", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"text.primary", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"text.secondary", "surface.page", text, 18, 500, 70, 85.4, -77.9, -78.5},
		{"text.secondary", "surface.raised", text, 18, 500, 70, 91.4, -76.5, -76.5},
		{"text.secondary", "surface.pressed", text, 18, 500, 70, 79.6, -78.3, -78.3},
		{"text.display", "surface.page", text, 40, 500, 43, 85.4, -85.8, -86.5},
		{"text.disabled", "surface.page", spot, 18, 500, 50, 69.8, -61, -61.7},
		{"text.disabled", "surface.raised", spot, 18, 500, 50, 75.7, -59.7, -59.7},
		{"text.disabled", "surface.pressed", spot, 18, 500, 50, 64, -61.4, -61.4},
		{"text.disabled", "surface.page", shape, 0, 0, 45, 69.8, -61, -61.7},
		{"text.disabled", "surface.raised", shape, 0, 0, 45, 75.7, -59.7, -59.7},
		{"text.disabled", "surface.pressed", shape, 0, 0, 45, 64, -61.4, -61.4},
		{"text.placeholder", "surface.page", spot, 18, 400, 55, 69.8, -61, -61.7},
		{"text.placeholder", "surface.raised", spot, 18, 400, 55, 75.7, -59.7, -59.7},
		{"text.inverse", "action.primary.$root", text, 18, 500, 70, -104.7, 95, 95},
		{"text.inverse", "action.primary.hover", text, 18, 500, 70, -101.1, 85.6, 85.6},
		{"text.inverse", "action.primary.pressed", text, 18, 500, 70, -95.3, 78.3, 78.3},
		{"text.inverse", "action.destructive.pressed", text, 18, 500, 70, -92.1, 73.8, 73.8},
		{"text.inverse", "action.primary.$root", shape, 0, 0, 45, -104.7, 95, 95},
		{"text.inverse", "action.primary.hover", shape, 0, 0, 45, -101.1, 85.6, 85.6},
		{"text.inverse", "action.primary.pressed", shape, 0, 0, 45, -95.3, 78.3, 78.3},
		{"text.inverse", "action.destructive.pressed", shape, 0, 0, 45, -92.1, 73.8, 73.8},
		{"text.inverse", "surface.highlight", body, 18, 400, 75, -104.7, 95, 95},
		{"state.error", "surface.page", text, 18, 600, 60, 76.6, -73.1, -73.8},
		{"state.error", "surface.raised", text, 18, 600, 60, 82.5, -71.8, -71.8},
		{"state.error", "surface.pressed", text, 18, 600, 60, 70.8, -73.5, -73.5},
		{"state.error", "surface.page", text, 18, 500, 70, 76.6, -73.1, -73.8},
		{"state.error", "surface.raised", text, 18, 500, 70, 82.5, -71.8, -71.8},
		{"state.error", "surface.pressed", text, 18, 500, 70, 70.8, -73.5, -73.5},
		{"state.error", "surface.page", shape, 0, 0, 45, 76.6, -73.1, -73.8},
		{"state.error", "surface.raised", shape, 0, 0, 45, 82.5, -71.8, -71.8},
		{"state.error", "surface.pressed", shape, 0, 0, 45, 70.8, -73.5, -73.5},
		{"state.warning", "surface.page", text, 18, 600, 60, 77.9, -74, -74.7},
		{"state.warning", "surface.raised", text, 18, 600, 60, 83.8, -72.7, -72.7},
		{"state.warning", "surface.pressed", text, 18, 600, 60, 72, -74.4, -74.4},
		{"state.warning", "surface.page", text, 18, 500, 70, 77.9, -74, -74.7},
		{"state.warning", "surface.raised", text, 18, 500, 70, 83.8, -72.7, -72.7},
		{"state.warning", "surface.pressed", text, 18, 500, 70, 72, -74.4, -74.4},
		{"state.warning", "surface.page", shape, 0, 0, 45, 77.9, -74, -74.7},
		{"state.warning", "surface.raised", shape, 0, 0, 45, 83.8, -72.7, -72.7},
		{"state.warning", "surface.pressed", shape, 0, 0, 45, 72, -74.4, -74.4},
		{"state.success", "surface.page", text, 18, 600, 60, 77, -75.4, -76.1},
		{"state.success", "surface.raised", text, 18, 600, 60, 82.9, -74.1, -74.1},
		{"state.success", "surface.pressed", text, 18, 600, 60, 71.2, -75.8, -75.8},
		{"state.success", "surface.page", text, 18, 500, 70, 77, -75.4, -76.1},
		{"state.success", "surface.raised", text, 18, 500, 70, 82.9, -74.1, -74.1},
		{"state.success", "surface.pressed", text, 18, 500, 70, 71.2, -75.8, -75.8},
		{"state.success", "surface.page", shape, 0, 0, 45, 77, -75.4, -76.1},
		{"state.success", "surface.raised", shape, 0, 0, 45, 82.9, -74.1, -74.1},
		{"state.success", "surface.pressed", shape, 0, 0, 45, 71.2, -75.8, -75.8},
		{"state.info", "surface.page", text, 18, 600, 60, 96.8, -96, -96.7},
		{"state.info", "surface.raised", text, 18, 600, 60, 102.8, -94.7, -94.7},
		{"state.info", "surface.pressed", text, 18, 600, 60, 91, -96.4, -96.4},
		{"state.info", "surface.page", text, 18, 500, 70, 96.8, -96, -96.7},
		{"state.info", "surface.raised", text, 18, 500, 70, 102.8, -94.7, -94.7},
		{"state.info", "surface.pressed", text, 18, 500, 70, 91, -96.4, -96.4},
		{"state.info", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"state.info", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"state.info", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"border.structure", "surface.page", shape, 0, 0, 45, 56.5, -52.3, -53},
		{"border.structure", "surface.raised", shape, 0, 0, 45, 62.5, -50.9, -50.9},
		{"border.structure", "surface.pressed", shape, 0, 0, 45, 50.7, -52.7, -52.7},
		{"border.control.$root", "surface.page", shape, 0, 0, 45, 58.9, -49.1, -49.8},
		{"border.control.$root", "surface.raised", shape, 0, 0, 45, 64.8, -47.8, -47.8},
		{"border.control.$root", "surface.pressed", shape, 0, 0, 45, 53.1, -49.5, -49.5},
		{"border.control.hover", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"border.control.hover", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"border.control.hover", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"border.control.pressed", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"border.control.pressed", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"border.control.pressed", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"border.layer.front", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"border.layer.front", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"border.layer.front", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"border.control.disabled", "surface.page", dim, 0, 0, 30, 32.6, -34.1, -34.8},
		{"border.control.disabled", "surface.raised", dim, 0, 0, 30, 38.6, -32.8, -32.8},
		{"focus.ring", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"focus.ring", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"focus.ring", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"mark.change", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"mark.change", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"mark.change", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
		{"mark.node", "mark.ring", shape, 0, 0, 45, -47.9, -48.1, -48.8},
		{"mark.node", "surface.page", shape, 0, 0, 45, unmeasured, -48.1, -48.8},
		{"mark.node", "surface.raised", shape, 0, 0, 45, unmeasured, -46.8, -46.8},
		{"mark.ring", "surface.page", shape, 0, 0, 45, 96.8, unmeasured, unmeasured},
		{"mark.ring", "surface.raised", shape, 0, 0, 45, 102.8, unmeasured, unmeasured},
		{"action.primary.$root", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"action.primary.$root", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"action.primary.hover", "surface.page", shape, 0, 0, 45, 92.3, -85.8, -86.5},
		{"action.primary.hover", "surface.raised", shape, 0, 0, 45, 98.2, -84.4, -84.4},
		{"action.primary.pressed", "surface.page", shape, 0, 0, 45, 85.4, -77.9, -78.5},
		{"action.primary.pressed", "surface.raised", shape, 0, 0, 45, 91.4, -76.5, -76.5},
		{"action.destructive.pressed", "surface.page", shape, 0, 0, 45, 81.9, -73.1, -73.8},
		{"action.destructive.pressed", "surface.raised", shape, 0, 0, 45, 87.8, -71.8, -71.8},
		{"surface.highlight", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"surface.highlight", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
		{"data.series.$root", "surface.page", shape, 0, 0, 45, 82.3, -49.1, -49.8},
		{"data.series.$root", "surface.raised", shape, 0, 0, 45, 88.3, -47.8, -47.8},
		{"data.series.1", "surface.page", shape, 0, 0, 45, 82.3, -77.9, -78.5},
		{"data.series.1", "surface.raised", shape, 0, 0, 45, 88.3, -76.5, -76.5},
		{"data.series.2", "surface.page", shape, 0, 0, 45, 72.1, -68, -68.7},
		{"data.series.2", "surface.raised", shape, 0, 0, 45, 78.1, -66.7, -66.7},
		{"data.series.3", "surface.page", shape, 0, 0, 45, 61.7, -59.3, -60},
		{"data.series.3", "surface.raised", shape, 0, 0, 45, 67.7, -58, -58},
		{"data.series.4", "surface.page", shape, 0, 0, 45, 50.2, -49.1, -49.8},
		{"data.series.4", "surface.raised", shape, 0, 0, 45, 56.1, -47.8, -47.8},
		{"data.step", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
		{"data.step", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
	}
}

func veilOf(tokens []dtcg.Token) dtcg.Translucent {
	veil, _ := dtcg.WithAlpha(undescribed(tokens)["color.surface.veil"].Value)

	return veil
}

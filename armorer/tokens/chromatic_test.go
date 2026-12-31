// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestRolesTakeTheListedStepsOfTheFamilies(t *testing.T) {
	t.Parallel()

	got := make(map[string][]string)

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			step, isStep := strings.CutPrefix(token.Alias, "primitive.chromatic.")
			if isStep && !slices.Contains(got[step], token.Path) {
				got[step] = append(got[step], token.Path)
			}
		}
	}

	want := map[string][]string{
		"27.42":  {"color.action.destructive.pressed"},
		"27.47":  {"color.state.error"},
		"27.84":  {"color.action.destructive.pressed", "color.state.error"},
		"80.45":  {"color.state.warning"},
		"80.84":  {"color.state.warning"},
		"150.45": {"color.state.success"},
		"150.84": {"color.state.success"},
		"274.72": {"color.border.structure"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the roles take %q, want %q", got, want)
	}
}

func TestOnlyTheColorsOfTheBrandAreWrittenByHand(t *testing.T) {
	t.Parallel()

	declared, err := dtcg.Declared(
		".", documentName, "generated/neutral.tokens.json", "generated/chromatic.tokens.json",
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, token := range declared {
		_, isColor := dtcg.WithAlpha(token.Value)
		isVeil := token.Path == "color.surface.veil"
		if isColor && !strings.HasPrefix(token.Path, "primitive.brand.") && !isVeil {
			t.Errorf("%s is a color written by hand: a rule makes it", token.Path)
		}
	}
}

func TestSignalVioletIsTheOnlyStrongColor(t *testing.T) {
	t.Parallel()

	violet := signedColors()["primitive.brand.primary"]

	for _, token := range resolve(t, nil) {
		color, isColor := dtcg.WithAlpha(token.Value)
		if isColor && color.Color != violet && isStrong(color.Color, violet) {
			t.Errorf("%s has over three quarters of the chroma of Signal Violet", token.Path)
		}
	}
}

func TestThreeFamiliesHaveTheHueOfABrandColor(t *testing.T) {
	t.Parallel()

	tokens := undescribed(resolve(t, nil))

	for family, brand := range map[string]string{
		"59": "accent", "274": "secondary", "299": "primary",
	} {
		want := colorOf(t, tokens["primitive.brand."+brand].Value).Hue
		steps := make(map[float64]int)

		for path, token := range tokens {
			if strings.HasPrefix(path, "primitive.chromatic."+family+".") {
				steps[colorOf(t, token.Value).Hue]++
			}
		}

		if len(steps) != 1 || steps[want] < 13 {
			t.Errorf(
				"the steps of the family %s, by hue, are %v, want 13 or more of %v, as %s",
				family, steps, want, brand,
			)
		}
	}
}

func TestNoRoleTakesAHueOfTheArtwork(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		for _, token := range resolve(t, shown.input()) {
			color, isColor := dtcg.WithAlpha(token.Value)
			if !isColor || !isRole(token.Path) || token.Path == "color.mark.node" {
				continue
			}

			if isOfTheArtwork(token.Alias, color.Color) {
				t.Errorf("%s in %+v takes %+v, %s", token.Path, shown, color, token.Alias)
			}
		}
	}
}

func TestLimitsOfTheColorsStandAtTheirEdge(t *testing.T) {
	t.Parallel()

	signal, step := dtcg.Color{Chroma: 0.2}, "primitive.chromatic."

	for name, got := range map[string][2]bool{
		"three quarters":      {isStrong(dtcg.Color{Chroma: 0.1499}, signal), false},
		"over three quarters": {isStrong(dtcg.Color{Chroma: 0.1501}, signal), true},
		"almost a grey":       {isOfTheArtwork("", dtcg.Color{Chroma: 0.0299, Hue: 298.81}), false},
		"copper, first hue":   {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 43.82}), true},
		"copper, last hue":    {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 73.8}), true},
		"before copper":       {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 43.8}), false},
		"after copper":        {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 73.82}), false},
		"violet, first hue":   {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 283.82}), true},
		"violet, last hue":    {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 313.8}), true},
		"before violet":       {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 283.8}), false},
		"after violet":        {isOfTheArtwork("", dtcg.Color{Chroma: 0.03, Hue: 313.82}), false},
		"a pale copper step":  {isOfTheArtwork(step+"59.94", dtcg.Color{}), true},
		"a pale violet step":  {isOfTheArtwork(step+"299.94", dtcg.Color{}), true},
		"a pale amber step":   {isOfTheArtwork(step+"80.94", dtcg.Color{}), false},
	} {
		if got[0] != got[1] {
			t.Errorf("%s: got %t, want %t", name, got[0], got[1])
		}
	}
}

func TestChromaticSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	chromaticRule().takes(t, []schemaCase{
		{name: "round to a tenth", edit: func(_, _, round members) {
			round["chroma"], round["hue"] = 0.1, 0.1
		}},
		{name: "round to a billionth", edit: func(_, _, round members) {
			round["chroma"], round["hue"] = 1e-9, 1e-9
		}},
		{name: "one step, the first", edit: func(rule, _, _ members) {
			rule["steps"] = []any{1}
		}},
		{name: "one step, the last", edit: func(rule, _, _ members) {
			rule["steps"] = []any{99}
		}},
		{name: "the first hue", edit: func(_, family, _ members) { family["hue"] = 0.001 }},
		{name: "the last hue", edit: func(_, family, _ members) { family["hue"] = 359.49 }},
		{name: "one family", edit: func(rule, family, _ members) {
			rule["families"] = []any{family}
		}},
		{name: "a peak near the dark, almost a grey", edit: func(_, family, _ members) {
			family["peak"] = members{"chroma": 0.001, "lightness": 0.001}
		}},
		{name: "a peak near the light", edit: func(_, family, _ members) {
			memberOf(family, "peak")["lightness"] = 0.999
		}},
	})
}

func TestChromaticSchemaRefusesEachFault(t *testing.T) {
	t.Parallel()

	set := func(name string, value any) edit {
		return func(rule, _, _ members) { rule[name] = value }
	}
	setFamily := func(name string, value any) edit {
		return func(_, family, _ members) { family[name] = value }
	}
	setPeak := func(name string, value any) edit {
		return func(_, family, _ members) { memberOf(family, "peak")[name] = value }
	}
	setRound := func(name string, value any) edit {
		return func(_, _, round members) { round[name] = value }
	}

	chromaticRule().refuses(t, []schemaCase{
		{name: "another schema", edit: set("$schema", "./neutral.schema.json")},
		{name: "unknown member", edit: set("lightness", "linear")},
		{name: "no family", edit: set("families", make([]any, 0))},
		{name: "families by name", edit: set("families", members{"red": 27})},
		{name: "a family as a number", edit: set("families", []any{27})},
		{name: "from in braces", edit: set("from", "{primitive.brand.void}")},
		{name: "from inside a role", edit: set("from", "color.primitive.brand.void")},
		{name: "from ends in a dot", edit: set("from", "primitive.brand.void.")},
		{name: "from is a role", edit: set("from", "color.surface.page")},
		{name: "from is a number", edit: set("from", 1)},
		{name: "group of roles", edit: set("group", "color.surface")},
		{name: "group inside a role", edit: set("group", "color.primitive.chromatic")},
		{name: "group ends in a dot", edit: set("group", "primitive.chromatic.")},
		{name: "group is every primitive", edit: set("group", "primitive")},
		{name: "group is a number", edit: set("group", 1)},
		{name: "to in braces", edit: set("to", "{primitive.brand.paper}")},
		{name: "to inside a role", edit: set("to", "color.primitive.brand.paper")},
		{name: "to ends in a dot", edit: set("to", "primitive.brand.paper.")},
		{name: "to is a role", edit: set("to", "color.surface.page")},
		{name: "to is a number", edit: set("to", 1)},
		{name: "steps as a number", edit: set("steps", 45)},
		{name: "no step", edit: set("steps", make([]any, 0))},
		{name: "a step twice", edit: set("steps", []any{45, 45})},
		{name: "step 0", edit: set("steps", []any{0})},
		{name: "step 100", edit: set("steps", []any{100})},
		{name: "half a step", edit: set("steps", []any{45.5})},
		{name: "a step as text", edit: set("steps", []any{"45"})},
		{name: "round as a number", edit: set("round", 0.01)},
		{name: "unknown member of a family", edit: setFamily("chroma", 0.1)},
		{name: "words with a measure", edit: setFamily("description", "Red, at 27 degrees.")},
		{name: "words with a share", edit: setFamily("description", "Red, a % of the violet.")},
		{name: "a measure after the stop", edit: setFamily("description", "Red. At 27")},
		{name: "a word before the capital", edit: setFamily("description", "the Red.")},
		{name: "words with no full stop", edit: setFamily("description", "Red")},
		{name: "words with no capital", edit: setFamily("description", "red.")},
		{name: "words as a number", edit: setFamily("description", 27)},
		{name: "hue 0", edit: setFamily("hue", 0)},
		{name: "a hue that rounds to a turn", edit: setFamily("hue", 359.5)},
		{name: "a hue as text", edit: setFamily("hue", "27")},
		{name: "a peak as a list", edit: setFamily("peak", []any{0.128, 0.58})},
		{name: "unknown member of the peak", edit: setPeak("hue", 27)},
		{name: "chroma of the peak is text", edit: setPeak("chroma", "0.128")},
		{name: "chroma of the peak is 0", edit: setPeak("chroma", 0)},
		{name: "lightness of the peak is text", edit: setPeak("lightness", "0.58")},
		{name: "lightness of the peak is 0", edit: setPeak("lightness", 0)},
		{name: "lightness of the peak is 1", edit: setPeak("lightness", 1)},
		{name: "unknown member of round", edit: setRound("lightness", 0.01)},
		{name: "round of chroma is text", edit: setRound("chroma", "0.005")},
		{name: "round of chroma is under a billionth", edit: setRound("chroma", 0.99e-9)},
		{name: "round of chroma is over a tenth", edit: setRound("chroma", 0.101)},
		{name: "round of hue is text", edit: setRound("hue", "0.01")},
		{name: "round of hue is under a billionth", edit: setRound("hue", 0.99e-9)},
		{name: "round of hue is over a tenth", edit: setRound("hue", 0.101)},
		{name: "no schema", edit: func(rule, _, _ members) { delete(rule, "$schema") }},
		{name: "no families", edit: func(rule, _, _ members) { delete(rule, "families") }},
		{name: "no from", edit: func(rule, _, _ members) { delete(rule, "from") }},
		{name: "no group", edit: func(rule, _, _ members) { delete(rule, "group") }},
		{name: "no round", edit: func(rule, _, _ members) { delete(rule, "round") }},
		{name: "no steps", edit: func(rule, _, _ members) { delete(rule, "steps") }},
		{name: "no to", edit: func(rule, _, _ members) { delete(rule, "to") }},
		{name: "no words", edit: func(_, family, _ members) { delete(family, "description") }},
		{name: "no hue", edit: func(_, family, _ members) { delete(family, "hue") }},
		{name: "no peak", edit: func(_, family, _ members) { delete(family, "peak") }},
		{name: "no chroma of the peak", edit: func(_, family, _ members) {
			delete(memberOf(family, "peak"), "chroma")
		}},
		{name: "no lightness of the peak", edit: func(_, family, _ members) {
			delete(memberOf(family, "peak"), "lightness")
		}},
		{name: "no round of chroma", edit: func(_, _, round members) {
			delete(round, "chroma")
		}},
		{name: "no round of hue", edit: func(_, _, round members) { delete(round, "hue") }},
	})
}

func TestChromaticSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	chromaticRule().describes(t, []string{
		"", "/$schema", "/families", "/families/*", "/families/*/description", "/families/*/hue",
		"/families/*/peak", "/families/*/peak/chroma", "/families/*/peak/lightness", "/from",
		"/group", "/round", "/round/chroma", "/round/hue", "/steps", "/steps/*", "/to",
	})
}

func chromaticRule() decision {
	return decision{
		file:   "rules/chromatic.json",
		schema: "rules/chromatic.schema.json",
		parts: func(rule members) (family, round any) {
			families, isList := rule["families"].([]any)
			if !isList || len(families) == 0 {
				return nil, rule["round"]
			}

			return families[0], rule["round"]
		},
	}
}

func isOfTheArtwork(alias string, color dtcg.Color) bool {
	const (
		tinted = 0.03
		near   = 15
	)

	for family, hue := range map[string]float64{"59": 58.81, "299": 298.81} {
		isStep := strings.HasPrefix(alias, "primitive.chromatic."+family+".")
		if isStep || color.Chroma >= tinted && math.Abs(color.Hue-hue) < near {
			return true
		}
	}

	return false
}

func isStrong(color, signal dtcg.Color) bool {
	return color.Chroma > 0.75*signal.Chroma
}

func signedFamilies() map[string]dtcg.Color {
	colors := map[string]dtcg.Color{
		"primitive.chromatic.27.42":  {Lightness: 0.42, Chroma: 0.09, Hue: 27},
		"primitive.chromatic.27.47":  {Lightness: 0.47, Chroma: 0.1, Hue: 27},
		"primitive.chromatic.274.72": {Lightness: 0.72, Chroma: 0.05, Hue: 273.81},
	}
	steps := [...]float64{24, 31, 38, 45, 52, 59, 64, 69, 74, 79, 84, 89, 94}

	for name, family := range map[string]struct {
		chromas [len(steps)]float64
		hue     float64
	}{
		"27": {hue: 27, chromas: [...]float64{
			0.045, 0.06, 0.08, 0.095, 0.115, 0.125, 0.11, 0.095, 0.08, 0.065, 0.05, 0.035, 0.02,
		}},
		"59": {hue: 58.81, chromas: [...]float64{
			0.03, 0.04, 0.05, 0.065, 0.075, 0.085, 0.09, 0.085, 0.075, 0.06, 0.045, 0.035, 0.02,
		}},
		"80": {hue: 80, chromas: [...]float64{
			0.03, 0.04, 0.05, 0.06, 0.07, 0.08, 0.085, 0.095, 0.085, 0.065, 0.05, 0.035, 0.02,
		}},
		"110": {hue: 110, chromas: [...]float64{
			0.03, 0.04, 0.05, 0.065, 0.075, 0.085, 0.085, 0.075, 0.065, 0.05, 0.04, 0.03, 0.015,
		}},
		"150": {hue: 150, chromas: [...]float64{
			0.035, 0.045, 0.06, 0.07, 0.08, 0.095, 0.105, 0.11, 0.105, 0.085, 0.065, 0.045, 0.025,
		}},
		"195": {hue: 195, chromas: [...]float64{
			0.03, 0.04, 0.05, 0.065, 0.075, 0.085, 0.085, 0.075, 0.065, 0.05, 0.04, 0.03, 0.015,
		}},
		"245": {hue: 245, chromas: [...]float64{
			0.03, 0.04, 0.05, 0.065, 0.075, 0.085, 0.085, 0.075, 0.065, 0.05, 0.04, 0.03, 0.015,
		}},
		"274": {hue: 273.81, chromas: [...]float64{
			0.025, 0.035, 0.04, 0.05, 0.06, 0.065, 0.065, 0.06, 0.05, 0.04, 0.03, 0.025, 0.015,
		}},
		"299": {hue: 298.81, chromas: [...]float64{
			0.04, 0.055, 0.075, 0.09, 0.105, 0.125, 0.125, 0.105, 0.09, 0.075, 0.055, 0.04, 0.02,
		}},
		"340": {hue: 340, chromas: [...]float64{
			0.03, 0.04, 0.05, 0.065, 0.075, 0.085, 0.085, 0.075, 0.065, 0.05, 0.04, 0.03, 0.015,
		}},
	} {
		for index, step := range steps {
			colors[fmt.Sprintf("primitive.chromatic.%s.%v", name, step)] = dtcg.Color{
				Lightness: step / 100, Chroma: family.chromas[index], Hue: family.hue,
			}
		}
	}

	return colors
}

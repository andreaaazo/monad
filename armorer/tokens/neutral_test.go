// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"maps"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/ramp"
)

func TestNeutralRuleGivesTheSignedSteps(t *testing.T) {
	t.Parallel()

	rule, err := ramp.Read(neutralRule().read(t))
	if err != nil {
		t.Fatal(err)
	}

	declared, err := dtcg.Declared(".", documentName, "generated/neutral.tokens.json")
	if err != nil {
		t.Fatal(err)
	}

	steps, err := ramp.Generate(rule, declared)
	if err != nil {
		t.Fatal(err)
	}

	got := make(map[string]dtcg.Color)
	for _, step := range steps {
		got[step.Path] = colorOf(t, step.Value)
	}

	want := signedColors()
	maps.DeleteFunc(want, func(path string, _ dtcg.Color) bool {
		return !strings.HasPrefix(path, "primitive.neutral.")
	})

	if !maps.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNeutralSchemaTakesTheRule(t *testing.T) {
	t.Parallel()

	neutralRule().takesItself(t)
}

func TestNeutralSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	neutralRule().takes(t, []schemaCase{
		{name: "1 decimal", edit: func(_, _, round members) {
			round["chroma"], round["hue"] = 1, 1
		}},
		{name: "9 decimals", edit: func(_, _, round members) {
			round["chroma"], round["hue"] = 9, 9
		}},
		{name: "peak just above no lightness", edit: func(_, peak, _ members) {
			peak["chroma"], peak["lightness"] = 0.0001, 0.0001
		}},
		{name: "peak just below full lightness", edit: func(_, peak, _ members) {
			peak["lightness"] = 0.9999
		}},
		{name: "another ramp", edit: func(rule, _, _ members) {
			rule["from"], rule["to"] = "primitive.chromatic.27.42", "primitive.neutral.99"
			rule["group"] = "primitive.mixed.27"
		}},
	})
}

func TestNeutralSchemaRefusesEachFault(t *testing.T) {
	t.Parallel()

	set := func(name string, value any) edit {
		return func(rule, _, _ members) { rule[name] = value }
	}
	setPeak := func(name string, value any) edit {
		return func(_, peak, _ members) { peak[name] = value }
	}
	setRound := func(name string, value any) edit {
		return func(_, _, round members) { round[name] = value }
	}

	neutralRule().refuses(t, []schemaCase{
		{name: "another schema", edit: set("$schema", "./other.schema.json")},
		{name: "unknown member", edit: set("lightness", "linear")},
		{name: "from is a number", edit: set("from", 1)},
		{name: "from in braces", edit: set("from", "{primitive.brand.void}")},
		{name: "from is a role", edit: set("from", "color.surface.page")},
		{name: "from is the whole group", edit: set("from", "primitive")},
		{name: "from inside a role", edit: set("from", "color.primitive.brand.void")},
		{name: "from ends in a dot", edit: set("from", "primitive.brand.")},
		{name: "group is a number", edit: set("group", 1)},
		{name: "group in braces", edit: set("group", "{primitive.neutral}")},
		{name: "group of roles", edit: set("group", "color.surface")},
		{name: "group is every primitive", edit: set("group", "primitive")},
		{name: "group inside a role", edit: set("group", "color.primitive.neutral")},
		{name: "group ends in a dot", edit: set("group", "primitive.neutral.")},
		{name: "to is a number", edit: set("to", 1)},
		{name: "to in braces", edit: set("to", "{primitive.brand.paper}")},
		{name: "to is a role", edit: set("to", "color.surface.page")},
		{name: "to is the whole group", edit: set("to", "primitive")},
		{name: "to inside a role", edit: set("to", "color.primitive.brand.paper")},
		{name: "to ends in a dot", edit: set("to", "primitive.brand.")},
		{name: "peak is a list", edit: set("peak", []any{0.4, 0.019})},
		{name: "unknown member of the peak", edit: setPeak("hue", 290)},
		{name: "chroma of the peak is text", edit: setPeak("chroma", "0.019")},
		{name: "chroma of the peak is 0", edit: setPeak("chroma", 0)},
		{name: "lightness of the peak is text", edit: setPeak("lightness", "0.4")},
		{name: "lightness of the peak is 0", edit: setPeak("lightness", 0)},
		{name: "lightness of the peak is 1", edit: setPeak("lightness", 1)},
		{name: "round is a number", edit: set("round", 4)},
		{name: "unknown member of round", edit: setRound("lightness", 2)},
		{name: "decimals of chroma as text", edit: setRound("chroma", "4")},
		{name: "half a decimal of chroma", edit: setRound("chroma", 4.5)},
		{name: "0 decimals of chroma", edit: setRound("chroma", 0)},
		{name: "10 decimals of chroma", edit: setRound("chroma", 10)},
		{name: "decimals of hue as text", edit: setRound("hue", "2")},
		{name: "half a decimal of hue", edit: setRound("hue", 2.5)},
		{name: "0 decimals of hue", edit: setRound("hue", 0)},
		{name: "10 decimals of hue", edit: setRound("hue", 10)},
		{name: "no schema", edit: func(rule, _, _ members) { delete(rule, "$schema") }},
		{name: "no from", edit: func(rule, _, _ members) { delete(rule, "from") }},
		{name: "no group", edit: func(rule, _, _ members) { delete(rule, "group") }},
		{name: "no to", edit: func(rule, _, _ members) { delete(rule, "to") }},
		{name: "no peak", edit: func(rule, _, _ members) { delete(rule, "peak") }},
		{name: "no chroma of the peak", edit: func(_, peak, _ members) { delete(peak, "chroma") }},
		{name: "no lightness of the peak", edit: func(_, peak, _ members) {
			delete(peak, "lightness")
		}},
		{name: "no round", edit: func(rule, _, _ members) { delete(rule, "round") }},
		{name: "no decimals of chroma", edit: func(_, _, round members) {
			delete(round, "chroma")
		}},
		{name: "no decimals of hue", edit: func(_, _, round members) { delete(round, "hue") }},
	})
}

func TestNeutralSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	neutralRule().describes(t, []string{
		"", "/$schema", "/from", "/group", "/peak", "/peak/chroma", "/peak/lightness", "/round",
		"/round/chroma", "/round/hue", "/to",
	})
}

func neutralRule() decision {
	return decision{
		file:   "rules/neutral.json",
		schema: "rules/neutral.schema.json",
		parts: func(rule members) (peak, round any) {
			return rule["peak"], rule["round"]
		},
	}
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"encoding/json/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/ramp"
)

type (
	edit    = func(rule, peak, round members)
	members = map[string]any
)

type schemaCase struct {
	edit edit
	name string
}

func TestNeutralRuleGivesTheSignedSteps(t *testing.T) {
	t.Parallel()

	rule, err := ramp.Read(readRule(t))
	if err != nil {
		t.Fatal(err)
	}

	if rule.From != "primitive.brand.void" || rule.To != "primitive.brand.paper" {
		t.Errorf("the ends are %s and %s", rule.From, rule.To)
	}

	if rule.Group != "primitive.neutral" {
		t.Errorf("the group is %s", rule.Group)
	}

	neutral, err := ramp.New(
		rule,
		dtcg.Color{Lightness: 0.1015, Chroma: 0.0087, Hue: 273.81},
		dtcg.Color{Lightness: 0.9934, Chroma: 0.00448, Hue: 314.81},
	)
	if err != nil {
		t.Fatal(err)
	}

	for step, want := range map[int]dtcg.Color{
		16: {Lightness: 0.16, Chroma: 0.0107, Hue: 276.5},
		19: {Lightness: 0.19, Chroma: 0.0118, Hue: 277.88},
		20: {Lightness: 0.2, Chroma: 0.0121, Hue: 278.34},
		24: {Lightness: 0.24, Chroma: 0.0135, Hue: 280.18},
		30: {Lightness: 0.3, Chroma: 0.0155, Hue: 282.93},
		38: {Lightness: 0.38, Chroma: 0.0183, Hue: 286.61},
		41: {Lightness: 0.41, Chroma: 0.0188, Hue: 287.99},
		50: {Lightness: 0.5, Chroma: 0.0166, Hue: 292.13},
		52: {Lightness: 0.52, Chroma: 0.0161, Hue: 293.05},
		58: {Lightness: 0.58, Chroma: 0.0146, Hue: 295.81},
		60: {Lightness: 0.6, Chroma: 0.0141, Hue: 296.73},
		66: {Lightness: 0.66, Chroma: 0.0126, Hue: 299.48},
		70: {Lightness: 0.7, Chroma: 0.0117, Hue: 301.32},
		76: {Lightness: 0.76, Chroma: 0.0102, Hue: 304.08},
		77: {Lightness: 0.77, Chroma: 0.0099, Hue: 304.54},
		81: {Lightness: 0.81, Chroma: 0.009, Hue: 306.38},
		86: {Lightness: 0.86, Chroma: 0.0077, Hue: 308.68},
		90: {Lightness: 0.9, Chroma: 0.0068, Hue: 310.52},
		93: {Lightness: 0.93, Chroma: 0.006, Hue: 311.9},
		95: {Lightness: 0.95, Chroma: 0.0055, Hue: 312.81},
		96: {Lightness: 0.96, Chroma: 0.0053, Hue: 313.27},
		99: {Lightness: 0.99, Chroma: 0.0046, Hue: 314.65},
	} {
		got, refusal := neutral.At(step)
		if refusal != nil || got != want {
			t.Errorf("step %d is %+v, %v; want %+v", step, got, refusal, want)
		}
	}
}

func TestNeutralSchemaTakesTheRule(t *testing.T) {
	t.Parallel()

	err := resolveSchema(t).Validate(decodeRule(t))
	if err != nil {
		t.Error(err)
	}
}

func TestNeutralSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	for _, testCase := range []schemaCase{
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
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := resolveSchema(t).Validate(editRule(t, testCase.edit))
			if err != nil {
				t.Error(err)
			}
		})
	}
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

	for _, testCase := range []schemaCase{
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
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if resolveSchema(t).Validate(editRule(t, testCase.edit)) == nil {
				t.Error("the schema takes it")
			}
		})
	}

	if resolveSchema(t).Validate("primitive.brand.void") == nil {
		t.Error("the schema takes a text for the rule")
	}
}

func TestNeutralSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	paths := make([]string, 0)
	pending := map[string]*jsonschema.Schema{"": readSchema(t)}

	for len(pending) > 0 {
		inner := make(map[string]*jsonschema.Schema)

		for path, member := range pending {
			if member.Description == "" {
				t.Errorf("%q has no description", path)
			}

			paths = append(paths, path)

			for name, property := range member.Properties {
				inner[path+"/"+name] = property
			}
		}

		pending = inner
	}

	slices.Sort(paths)

	want := []string{
		"", "/$schema", "/from", "/group", "/peak", "/peak/chroma", "/peak/lightness", "/round",
		"/round/chroma", "/round/hue", "/to",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("the members are %q, want %q", paths, want)
	}
}

func decodeRule(t *testing.T) members {
	t.Helper()

	rule := make(members)

	err := json.Unmarshal(readRule(t), &rule)
	if err != nil {
		t.Fatal(err)
	}

	return rule
}

func editRule(t *testing.T, change edit) members {
	t.Helper()

	rule := decodeRule(t)
	peak, isPeak := rule["peak"].(members)
	round, isRound := rule["round"].(members)

	if !isPeak || !isRound {
		t.Fatalf("no peak or no round in %v", rule)
	}

	change(rule, peak, round)

	if reflect.DeepEqual(rule, decodeRule(t)) {
		t.Fatal("the edit changes nothing")
	}

	return rule
}

func readRule(t *testing.T) []byte {
	t.Helper()

	content, err := os.ReadFile("rules/neutral.json")
	if err != nil {
		t.Fatal(err)
	}

	return content
}

func readSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()

	content, err := os.ReadFile("rules/neutral.schema.json")
	if err != nil {
		t.Fatal(err)
	}

	schema := new(jsonschema.Schema)

	err = json.Unmarshal(content, schema)
	if err != nil {
		t.Fatal(err)
	}

	return schema
}

func resolveSchema(t *testing.T) *jsonschema.Resolved {
	t.Helper()

	resolved, err := readSchema(t).Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}

	return resolved
}

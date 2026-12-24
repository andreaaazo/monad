// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

type signedGap struct {
	from, to, on       string
	least, light, dark float64
}

func TestGapsAreTheSignedOnes(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		t.Run(shown.theme+" "+shown.context+" "+shown.medium, func(t *testing.T) {
			t.Parallel()

			got := gapsOf(t, resolve(t, shown.input()))
			for index := range got {
				got[index].Size = roundedSize(got[index])
			}

			if want := shown.signedGaps(); !slices.Equal(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestGapsHold(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		if refused := refusedGaps(t, resolve(t, shown.input())); len(refused) > 0 {
			t.Errorf("in %+v these do not hold: %+v", shown, refused)
		}
	}
}

func TestConstraintsSchemaTakesTheConstraints(t *testing.T) {
	t.Parallel()

	constraints().takesItself(t)
}

func TestConstraintsSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	constraints().takes(t, []schemaCase{
		{name: "just above no gap", edit: func(_, apart, fading members) {
			apart["least"], fading["least"] = 0.0001, 0.0001
		}},
		{name: "the largest gaps", edit: func(_, apart, fading members) {
			apart["least"], fading["least"] = 1, 100
		}},
		{name: "two tokens, of the shortest reason", edit: func(_, apart, fading members) {
			apart["tokens"] = []any{"color.border.control.$root", "color.data.series.1"}
			fading["tokens"] = apart["tokens"]
			apart["why"], fading["why"] = "?", "?"
		}},
		{name: "one of each", edit: func(whole, _, fading members) {
			whole["fainter"] = []any{fading}
		}},
		{name: "a ground with states", edit: func(_, _, fading members) {
			fading["on"] = "color.action.primary.$root"
		}},
		{name: "a ground with an ordinal", edit: func(_, _, fading members) {
			fading["on"] = "color.data.series.4"
		}},
	})
}

func TestConstraintsSchemaRefusesEachFault(t *testing.T) {
	t.Parallel()

	set := func(name string, value any) edit {
		return func(whole, _, _ members) { whole[name] = value }
	}
	setGround := func(value any) edit {
		return func(_, _, fading members) { fading["on"] = value }
	}
	page := "color.surface.page"

	constraints().refuses(t, []schemaCase{
		{name: "another schema", edit: set("$schema", "./other.schema.json")},
		{name: "unknown member", edit: set("description", "The gaps.")},
		{name: "distinct as members", edit: set("distinct", members{})},
		{name: "nothing distinct", edit: set("distinct", make([]any, 0))},
		{name: "distinct holds a path", edit: set("distinct", []any{page})},
		{name: "fainter as members", edit: set("fainter", members{})},
		{name: "nothing fainter", edit: set("fainter", make([]any, 0))},
		{name: "fainter holds a path", edit: set("fainter", []any{page})},
		{name: "distinct written twice", edit: func(whole, apart, _ members) {
			whole["distinct"] = []any{apart, maps.Clone(apart)}
		}},
		{name: "fainter written twice", edit: func(whole, _, fading members) {
			whole["fainter"] = []any{fading, maps.Clone(fading)}
		}},
		{name: "a ground of the distinct", edit: func(_, apart, _ members) { apart["on"] = page }},
		{name: "a ground that is a number", edit: setGround(1)},
		{name: "a ground that is a list", edit: setGround([]any{page})},
		{name: "a ground in braces", edit: setGround("{color.surface.page}")},
		{name: "a ground that is a primitive", edit: setGround("primitive.brand.void")},
		{name: "a ground that is every role", edit: setGround("color")},
		{name: "a ground inside another name", edit: setGround("my." + page)},
		{name: "a ground with slashes", edit: setGround("color/surface/page")},
		{name: "a ground with a capital", edit: setGround("color.Surface.page")},
		{name: "a ground past its root", edit: setGround(page + ".$root.x")},
		{name: "a ground with two roots", edit: setGround(page + ".$root.$root")},
		{name: "a ground with a slash and its root", edit: setGround(page + "/$root")},
		{name: "a ground that ends in a dot", edit: setGround(page + ".")},
		{name: "distinct by more than 1", edit: func(_, apart, _ members) {
			apart["least"] = 1.0001
		}},
		{name: "fainter by more than 100", edit: func(_, _, fading members) {
			fading["least"] = 100.1
		}},
		{name: "no schema", edit: func(whole, _, _ members) { delete(whole, "$schema") }},
		{name: "no distinct", edit: func(whole, _, _ members) { delete(whole, "distinct") }},
		{name: "no fainter", edit: func(whole, _, _ members) { delete(whole, "fainter") }},
		{name: "no ground", edit: func(_, _, fading members) { delete(fading, "on") }},
	})
}

func TestConstraintsSchemaRefusesEachFaultOfAGroup(t *testing.T) {
	t.Parallel()

	ink, page := "color.text.primary", "color.surface.page"

	for kind, change := range map[string]func(func(group members)) edit{
		"distinct": func(change func(members)) edit {
			return func(_, apart, _ members) { change(apart) }
		},
		"fainter": func(change func(members)) edit {
			return func(_, _, fading members) { change(fading) }
		},
	} {
		set := func(name string, value any) edit {
			return change(func(group members) { group[name] = value })
		}
		unset := func(name string) edit {
			return change(func(group members) { delete(group, name) })
		}

		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			constraints().refuses(t, []schemaCase{
				{name: "unknown member", edit: set("fg", page)},
				{name: "least as text", edit: set("least", "0.04")},
				{name: "least 0", edit: set("least", 0)},
				{name: "tokens as a path", edit: set("tokens", ink)},
				{name: "one token", edit: set("tokens", []any{ink})},
				{name: "a token twice", edit: set("tokens", []any{ink, page, ink})},
				{name: "a number", edit: set("tokens", []any{1, ink})},
				{name: "braces", edit: set("tokens", []any{"{" + ink + "}", page})},
				{name: "a primitive", edit: set("tokens", []any{"primitive.brand.void", ink})},
				{name: "a primitive last", edit: set("tokens", []any{ink, "primitive.brand.void"})},
				{name: "every role", edit: set("tokens", []any{"color", ink})},
				{name: "another name", edit: set("tokens", []any{"my." + ink, page})},
				{name: "slashes", edit: set("tokens", []any{"color/text/primary", page})},
				{name: "a capital", edit: set("tokens", []any{"color.Text.primary", page})},
				{name: "past its root", edit: set("tokens", []any{ink + ".$root.x", page})},
				{name: "two roots", edit: set("tokens", []any{ink + ".$root.$root", page})},
				{name: "a slash and its root", edit: set("tokens", []any{ink + "/$root", page})},
				{name: "a dot at the end", edit: set("tokens", []any{ink + ".", page})},
				{name: "why is a number", edit: set("why", 1)},
				{name: "why is empty", edit: set("why", "")},
				{name: "no least", edit: unset("least")},
				{name: "no tokens", edit: unset("tokens")},
				{name: "no why", edit: unset("why")},
			})
		})
	}
}

func TestConstraintsSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	constraints().describes(t, []string{
		"", "/$schema", "/distinct", "/distinct/*", "/distinct/*/least", "/distinct/*/tokens",
		"/distinct/*/tokens/*", "/distinct/*/why", "/fainter", "/fainter/*", "/fainter/*/least",
		"/fainter/*/on", "/fainter/*/tokens", "/fainter/*/tokens/*", "/fainter/*/why",
	})
}

func (shown view) signedGaps() []contrast.Gap {
	signedGaps := signedGaps()
	gaps := make([]contrast.Gap, 0, len(signedGaps))

	for _, signed := range signedGaps {
		gap := contrast.Gap{
			From: "color." + signed.from, To: "color." + signed.to, On: signed.on,
			Size: signed.light, Least: signed.least,
		}
		if shown.theme == "dark" || shown.context == "brand" {
			gap.Size = signed.dark
		}

		gaps = append(gaps, gap)
	}

	return gaps
}

func constraints() decision {
	return decision{
		file:   "constraints.json",
		schema: "constraints.schema.json",
		parts: func(file members) (apart, fading any) {
			distinct, isDistinct := file["distinct"].([]any)
			fainter, isFainter := file["fainter"].([]any)

			if !isDistinct || !isFainter || len(distinct) == 0 || len(fainter) == 0 {
				return nil, nil
			}

			return distinct[0], fainter[0]
		},
	}
}

func gapsOf(t *testing.T, tokens []dtcg.Token) []contrast.Gap {
	t.Helper()

	read, err := contrast.ReadConstraints(constraints().read(t))
	if err != nil {
		t.Fatal(err)
	}

	gaps, err := read.Measure(tokens)
	if err != nil {
		t.Fatal(err)
	}

	return gaps
}

func refusedGaps(t *testing.T, tokens []dtcg.Token) []contrast.Gap {
	t.Helper()

	return slices.DeleteFunc(gapsOf(t, tokens), contrast.Gap.Holds)
}

func roundedSize(gap contrast.Gap) float64 {
	if gap.On != "" {
		return math.Round(gap.Size*10) / 10
	}

	return math.Round(gap.Size*100) / 100
}

func signedGaps() []signedGap {
	page := "color.surface.page"

	return []signedGap{
		{"action.primary.$root", "action.primary.hover", "", 0.04, 0.1, 0.05},
		{"action.primary.$root", "action.primary.pressed", "", 0.04, 0.18, 0.09},
		{"action.primary.hover", "action.primary.pressed", "", 0.04, 0.08, 0.04},
		{"data.series.1", "data.series.2", page, 8, 10.2, 9.8},
		{"data.series.2", "data.series.3", page, 8, 10.4, 8.7},
		{"data.series.3", "data.series.4", page, 8, 11.5, 10.2},
		{"data.step", "data.series.$root", page, 14, 14.5, 46.9},
		{"text.primary", "text.secondary", page, 10, 11.4, 18.2},
		{"text.secondary", "text.placeholder", page, 10, 15.6, 16.8},
	}
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package ramp

import (
	"reflect"
	"slices"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestGenerateGivesEachNamedStepOnce(t *testing.T) {
	t.Parallel()

	got, err := Generate(steps(), declared("a.steps.71", "a.dark", "a.steps.33", "a.steps.71"))
	checkRefusal(t, err, nil)

	want := []dtcg.Token{
		{
			Path:        "a.steps.33",
			Description: "Step 33 of a.steps, between a.dark and a.light.",
			Value:       dtcg.Color{Lightness: 0.33, Chroma: 0.027, Hue: 31.5},
		},
		{
			Path:        "a.steps.71",
			Description: "Step 71 of a.steps, between a.dark and a.light.",
			Value:       dtcg.Color{Lightness: 0.71, Chroma: 0.03, Hue: 50.5},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGenerateOrdersStepsByNumber(t *testing.T) {
	t.Parallel()

	tokens := declared("a.steps.10", "a.steps.9")
	tokens[0].Value = dtcg.Color{Lightness: 0.05, Chroma: 0.01, Hue: 20}

	got, err := Generate(steps(), tokens)
	checkRefusal(t, err, nil)

	if len(got) != 2 || got[0].Path != "a.steps.9" || got[1].Path != "a.steps.10" {
		t.Errorf("got %+v, want steps 9 and 10", got)
	}
}

func TestGenerateRefusesWhatItCannotDerive(t *testing.T) {
	t.Parallel()

	twice := append(declared("a.steps.33"), declared()[0])
	again := append(declared("a.steps.33"), dtcg.Token{Path: "a.dark", Alias: "a.light"})
	aliased := declared("a.steps.33")
	aliased[0] = dtcg.Token{Path: "a.dark", Alias: "a.light"}

	weighed := declared("a.steps.33")
	weighed[0] = dtcg.Token{Path: "a.dark", Value: dtcg.FontWeight(400)}

	faint := declared("a.steps.33")
	faint[1].Value = dtcg.Translucent{Color: light(), Alpha: 0.5}

	for _, testCase := range []struct {
		want   error
		name   string
		tokens []dtcg.Token
	}{
		{name: "end that lets something through", tokens: faint, want: ErrEnd},
		{name: "no dark end", tokens: declared("a.steps.33")[1:], want: ErrEnd},
		{name: "no light end", tokens: declared()[:1], want: ErrEnd},
		{name: "end declared twice", tokens: twice, want: ErrEnd},
		{name: "end declared again as an alias", tokens: again, want: ErrEnd},
		{name: "end is an alias", tokens: aliased, want: ErrEnd},
		{name: "end is a weight", tokens: weighed, want: ErrEnd},
		{name: "no step named", tokens: declared("a.dark"), want: ErrNoStep},
		{name: "step of another group", tokens: declared("a.steps2.33"), want: ErrNoStep},
		{name: "step is a word", tokens: declared("a.steps.mid"), want: ErrName},
		{name: "step with a leading 0", tokens: declared("a.steps.033"), want: ErrName},
		{name: "step inside a group", tokens: declared("a.steps.33.hover"), want: ErrName},
		{name: "step with a sign", tokens: declared("a.steps.+33"), want: ErrName},
		{name: "step past an end", tokens: declared("a.steps.95"), want: ErrStep},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := Generate(steps(), testCase.tokens)
			checkRefusal(t, err, testCase.want)
		})
	}

	flat := steps()
	flat.Peak = Peak{}

	_, err := Generate(flat, declared("a.steps.33"))
	checkRefusal(t, err, ErrPeak)
}

func declared(aliases ...string) []dtcg.Token {
	tokens := []dtcg.Token{
		{Path: "a.dark", Value: dark()},
		{Path: "a.light", Value: light()},
	}

	return slices.AppendSeq(tokens, func(yield func(dtcg.Token) bool) {
		for _, alias := range aliases {
			if !yield(dtcg.Token{Path: "role", Alias: alias}) {
				return
			}
		}
	})
}

func steps() *Rule {
	return &Rule{
		From: "a.dark", Group: "a.steps", To: "a.light", Peak: middle(), Round: thousandths(),
	}
}

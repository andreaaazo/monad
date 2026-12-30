// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package contrast

import (
	"encoding/json/v2"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestReadConstraintsGivesEveryMember(t *testing.T) {
	t.Parallel()

	got, err := ReadConstraints([]byte(`{
		"$schema": "./any.schema.json",
		"distinct": [
			{"least": 0.05, "tokens": ["a.rest", "a.held"], "why": "Two states."},
			{"least": 1, "tokens": ["a.on", "a.off"]}
		],
		"fainter": [
			{"least": 7.5, "on": "a.ground", "tokens": ["a.one", "a.two", "a.three"], "why": "A."},
			{"least": 12, "on": "a.other", "tokens": ["a.two", "a.one"]}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}

	want := &Constraints{
		Schema: "./any.schema.json",
		Distinct: []Distinct{
			{Least: 0.05, Tokens: []string{"a.rest", "a.held"}, Why: "Two states."},
			{Least: 1, Tokens: []string{"a.on", "a.off"}},
		},
		Fainter: []Fainter{
			{
				Least: 7.5, On: "a.ground", Tokens: []string{"a.one", "a.two", "a.three"},
				Why: "A.",
			},
			{Least: 12, On: "a.other", Tokens: []string{"a.two", "a.one"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadConstraintsRefusesWhatWouldLetGapsPass(t *testing.T) {
	t.Parallel()

	const (
		apart  = `{"least":0.1,"tokens":["a","b"]}`
		fading = `{"least":8,"on":"c","tokens":["a","b"]}`
	)

	distinct := func(groups string) string {
		return `{"distinct":` + groups + `,"fainter":[` + fading + `]}`
	}
	fainter := func(groups string) string {
		return `{"distinct":[` + apart + `],"fainter":` + groups + `}`
	}

	for _, testCase := range []struct {
		want    error
		name    string
		content string
		text    string
	}{
		{
			want: ErrFew, name: "no tokens, first",
			content: distinct(`[{"least":0.1},` + apart + `]`),
			text:    `contrast: fewer than two tokens: "/distinct/0"`,
		},
		{
			want: ErrFew, name: "tokens null, last",
			content: distinct(`[` + apart + `,{"least":0.1,"tokens":null}]`),
			text:    `contrast: fewer than two tokens: "/distinct/1"`,
		},
		{
			want: ErrFew, name: "one token apart",
			content: distinct(`[{"least":0.1,"tokens":["a"]}]`),
			text:    `contrast: fewer than two tokens: "/distinct/0"`,
		},
		{
			want: ErrFew, name: "one token that fades, first",
			content: fainter(`[{"least":8,"on":"c","tokens":["a"]},` + fading + `]`),
			text:    `contrast: fewer than two tokens: "/fainter/0"`,
		},
		{
			want: ErrFew, name: "no token that fades, last",
			content: fainter(`[` + fading + `,{"least":8,"on":"c","tokens":[]}]`),
			text:    `contrast: fewer than two tokens: "/fainter/1"`,
		},
		{
			want: ErrGround, name: "no ground, first",
			content: fainter(`[{"least":8,"tokens":["a","b"]},` + fading + `]`),
			text:    `contrast: rule without a ground: "/fainter/0"`,
		},
		{
			want: ErrGround, name: "ground null, last",
			content: fainter(`[` + fading + `,{"least":8,"on":null,"tokens":["a","b"]}]`),
			text:    `contrast: rule without a ground: "/fainter/1"`,
		},
		{
			want: ErrLeast, name: "no least, first",
			content: distinct(`[{"tokens":["a","b"]},` + apart + `]`),
			text:    `contrast: no least gap above 0: "/distinct/0"`,
		},
		{
			want: ErrLeast, name: "least null, last",
			content: distinct(`[` + apart + `,{"least":null,"tokens":["a","b"]}]`),
			text:    `contrast: no least gap above 0: "/distinct/1"`,
		},
		{
			want: ErrLeast, name: "least 0",
			content: fainter(`[{"least":0,"on":"c","tokens":["a","b"]}]`),
			text:    `contrast: no least gap above 0: "/fainter/0"`,
		},
		{
			want: ErrLeast, name: "least below 0",
			content: fainter(`[` + fading + `,{"least":-8,"on":"c","tokens":["a","b"]}]`),
			text:    `contrast: no least gap above 0: "/fainter/1"`,
		},
		{
			want: ErrRules, name: "no distinct", content: `{"fainter":[` + fading + `]}`,
			text: `contrast: no rule: "/distinct"`,
		},
		{
			want: ErrRules, name: "distinct null", content: distinct(`null`),
			text: `contrast: no rule: "/distinct"`,
		},
		{
			want: ErrRules, name: "distinct empty", content: distinct(`[]`),
			text: `contrast: no rule: "/distinct"`,
		},
		{
			want: ErrRules, name: "no fainter", content: `{"distinct":[` + apart + `]}`,
			text: `contrast: no rule: "/fainter"`,
		},
		{
			want: ErrRules, name: "fainter null", content: fainter(`null`),
			text: `contrast: no rule: "/fainter"`,
		},
		{
			want: ErrRules, name: "fainter empty", content: fainter(`[]`),
			text: `contrast: no rule: "/fainter"`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := ReadConstraints([]byte(testCase.content))
			if !errors.Is(err, testCase.want) || err.Error() != testCase.text {
				t.Errorf("refused as %v, want %s", err, testCase.text)
			}
		})
	}
}

func TestReadConstraintsRefusesWhatIsNoFileOfConstraints(t *testing.T) {
	t.Parallel()

	for _, content := range []string{
		`{`, `[]`, `{"distinct":{},"fainter":[]}`, `{"distinct":[],"distinct":[],"fainter":[]}`,
		`{"distinct":[{"least":"0.1","tokens":["a","b"]}]}`,
		`{"fainter":[{"least":8,"on":["c"],"tokens":["a","b"]}]}`,
	} {
		_, err := ReadConstraints([]byte(content))
		if err == nil || !strings.HasPrefix(err.Error(), "contrast: constraints not readable: ") {
			t.Errorf("%s gives %v, want an error of the decoder", content, err)
		}
	}

	for _, content := range []string{
		`{"distinct":[],"fainter":[],"orders":[]}`,
		`{"distinct":[{"least":0.1,"on":"c","tokens":["a","b"]}]}`,
		`{"fainter":[{"least":8,"ground":"c","tokens":["a","b"]}]}`,
	} {
		_, err := ReadConstraints([]byte(content))
		if !errors.Is(err, json.ErrUnknownName) {
			t.Errorf("%s gives %v, want %v", content, err, json.ErrUnknownName)
		}
	}
}

func TestMeasureGivesEachGap(t *testing.T) {
	t.Parallel()

	constraints := &Constraints{
		Distinct: []Distinct{
			{Least: 0.3, Tokens: []string{"fog", "coal", "ash"}},
			{Least: 0.1, Tokens: []string{"sheet", "night"}},
			{Least: 0.2, Tokens: []string{"plum", "ash"}},
		},
		Fainter: []Fainter{
			{Least: 9, On: "sheet", Tokens: []string{"coal", "ash", "fog"}},
			{Least: 7, On: "night", Tokens: []string{"sheet", "fog", "ash"}},
			{Least: 8, On: "night", Tokens: []string{"coal", "ash"}},
			{Least: 6, On: "coal", Tokens: []string{"ash", "sheet", "fog"}},
			{Least: 5, On: "ash", Tokens: []string{"sheet", "coal"}},
		},
	}

	got, err := constraints.Measure(greys())
	if err != nil {
		t.Fatal(err)
	}

	for index := range got {
		got[index].Size = math.Round(got[index].Size*1e6) / 1e6
	}

	want := []Gap{
		{From: "fog", To: "coal", Size: 0.5004, Least: 0.3},
		{From: "fog", To: "ash", Size: 0.2004, Least: 0.3},
		{From: "coal", To: "ash", Size: 0.3, Least: 0.3},
		{From: "sheet", To: "night", Size: 1, Least: 0.1},
		{From: "plum", To: "ash", Least: 0.2},
		{From: "coal", To: "ash", On: "sheet", Size: 33.207214, Least: 9},
		{From: "ash", To: "fog", On: "sheet", Size: 31.82029, Least: 9},
		{From: "sheet", To: "fog", On: "night", Size: 40.420233, Least: 7},
		{From: "fog", To: "ash", On: "night", Size: 32.700655, Least: 7},
		{From: "coal", To: "ash", On: "night", Size: -34.763845, Least: 8},
		{From: "ash", To: "sheet", On: "coal", Size: -73.120888, Least: 6},
		{From: "sheet", To: "fog", On: "coal", Size: 40.420233, Least: 6},
		{From: "sheet", To: "coal", On: "ash", Size: 41.15216, Least: 5},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestMeasureRefusesEachFaultOfAConstraintByName(t *testing.T) {
	t.Parallel()

	const (
		outside = `contrast: color outside sRGB: "neon"`
		styled  = `contrast: path that names no whole color: "text"`
		through = `contrast: path that names no whole color: "veil"`
		twice   = `contrast: pair measured twice: "coal"`
		unnamed = `contrast: path that names no whole color: "cole"`
	)

	apart := func(tokens ...string) Constraints {
		return Constraints{Distinct: []Distinct{{Least: 0.1, Tokens: tokens}}}
	}
	fading := func(ground string, tokens ...string) Constraints {
		return Constraints{Fainter: []Fainter{{Least: 8, On: ground, Tokens: tokens}}}
	}

	for _, testCase := range []struct {
		want        error
		name        string
		text        string
		constraints Constraints
	}{
		{
			want: ErrPath, name: "first apart is none", text: unnamed,
			constraints: apart("cole", "ash"),
		},
		{
			want: ErrPath, name: "last apart is none", text: unnamed,
			constraints: apart("ash", "cole"),
		},
		{
			want: ErrPath, name: "first that fades is none", text: unnamed,
			constraints: fading("sheet", "cole", "ash"),
		},
		{
			want: ErrPath, name: "last that fades is none", text: unnamed,
			constraints: fading("sheet", "ash", "cole"),
		},
		{
			want: ErrPath, name: "ground is none", text: unnamed,
			constraints: fading("cole", "coal", "ash"),
		},
		{
			want: ErrPath, name: "one apart is a style", text: styled,
			constraints: apart("text", "ash"),
		},
		{
			want: ErrPath, name: "one that fades is a style", text: styled,
			constraints: fading("sheet", "text", "ash"),
		},
		{
			want: ErrPath, name: "ground is a style", text: styled,
			constraints: fading("text", "coal", "ash"),
		},
		{
			want: ErrPath, name: "one apart lets something through", text: through,
			constraints: apart("veil", "ash"),
		},
		{
			want: ErrPath, name: "one that fades lets something through", text: through,
			constraints: fading("sheet", "veil", "ash"),
		},
		{
			want: ErrPath, name: "ground lets something through", text: through,
			constraints: fading("veil", "coal", "ash"),
		},
		{
			want: ErrPath, name: "first constraint", text: unnamed,
			constraints: Constraints{Distinct: []Distinct{
				{Least: 0.1, Tokens: []string{"cole", "ash"}},
				{Least: 0.1, Tokens: []string{"coal", "ash"}},
			}},
		},
		{
			want: ErrPath, name: "first order", text: unnamed,
			constraints: Constraints{Fainter: []Fainter{
				{Least: 8, On: "sheet", Tokens: []string{"cole", "ash"}},
				{Least: 8, On: "sheet", Tokens: []string{"coal", "ash"}},
			}},
		},
		{
			want: ErrGamut, name: "first apart outside sRGB", text: outside,
			constraints: apart("neon", "ash"),
		},
		{
			want: ErrGamut, name: "last apart outside sRGB", text: outside,
			constraints: apart("ash", "neon"),
		},
		{
			want: ErrGamut, name: "one that fades outside sRGB", text: outside,
			constraints: fading("sheet", "neon", "ash"),
		},
		{
			want: ErrGamut, name: "ground outside sRGB", text: outside,
			constraints: fading("neon", "coal", "ash"),
		},
		{
			want: ErrRepeated, name: "two apart twice", text: twice,
			constraints: Constraints{Distinct: []Distinct{
				{Least: 0.2, Tokens: []string{"coal", "ash"}},
				{Least: 0.1, Tokens: []string{"fog", "coal", "ash"}},
			}},
		},
		{
			want: ErrRepeated, name: "two that fade twice", text: twice,
			constraints: Constraints{Fainter: []Fainter{
				{Least: 8, On: "sheet", Tokens: []string{"coal", "ash", "fog"}},
				{Least: 9, On: "sheet", Tokens: []string{"coal", "ash"}},
			}},
		},
		{
			want: ErrRepeated, name: "two apart, the other way round", text: twice,
			constraints: Constraints{Distinct: []Distinct{
				{Least: 0.1, Tokens: []string{"ash", "coal"}},
				{Least: 0.2, Tokens: []string{"coal", "ash"}},
			}},
		},
		{
			want: ErrRepeated, name: "two that fade, the other way round", text: twice,
			constraints: Constraints{Fainter: []Fainter{
				{Least: 8, On: "sheet", Tokens: []string{"ash", "coal"}},
				{Least: 8, On: "sheet", Tokens: []string{"coal", "ash"}},
			}},
		},
		{
			want: ErrRepeated, name: "two that fade twice in one group", text: twice,
			constraints: fading("sheet", "ash", "coal", "ash"),
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := testCase.constraints.Measure(greys())
			if !errors.Is(err, testCase.want) || err.Error() != testCase.text {
				t.Errorf("refused as %v, want %s", err, testCase.text)
			}
		})
	}
}

func TestGapHoldsFromItsLeast(t *testing.T) {
	t.Parallel()

	for size, want := range map[float64]bool{
		-2: false, 0: false, 0.99: false, 1 - 1.1e-9: false, 1 - 1e-9: true, 1: true, 2: true,
	} {
		if got := (Gap{Size: size, Least: 1}).Holds(); got != want {
			t.Errorf("a gap of %v from 1 holds is %v, want %v", size, got, want)
		}
	}
}

func greys() []dtcg.Token {
	return []dtcg.Token{
		{Path: "ash", Value: dtcg.Color{Lightness: 0.6}},
		{Path: "coal", Value: dtcg.Color{Lightness: 0.3}},
		{Path: "fog", Value: dtcg.Color{Lightness: 0.8004}},
		{Path: "neon", Value: dtcg.Color{Lightness: 0.7, Chroma: 0.4, Hue: 150}},
		{Path: "night", Value: dtcg.Color{}},
		{Path: "plum", Value: dtcg.Color{Lightness: 0.6, Chroma: 0.1, Hue: 300}},
		{Path: "sheet", Value: dtcg.Color{Lightness: 1}},
		{Path: "text", Value: dtcg.Typography{}},
		{Path: "veil", Value: dtcg.Translucent{Lightness: 0.8, Alpha: 0.5}},
	}
}

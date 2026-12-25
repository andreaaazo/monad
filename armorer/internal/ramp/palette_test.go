// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of refusals are the specification.
package ramp

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestGeneratePaletteGivesEachFamilyItsSteps(t *testing.T) {
	t.Parallel()

	palette := hues()

	got, err := GeneratePalette(palette, declared("a.hues.30.50", "a.hues.30.71", "a.other.9"))
	checkRefusal(t, err, nil)

	if !reflect.DeepEqual(palette, hues()) {
		t.Errorf("the palette is now %+v", palette)
	}

	want := []dtcg.Token{
		{
			Path: "a.hues.30.33", Description: "Step 33 of a.hues.30. Warm.",
			Value: dtcg.Color{Lightness: 0.33, Chroma: 0.025, Hue: 29.6},
		},
		{
			Path: "a.hues.30.50", Description: "Step 50 of a.hues.30. Warm.",
			Value: dtcg.Color{Lightness: 0.5, Chroma: 0.04, Hue: 29.6},
		},
		{
			Path: "a.hues.30.71", Description: "Step 71 of a.hues.30. Warm.",
			Value: dtcg.Color{Lightness: 0.71, Chroma: 0.03, Hue: 29.6},
		},
		{
			Path: "a.hues.200.33", Description: "Step 33 of a.hues.200. Cool.",
			Value: dtcg.Color{Lightness: 0.33, Chroma: 0.03, Hue: 200},
		},
		{
			Path: "a.hues.200.71", Description: "Step 71 of a.hues.200. Cool.",
			Value: dtcg.Color{Lightness: 0.71, Chroma: 0.035, Hue: 200},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGeneratePaletteTakesHuesAtTheEdgesOfATurn(t *testing.T) {
	t.Parallel()

	palette := hues()
	palette.Families[0].Hue, palette.Families[1].Hue = 0.4, 359.4
	palette.Steps = []int{33}

	got, err := GeneratePalette(palette, declared())
	checkRefusal(t, err, nil)

	if len(got) != 2 || got[0].Path != "a.hues.0.33" || got[1].Path != "a.hues.359.33" {
		t.Errorf("got %+v, want the families 0 and 359", got)
	}
}

func TestGeneratePaletteRefusesAPaletteItCannotDerive(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		want   error
		change func(whole *Palette, second *Family)
		name   string
		said   string
	}{
		{
			name: "no family", want: ErrEmpty, said: ": a.hues",
			change: func(whole *Palette, _ *Family) { whole.Families = nil },
		},
		{
			name: "no step", want: ErrEmpty, said: ": a.hues",
			change: func(whole *Palette, _ *Family) { whole.Steps = nil },
		},
		{
			name: "no round", want: ErrRound, said: "a.hues.30: ",
			change: func(whole *Palette, _ *Family) { whole.Round = Round{} },
		},
		{
			name: "no description", want: ErrDescription, said: ": a.hues.200",
			change: func(_ *Palette, second *Family) { second.Description = "" },
		},
		{
			name: "no hue", want: ErrHue, said: ": 0",
			change: func(_ *Palette, second *Family) { second.Hue = 0 },
		},
		{
			name: "no peak", want: ErrPeak, said: "a.hues.200: ",
			change: func(_ *Palette, second *Family) { second.Peak = Peak{} },
		},
		{
			name: "a hue under 0", want: ErrHue, said: ": -0.6",
			change: func(_ *Palette, second *Family) { second.Hue = -0.6 },
		},
		{
			name: "a hue that rounds to a turn", want: ErrHue, said: ": 359.5",
			change: func(_ *Palette, second *Family) { second.Hue = 359.5 },
		},
		{
			name: "a hue past a turn", want: ErrHue, said: ": 387",
			change: func(_ *Palette, second *Family) { second.Hue = 387 },
		},
		{
			name: "one name for two hues", want: ErrHue, said: ": 30.4",
			change: func(_ *Palette, second *Family) { second.Hue = 30.4 },
		},
		{
			name: "a step past an end", want: ErrStep, said: "a.hues.30: ",
			change: func(whole *Palette, _ *Family) { whole.Steps = []int{95} },
		},
		{
			name: "a step outside sRGB", want: ErrGamut, said: "a.hues.200: ",
			change: func(_ *Palette, second *Family) { second.Peak.Chroma = 0.3 },
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			palette := hues()
			testCase.change(palette, &palette.Families[1])

			_, err := GeneratePalette(palette, declared())
			checkRefusal(t, err, testCase.want)

			if err == nil || !strings.Contains(err.Error(), testCase.said) {
				t.Errorf("got %v, want it to say %q", err, testCase.said)
			}
		})
	}
}

func TestGeneratePaletteRefusesTokensWithoutAnEndOrWithAWordForAStep(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		want   error
		name   string
		tokens []dtcg.Token
	}{
		{name: "no dark end", tokens: declared()[1:], want: ErrEnd},
		{name: "no light end", tokens: declared()[:1], want: ErrEnd},
		{name: "step is a word", tokens: declared("a.hues.30.mid"), want: ErrName},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := GeneratePalette(hues(), testCase.tokens)
			checkRefusal(t, err, testCase.want)
		})
	}
}

func TestReadPaletteGivesEveryMember(t *testing.T) {
	t.Parallel()

	got, err := ReadPalette([]byte(`{
		"$schema": "./any.schema.json",
		"families": [
			{"description": "Warm.", "hue": 29.6, "peak": {"chroma": 0.04, "lightness": 0.5}},
			{"description": "Cool.", "hue": 200, "peak": {"chroma": 0.045, "lightness": 0.55}}
		],
		"from": "a.dark",
		"group": "a.hues",
		"round": {"chroma": 0.005, "hue": 0.1},
		"steps": [71, 33],
		"to": "a.light"
	}`))
	checkRefusal(t, err, nil)

	want := hues()
	want.Schema = "./any.schema.json"

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadPaletteRefusesAMissingPathAndAnUnknownMember(t *testing.T) {
	t.Parallel()

	for missing, content := range map[string]string{
		"from":  `{"group":"g","to":"b"}`,
		"group": `{"from":"a","to":"b"}`,
		"to":    `{"from":"a","group":"g"}`,
	} {
		_, err := ReadPalette([]byte(content))
		if !errors.Is(err, ErrPath) || !strings.HasSuffix(err.Error(), ": "+missing) {
			t.Errorf("got %v, want %v: %s", err, ErrPath, missing)
		}
	}

	_, err := ReadPalette([]byte(`{"from":"a","group":"g","to":"b","peak":{}}`))
	if err == nil || errors.Is(err, ErrPath) {
		t.Errorf("got %v, want the refusal of the decoder", err)
	}
}

func hues() *Palette {
	return &Palette{
		From: "a.dark", Group: "a.hues", To: "a.light",
		Families: []Family{
			{Description: "Warm.", Hue: 29.6, Peak: middle()},
			{Description: "Cool.", Hue: 200, Peak: Peak{Chroma: 0.045, Lightness: 0.55}},
		},
		Steps: []int{71, 33}, Round: Round{Chroma: 0.005, Hue: 0.1},
	}
}

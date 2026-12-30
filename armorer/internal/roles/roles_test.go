// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Test names and literals are the specification.
package roles

import (
	"errors"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const written = `Made by hand.

## ` + "`a.ink`" + `

| Role | What it is for | Night | Day | Dusk |
| --- | --- | --- | --- | --- |
| ` + "`a.ink`" + ` | The words. | ` + "`#636363` | `#000000` | `#030306`" + ` |
| ` + "`a.ink.hover`" + ` | The words, under the pointer. By day, a line too. | ` +
	"`#B184FF` | `#BF8557` | `#636363`" + ` |

## ` + "`a.ground`" + `

| Role | What it is for | Night | Day | Dusk |
| --- | --- | --- | --- | --- |
| ` + "`a.ground.page.wide`" + ` | The page. | ` + "`#030306` | `#636363` | `#B184FF`" + ` |

## ` + "`b`" + `

| Role | What it is for | Night | Day | Dusk |
| --- | --- | --- | --- | --- |
| ` + "`b`" + ` | A dot. | ` + "`#BF8557`, alpha 0.0000001 | `#B184FF` | `#000000`" + ` |
`

type edit func(permutations []dtcg.Permutation)

func TestWriteGivesTheWholePage(t *testing.T) {
	t.Parallel()

	got, err := page().Write(choices())
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != written {
		t.Errorf("got %s", got)
	}
}

func TestWriteRefusesWhatThePageCannotSay(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		change edit
		want   error
		name   string
		says   string
	}{
		{
			name: "no view for a column", want: ErrView,
			says: "Day, map[mode:day place:home]: not one view",
			change: func(permutations []dtcg.Permutation) {
				permutations[2].Input = dtcg.Input{"mode": "day", "place": "home", "size": "big"}
			},
		},
		{
			name: "two views for a column", want: ErrView,
			says: "Night, map[mode:night place:cave]: not one view",
			change: func(permutations []dtcg.Permutation) {
				permutations[0].Input = dtcg.Input{"mode": "night", "place": "cave"}
			},
		},
		{
			name: "a role less in the second column", want: ErrRoles,
			says: "Day: other roles than the first column",
			change: func(permutations []dtcg.Permutation) {
				permutations[2].Tokens = permutations[2].Tokens[:3]
			},
		},
		{
			name: "a role more in the second column", want: ErrRoles,
			says: "Day: other roles than the first column",
			change: func(permutations []dtcg.Permutation) {
				permutations[1].Tokens = permutations[1].Tokens[:3]
			},
		},
		{
			name: "a role of another name in the second column", want: ErrRoles,
			says: "Day: other roles than the first column",
			change: func(permutations []dtcg.Permutation) {
				permutations[2].Tokens[0].Path = "a.ink"
			},
		},
		{
			name: "a length in the first column", want: ErrColor,
			says: "a.ink in Night holds a value that is no color",
			change: func(permutations []dtcg.Permutation) {
				permutations[1].Tokens[0].Value = dtcg.Dimension{Value: 18, Unit: dtcg.Pixel}
			},
		},
		{
			name: "no value in the second column", want: ErrColor,
			says: "b in Day holds a value that is no color",
			change: func(permutations []dtcg.Permutation) {
				permutations[2].Tokens[3].Value = nil
			},
		},
		{
			name: "a color just outside sRGB", want: ErrGamut,
			says: "a.ink.hover in Night: color outside sRGB",
			change: func(permutations []dtcg.Permutation) {
				permutations[1].Tokens[1].Value = dtcg.Color{
					Lightness: 0.709587963, Chroma: 0.1769019977, Hue: 298.81,
				}
			},
		},
		{
			name: "no words in the first column", want: ErrWords,
			says: "a.ink in Night: no words that a row can hold",
			change: func(permutations []dtcg.Permutation) {
				permutations[1].Tokens[0].Description = ""
			},
		},
		{
			name: "a space for words in the second column", want: ErrWords,
			says: "b in Day: no words that a row can hold",
			change: func(permutations []dtcg.Permutation) {
				permutations[2].Tokens[3].Description = " "
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			permutations := choices()
			testCase.change(permutations)

			got, err := page().Write(permutations)
			if !errors.Is(err, testCase.want) || err.Error() != testCase.says {
				t.Errorf("got %v, want %s", err, testCase.says)
			}

			if got != nil {
				t.Errorf("got %s beside the refusal", got)
			}
		})
	}
}

func TestWriteRefusesTheSignsThatBreakItsTable(t *testing.T) {
	t.Parallel()

	for _, broken := range []dtcg.Token{
		{Path: "a.ground", Description: "The page | the ground."},
		{Path: "a.ground", Description: "Under a <dialog>."},
		{Path: "a.ground", Description: "The page.\nThe ground."},
		{Path: "a.ground", Description: "The page.\rThe ground."},
		{Path: "a.gro|und", Description: "The page."},
		{Path: "a.gro`und", Description: "The page."},
		{Path: "a.gro\nund", Description: "The page."},
		{Path: "a.gro\rund", Description: "The page."},
	} {
		permutations := choices()
		for index := range permutations {
			broken.Value = permutations[index].Tokens[0].Value
			permutations[index].Tokens = append(permutations[index].Tokens, broken)
		}

		got, err := page().Write(permutations)

		want := broken.Path + " in Night: no words that a row can hold"
		if got != nil || !errors.Is(err, ErrWords) || err.Error() != want {
			t.Errorf("got %s and %v, want %s", got, err, want)
		}
	}
}

func choices() []dtcg.Permutation {
	black := dtcg.Color{}
	brown := dtcg.Color{Lightness: 0.664587963, Chroma: 0.094639557, Hue: 58.81}
	gray := dtcg.Color{Lightness: 0.5, Chroma: 1e-7}
	violet := dtcg.Color{Lightness: 0.709587963, Chroma: 0.176901996, Hue: 298.81}
	void := dtcg.Color{Lightness: 0.1015, Chroma: 0.0087, Hue: 273.81}

	return []dtcg.Permutation{
		{
			Input:  dtcg.Input{"mode": "night", "place": "home"},
			Tokens: []dtcg.Token{{Path: "a.left", Description: "Left out.", Value: gray}},
		},
		{
			Input: dtcg.Input{"mode": "night", "place": "cave"},
			Tokens: []dtcg.Token{
				{Path: "a.ink.$root", Description: "The words.", Value: gray},
				{
					Path: "a.ink.hover", Description: "The words, under the pointer.",
					Alias: "c.violet", Value: violet,
				},
				{Path: "a.ground.page.wide", Description: "The page.", Value: void},
				{
					Path: "b", Description: "A dot.",
					Value: dtcg.Translucent{Color: brown, Alpha: 1e-7},
				},
			},
		},
		{
			Input: dtcg.Input{"mode": "day", "place": "home"},
			Tokens: []dtcg.Token{
				{Path: "a.ink.$root", Description: "The words.", Value: black},
				{Path: "a.ink.hover", Description: "By day, a line too.", Value: brown},
				{Path: "a.ground.page.wide", Description: "The page.", Value: gray},
				{Path: "b", Description: "A dot.", Value: violet},
			},
		},
		{
			Input: dtcg.Input{"mode": "dusk", "place": "home"},
			Tokens: []dtcg.Token{
				{Path: "a.ink.$root", Description: "The words.", Value: void},
				{Path: "a.ink.hover", Description: "The words, under the pointer.", Value: gray},
				{Path: "a.ground.page.wide", Description: "The page.", Value: violet},
				{Path: "b", Description: "A dot.", Value: black},
			},
		},
	}
}

func page() *Page {
	return &Page{Opening: "Made by hand.\n", Columns: []Column{
		{Name: "Night", Input: dtcg.Input{"mode": "night", "place": "cave"}},
		{Name: "Day", Input: dtcg.Input{"mode": "day", "place": "home"}},
		{Name: "Dusk", Input: dtcg.Input{"mode": "dusk", "place": "home"}},
	}}
}

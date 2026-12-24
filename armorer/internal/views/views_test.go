// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package views

import (
	"encoding/json/jsontext"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const written = `{
  "$schema": "../x.schema.json",
  "description": "Made by hand.",
  "views": [
    {
      "input": {
        "mode": "night",
        "place": "cave"
      },
      "tokens": {
        "a.ground": {
          "colorSpace": "oklch",
          "components": [
            0.1015,
            0.0087,
            273.81
          ],
          "hex": "#030306"
        },
        "a.ink": {
          "colorSpace": "oklch",
          "components": [
            0.5,
            1e-7,
            0
          ],
          "hex": "#636363"
        },
        "a.ink.hover": {
          "colorSpace": "oklch",
          "components": [
            0.709587963,
            0.176901996,
            298.81
          ],
          "hex": "#B184FF"
        }
      }
    },
    {
      "input": {
        "mode": "day",
        "place": "home"
      },
      "tokens": {
        "a.ground": {
          "colorSpace": "oklch",
          "components": [
            0.664587963,
            0.094639557,
            58.81
          ],
          "hex": "#BF8557"
        }
      }
    },
    {
      "input": {
        "mode": "day",
        "place": "cave"
      },
      "tokens": {
        "a.ground": {
          "colorSpace": "oklch",
          "components": [
            0,
            0,
            0
          ],
          "hex": "#000000"
        }
      }
    }
  ]
}
`

type edit func(permutations []dtcg.Permutation)

func TestWriteGivesTheWholeFile(t *testing.T) {
	t.Parallel()

	got, err := file().Write(choices())
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != written {
		t.Errorf("got %s", got)
	}
}

func TestWriteDoesNotDependOnTheOrderOfTheTokens(t *testing.T) {
	t.Parallel()

	reversed := choices()
	for _, permutation := range reversed {
		slices.Reverse(permutation.Tokens)
	}

	got, err := file().Write(reversed)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != written {
		t.Errorf("got %s", got)
	}
}

func TestWriteRefusesWhatTheFileCannotSay(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		change edit
		want   error
		name   string
		says   string
	}{
		{
			name: "an input twice", want: ErrTwice,
			says: "map[mode:night place:cave]: given twice",
			change: func(permutations []dtcg.Permutation) {
				permutations[2].Input = dtcg.Input{"mode": "night", "place": "cave"}
			},
		},
		{
			name: "a length", want: ErrColor,
			says: "a.ground in map[mode:day place:home] holds a value that is no color",
			change: func(permutations []dtcg.Permutation) {
				permutations[1].Tokens[0].Value = dtcg.Dimension{Value: 18, Unit: dtcg.Pixel}
			},
		},
		{
			name: "no value", want: ErrColor,
			says: "a.ink in map[mode:night place:cave] holds a value that is no color",
			change: func(permutations []dtcg.Permutation) {
				permutations[0].Tokens[1].Value = nil
			},
		},
		{
			name: "a color just outside sRGB", want: ErrGamut,
			says: "a.ink.hover in map[mode:night place:cave]: color outside sRGB",
			change: func(permutations []dtcg.Permutation) {
				permutations[0].Tokens[2].Value = dtcg.Color{
					Lightness: 0.709587963, Chroma: 0.1769019977, Hue: 298.81,
				}
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			permutations := choices()
			testCase.change(permutations)

			got, err := file().Write(permutations)
			if !errors.Is(err, testCase.want) || err.Error() != testCase.says {
				t.Errorf("got %v, want %s", err, testCase.says)
			}

			if got != nil {
				t.Errorf("got %s beside the refusal", got)
			}
		})
	}
}

func TestWriteRefusesTextThatIsNotUTF8(t *testing.T) {
	t.Parallel()

	broken := file()
	broken.Description = "\xff"

	got, err := broken.Write(choices())
	if err == nil || !strings.HasPrefix(err.Error(), "encode the views: ") {
		t.Errorf("got %v, want a refusal to encode", err)
	}

	if got != nil {
		t.Errorf("got %s beside the refusal", got)
	}
}

func choices() []dtcg.Permutation {
	return []dtcg.Permutation{
		{
			Input: dtcg.Input{"place": "cave", "mode": "night"},
			Tokens: []dtcg.Token{
				{
					Path:  "a.ground",
					Value: dtcg.Color{Lightness: 0.1015, Chroma: 0.0087, Hue: 273.81},
				},
				{Path: "a.ink.$root", Value: dtcg.Color{Lightness: 0.5, Chroma: 1e-7}},
				{
					Path:        "a.ink.hover",
					Alias:       "b.violet",
					Description: "Left out.",
					Extensions:  jsontext.Value(`{"left":"out"}`),
					Value: dtcg.Color{
						Lightness: 0.709587963, Chroma: 0.176901996, Hue: 298.81,
					},
				},
			},
		},
		{
			Input: dtcg.Input{"mode": "day", "place": "home"},
			Tokens: []dtcg.Token{{
				Path:  "a.ground",
				Value: dtcg.Color{Lightness: 0.664587963, Chroma: 0.094639557, Hue: 58.81},
			}},
		},
		{
			Input:  dtcg.Input{"mode": "day", "place": "cave"},
			Tokens: []dtcg.Token{{Path: "a.ground", Value: dtcg.Color{}}},
		},
	}
}

func file() *File {
	return &File{Schema: "../x.schema.json", Description: "Made by hand."}
}

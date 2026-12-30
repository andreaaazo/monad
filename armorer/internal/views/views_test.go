// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package views

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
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
        },
        "a.line": {
          "figures": "tabular",
          "fontFamily": [
            "Face",
            "serif"
          ],
          "fontSize": {
            "unit": "rem",
            "value": 1.125
          },
          "fontWeight": 500,
          "ink": "a.ink",
          "letterSpacing": {
            "unit": "px",
            "value": -0.5
          },
          "ligatures": "none",
          "lineHeight": 1.5556,
          "trim": "cap alphabetic",
          "wrap": "balance"
        },
        "a.line.small": {
          "fontFamily": [
            "Face"
          ],
          "fontSize": {
            "unit": "px",
            "value": 16
          },
          "fontWeight": 450.5,
          "ink": "a.ground",
          "letterSpacing": {
            "unit": "px",
            "value": 0
          },
          "lineHeight": 1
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
        },
        "a.veil": {
          "alpha": 0.7500001,
          "colorSpace": "oklch",
          "components": [
            0.5,
            0,
            0
          ],
          "hex": "#636363"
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

const noForm = "a value with no form in the file"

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

func TestWriteGivesAnOldNameWhatTheNewOneGives(t *testing.T) {
	t.Parallel()

	permutations := choices()
	permutations[0].Tokens = append(
		permutations[0].Tokens,
		oldName("a.old.$root", &permutations[0].Tokens[1]),
		oldName("a.old.line", &permutations[0].Tokens[3]),
	)
	permutations[2].Tokens = append(
		permutations[2].Tokens, oldName("a.late", &permutations[2].Tokens[0]),
	)

	content, err := file().Write(permutations)
	if err != nil {
		t.Fatal(err)
	}

	got, want := decoded(t, content), decoded(t, []byte(written))
	tokens := want.Views[0].Tokens
	tokens["a.old"], tokens["a.old.line"] = tokens["a.ink"], tokens["a.line"]
	want.Views[2].Tokens["a.late"] = want.Views[2].Tokens["a.ground"]
	want.Deprecated = map[string]string{
		"a.late": "Not a.ground.", "a.old": "Not a.ink.$root.", "a.old.line": "Not a.line.$root.",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", content)
	}
}

func TestWriteRefusesAnOldNameWithNothingInItsPlace(t *testing.T) {
	t.Parallel()

	permutations := choices()
	permutations[2].Tokens = append(
		permutations[2].Tokens, oldName("a.old.$root", &permutations[0].Tokens[1]),
	)

	const want = "a.old in map[mode:day place:cave]: an old name, and the view holds no a.ink"

	got, err := file().Write(permutations)
	if !errors.Is(err, ErrOld) || err.Error() != want || got != nil {
		t.Errorf("got %s and %v, want %s", got, err, want)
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
			name: "a length", want: ErrForm,
			says: "a.ground in map[mode:day place:home]: " + noForm,
			change: func(permutations []dtcg.Permutation) {
				permutations[1].Tokens[0].Value = dtcg.Dimension{Value: 18, Unit: dtcg.Pixel}
			},
		},
		{
			name: "no value", want: ErrForm,
			says: "a.ink in map[mode:night place:cave]: " + noForm,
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

func TestWriteRefusesAStyleThatItCannotSay(t *testing.T) {
	t.Parallel()

	for extensions, want := range map[string]string{
		``:                                 `"" is no ink: ` + noForm,
		`{"x.z": {"ink": "a.ink"}}`:        `"" is no ink: ` + noForm,
		`{"x.y": {}}`:                      `"" is no ink: ` + noForm,
		`{"x.y": {"wrap": "balance"}}`:     `"" is no ink: ` + noForm,
		`{"x.y": {"ink": "a.inks"}}`:       `"a.inks" is no ink: ` + noForm,
		`{"x.y": {"ink": "a.line.small"}}`: `"a.line.small" is no ink: ` + noForm,
		`{"x.y": {"figure": "tabular", "ink": "a.ink"}}`: noForm + `: `,
		`{"x.y": {"figures": 1, "ink": "a.ink"}}`:        noForm + `: `,
		`{"x.y": "a.ink"}`:                               noForm + `: `,
		`1`:                                              noForm + `: `,
	} {
		permutations := choices()
		permutations[0].Tokens[3].Extensions = jsontext.Value(extensions)

		refusesTheLine(t, permutations, want)
	}

	faint := choices()
	faint[0].Tokens[1].Value = dtcg.Translucent{Lightness: 0.5, Alpha: 0.5}

	refusesTheLine(t, faint, `"a.ink" is no ink: `+noForm)

	permutations := choices()
	permutations[0].Tokens[3].Value = dtcg.Typography{}

	refusesTheLine(t, permutations, "no font: "+noForm)
}

func TestWriteLooksForAnInkInItsOwnViewAlone(t *testing.T) {
	t.Parallel()

	permutations := choices()
	permutations[1].Tokens = append(permutations[1].Tokens, permutations[0].Tokens[3])

	const want = `a.line in map[mode:day place:home]: "a.ink" is no ink: ` + noForm

	got, err := file().Write(permutations)
	if err == nil || err.Error() != want || got != nil {
		t.Errorf("wrote %q with %v, want %s", got, err, want)
	}
}

func TestWriteNamesTheFirstOfTwoStylesWithNoInk(t *testing.T) {
	t.Parallel()

	for range 20 {
		permutations := choices()
		permutations[0].Tokens[3].Extensions = nil
		permutations[0].Tokens[4].Extensions = nil
		slices.Reverse(permutations[0].Tokens)

		refusesTheLine(t, permutations, `"" is no ink: `+noForm)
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

func refusesTheLine(t *testing.T, permutations []dtcg.Permutation, want string) {
	t.Helper()

	got, err := file().Write(permutations)
	if cause, isRead := errors.AsType[*json.SemanticError](err); isRead {
		want += cause.Error()
	}

	if !errors.Is(err, ErrForm) || err.Error() != "a.line in map[mode:night place:cave]: "+want {
		t.Errorf("got %v, want a refusal of a.line: %s", err, want)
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
				{
					Path: "a.line.$root",
					Extensions: jsontext.Value(`{"x.y": {"figures": "tabular", "ink": "a.ink",
						"ligatures": "none", "trim": "cap alphabetic", "wrap": "balance"}}`),
					Value: dtcg.Typography{
						FontFamily: dtcg.FontFamily{
							"Face",
							"serif",
						},
						FontWeight:    500,
						LineHeight:    1.5556,
						FontSize:      dtcg.Dimension{Value: 1.125, Unit: dtcg.Rem},
						LetterSpacing: dtcg.Dimension{Value: -0.5, Unit: dtcg.Pixel},
					},
				},
				{
					Path:       "a.line.small",
					Extensions: jsontext.Value(`{"x.y": {"ink": "a.ground"}}`),
					Value: dtcg.Typography{
						FontFamily: dtcg.FontFamily{"Face"}, FontWeight: 450.5, LineHeight: 1,
						FontSize:      dtcg.Dimension{Value: 16, Unit: dtcg.Pixel},
						LetterSpacing: dtcg.Dimension{Unit: dtcg.Pixel},
					},
				},
			},
		},
		{
			Input: dtcg.Input{"mode": "day", "place": "home"},
			Tokens: []dtcg.Token{
				{
					Path:  "a.ground",
					Value: dtcg.Color{Lightness: 0.664587963, Chroma: 0.094639557, Hue: 58.81},
				},
				{Path: "a.veil", Value: dtcg.Translucent{Lightness: 0.5, Alpha: 0.7500001}},
			},
		},
		{
			Input:  dtcg.Input{"mode": "day", "place": "cave"},
			Tokens: []dtcg.Token{{Path: "a.ground", Value: dtcg.Color{}}},
		},
	}
}

func decoded(t *testing.T, content []byte) resolved {
	t.Helper()

	var shown resolved

	err := json.Unmarshal(content, &shown)
	if err != nil {
		t.Fatal(err)
	}

	return shown
}

func file() *File {
	return &File{Schema: "../x.schema.json", Description: "Made by hand.", Extension: "x.y"}
}

func oldName(path string, instead *dtcg.Token) dtcg.Token {
	return dtcg.Token{
		Path: path, Alias: instead.Path, Deprecated: "Not " + instead.Path + ".",
		Value: instead.Value,
	}
}

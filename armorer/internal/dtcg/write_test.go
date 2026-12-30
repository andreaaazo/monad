// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of fixtures are the specification.
package dtcg

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestWriteGivesTheWholeFile(t *testing.T) {
	t.Parallel()

	tokens := []Token{
		{Path: "a.b.2", Description: "Two.", Value: Color{Lightness: 0.2, Chroma: 1e-7, Hue: 30}},
		{Path: "a.b.1", Description: "One.", Value: Color{Lightness: 0.1, Chroma: 0.01, Hue: 0}},
	}
	given := slices.Clone(tokens)

	got, err := Write("made.json", "Made.", tokens)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(tokens, given) {
		t.Errorf("the tokens given are now %+v", tokens)
	}

	want := `{
  "$description": "Made.",
  "$schema": "https://www.designtokens.org/schemas/2025.10/format.json",
  "a": {
    "$type": "color",
    "b": {
      "1": {
        "$description": "One.",
        "$value": {
          "colorSpace": "oklch",
          "components": [
            0.1,
            0.01,
            0
          ]
        }
      },
      "2": {
        "$description": "Two.",
        "$value": {
          "colorSpace": "oklch",
          "components": [
            0.2,
            1e-7,
            30
          ]
        }
      }
    }
  }
}
`
	if string(got) != want {
		t.Errorf("got %s", got)
	}
}

func TestWriteTakesTokensOfSeveralGroupsAndOfNone(t *testing.T) {
	t.Parallel()

	tokens := []Token{
		{Path: "a", Description: "One.", Value: Color{Lightness: 0.1}},
		{Path: "b.c", Description: "Two.", Value: Color{Lightness: 0.2}},
	}

	content, err := Write("made.json", "Made.", tokens)
	if err != nil {
		t.Fatal(err)
	}

	file, err := readTokenFile("made.json", content)
	if err != nil {
		t.Fatal(err)
	}

	for _, token := range tokens {
		if !reflect.DeepEqual(file.tokens[token.Path].token, token) {
			t.Errorf("got %+v, want %+v", file.tokens[token.Path].token, token)
		}
	}
}

func TestWriteRefusesWhatTheFileWouldNotHold(t *testing.T) {
	t.Parallel()

	lost := Error{Kind: Unsupported, Path: "a.b", Detail: "token not read back as given"}

	for _, testCase := range []struct {
		name   string
		want   Error
		tokens []Token
	}{
		{
			name:   "hue of a full turn",
			tokens: []Token{{Path: "a.b", Value: Color{Hue: 360}}},
			want:   Error{Kind: Range, Path: "a.b", Detail: "hue 360"},
		},
		{
			name:   "hue that is no number",
			tokens: []Token{{Path: "a.b", Value: Color{Hue: math.NaN()}}},
			want:   Error{Kind: InvalidValue},
		},
		{
			name:   "token inside a token",
			tokens: []Token{{Path: "a.b", Value: Color{}}, {Path: "a.b.c", Value: Color{}}},
			want:   Error{Kind: TokenAndGroup, Path: "a.b", Detail: "c"},
		},
		{
			name:   "alias",
			tokens: []Token{{Path: "a.b", Alias: "a.c", Value: Color{}}},
			want:   lost,
		},
		{
			name: "extensions",
			tokens: []Token{{
				Path: "a.b", Value: Color{}, Extensions: []byte(`{"org.example":1}`),
			}},
			want: lost,
		},
		{
			name:   "color that lets something through",
			tokens: []Token{{Path: "a.b", Value: Translucent{Alpha: 0.5}}},
			want:   lost,
		},
		{
			name:   "value that is no color",
			tokens: []Token{{Path: "a.b", Value: FontWeight(400)}},
			want:   lost,
		},
		{
			name:   "no value",
			tokens: []Token{{Path: "a.b"}},
			want:   lost,
		},
		{
			name:   "path with two colors",
			tokens: []Token{{Path: "a.b", Value: Color{}}, {Path: "a.b", Value: Color{Hue: 1}}},
			want:   lost,
		},
		{
			name:   "same token twice",
			tokens: []Token{{Path: "a.b", Value: Color{}}, {Path: "a.b", Value: Color{}}},
			want:   lost,
		},
		{
			name:   "name of a member, written over",
			tokens: []Token{{Path: "a.$type", Value: Color{}}, {Path: "a.b", Value: Color{}}},
			want: Error{
				Kind: Unsupported, Path: "a.$type", Detail: "token not read back as given",
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.want.File = "made.json"

			content, err := Write("made.json", "Made.", testCase.tokens)
			checkRefusal(t, err, &testCase.want)

			if content != nil {
				t.Errorf("a refusal comes with %s", content)
			}
		})
	}
}

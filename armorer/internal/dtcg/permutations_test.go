// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package dtcg

import (
	"reflect"
	"testing"
)

func TestPermutationsResolveEveryChoiceInOrder(t *testing.T) {
	t.Parallel()

	document, err := loadFrom(twoModifiers(brandLast).open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	got, err := document.Permutations()
	if err != nil {
		t.Fatal(err)
	}

	want := []Permutation{
		{Input: Input{"theme": "dark", "brand": "loud"}, Tokens: []Token{grayToken("red", 0.6)}},
		{Input: Input{"theme": "dark", "brand": "plain"}, Tokens: []Token{grayToken("red", 0.1)}},
		{Input: Input{"theme": "dim", "brand": "loud"}, Tokens: []Token{grayToken("red", 0.6)}},
		{Input: Input{"theme": "dim", "brand": "plain"}, Tokens: []Token{grayToken("red", 0.3)}},
		{Input: Input{"theme": "light", "brand": "loud"}, Tokens: []Token{grayToken("red", 0.6)}},
		{Input: Input{"theme": "light", "brand": "plain"}, Tokens: []Token{grayToken("red", 0.9)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestPermutationsOfNoModifierAreOne(t *testing.T) {
	t.Parallel()

	document, err := loadFrom(oneFile(`{"red":`+gray("0.5")+`}`).open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	got, err := document.Permutations()
	if err != nil {
		t.Fatal(err)
	}

	want := []Permutation{{Input: Input{}, Tokens: []Token{grayToken("red", 0.5)}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestPermutationsRefuseChoiceThatDoesNotResolve(t *testing.T) {
	t.Parallel()

	files := themed(`{"red":`+gray("0")+`}`, `{"red":`+alias("lost")+`}`)

	document, err := loadFrom(files.open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	got, err := document.Permutations()
	checkRefusal(t, err, &Error{
		Kind: MissingTarget, File: "dark.json", Path: "red", Detail: "lost",
	})

	if got != nil {
		t.Errorf("got %+v beside the refusal", got)
	}
}

func TestPermutationsNameTheChoiceThatLacksToken(t *testing.T) {
	t.Parallel()

	files := themed(`{"role":`+alias("only")+`}`, `{"only":`+gray("0.8")+`}`)

	document, err := loadFrom(files.open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	checkTokens(t, files, Input{"theme": "dark"}, []Token{
		grayToken("only", 0.8),
		{Path: "role", Alias: "only", Value: Color{Lightness: 0.8}},
	})

	_, err = document.Permutations()

	want := "map[theme:light]: dtcg: MissingTarget in base.json at role: only"
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
}

func TestPermutationsNameEveryChoiceOfTheRefusal(t *testing.T) {
	t.Parallel()

	files := folder{
		documentName: `{
			"version": "2025.10",
			"sets": {"base": {"sources": [{"$ref": "base.json"}]}},
			"modifiers": {
				"medium": {"contexts": {"cover": [{"$ref": "cover.json"}], "slide": []}},
				"theme": {"contexts": {"light": [], "night": []}}
			},
			"resolutionOrder": [
				{"$ref": "#/sets/base"},
				{"$ref": "#/modifiers/theme"},
				{"$ref": "#/modifiers/medium"}
			]
		}`,
		"base.json":  `{"role":` + alias("only") + `}`,
		"cover.json": `{"only":` + gray("0.8") + `}`,
	}

	document, err := loadFrom(files.open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	_, err = document.Permutations()

	want := "map[medium:slide theme:light]: dtcg: MissingTarget in base.json at role: only"
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
}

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

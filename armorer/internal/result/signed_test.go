// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package result

import (
	"encoding/json/jsontext"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type (
	// Difference is one answer of the signed reading that this one changes on purpose.
	difference struct {
		Medium Medium         `json:"medium"`
		Why    string         `json:"why"`
		Says   jsontext.Value `json:"says"`
		Row    int            `json:"row"`
	}
	// SignedRow is a result, and the words of its canvases that were signed.
	signedRow struct {
		Cover jsontext.Value `json:"cover"`
		Input jsontext.Value `json:"input"`
		Slide jsontext.Value `json:"slide"`
	}
)

const inOneWord = `"REFUSED"`

// NameThenValue finds the colon that stands between a name and its value on a cover, since a signed
// one had none there.
var nameThenValue = regexp.MustCompile(`([:,][/ ][^:/|]*): (\d)`)

func TestCanvasesSayWhatWasSigned(t *testing.T) {
	t.Parallel()

	meant := meantDifferences(t)

	for index, signed := range rows[signedRow](t, "signed.jsonl") {
		got := canvasesOf(t, signed.Input)

		for medium, want := range signed.byMedium() {
			name, said := signedPlace(index+1, medium), got[string(medium)]
			compareWithSigned(t, name, said, want, meant[name])
			delete(meant, name)

			if inShort(t, want) == inOneWord {
				refusedFor(t, name, string(said), index+1)
			}
		}
	}

	for name := range meant {
		t.Errorf("%s: listed, and there is no such answer", name)
	}
}

// RefusedFor wants what neither reading says to be refused by its own name: the signed one gave no
// reason.
func refusedFor(t *testing.T, name, said string, row int) {
	t.Helper()

	for cause, places := range map[string][]int{
		"a canvas compares two things": {
			1, 3, 5, 6, 11, 13, 14, 15, 20, 29, 30, 31, 32, 34, 35, 38,
		},
		"a cover that does not say how it was measured": {7, 9, 36},
		"a text without the place that the data fills":  {4, 33},
		"digits that hide what was measured":            {2},
		"no words for a canvas":                         {21, 23},
		"nothing that a canvas claims":                  {8, 18, 22, 24, 25, 26, 27, 28},
		"two things have one name":                      {19},
	} {
		if slices.Contains(places, row) && strings.HasPrefix(said, `"`+refused+cause+": ") {
			return
		}
	}

	t.Errorf("%s: %s: no such refusal is listed", name, said)
}

func (signed *signedRow) byMedium() map[Medium]jsontext.Value {
	return map[Medium]jsontext.Value{ //nolint:exhaustive // The others were signed in their pieces.
		Cover: signed.Cover, Slide: signed.Slide,
	}
}

func compareWithSigned(t *testing.T, name string, got, signed, meant jsontext.Value) {
	t.Helper()

	uncoloned := nameThenValue.ReplaceAll(got, []byte("$1 $2"))
	isEqual := inShort(t, uncoloned) == inShort(t, signed)

	switch {
	case meant != nil && isEqual:
		t.Errorf("%s: listed, and it no longer differs", name)
	case meant != nil:
		same(t, name, got, meant)
	case !isEqual:
		t.Errorf("%s:\n got %s\nwant %s", name, got, signed)
	default:
	}
}

// MeantDifferences gives each answer that differs on purpose, by its place.
func meantDifferences(t *testing.T) answers {
	t.Helper()

	meant := make(answers)

	for _, one := range rows[difference](t, "signed.differs.jsonl") {
		if one.Why == "" {
			t.Errorf("row %d, %s: no reason", one.Row, one.Medium)
		}

		meant[signedPlace(one.Row, one.Medium)] = one.Says
	}

	return meant
}

// WithoutRunsOver leaves out the covers that say their runs over the zero, since no signed one did.
func withoutRunsOver(said any) any {
	forms, isSaid := said.([]string)
	if !isSaid {
		return said
	}

	return slices.DeleteFunc(
		forms,
		func(form string) bool { return strings.Count(form, " | ") > 3 },
	)
}

// CanvasesOf gives the words of each canvas, or the refusal of the result.
func canvasesOf(t *testing.T, content []byte) answers {
	t.Helper()

	result, err := Read(content)
	if err != nil {
		none := encoded(t, saidOr(nil, err))

		return answers{string(Cover): none, string(Slide): none}
	}

	reading, err := result.Judge()
	if err != nil {
		none := encoded(t, saidOr(nil, err))

		return answers{string(Cover): none, string(Slide): none}
	}

	said := make(map[string]any)
	sayForms(reading, Cover, said)
	said[string(Cover)] = withoutRunsOver(said[string(Cover)])
	sayForms(reading, Slide, said)

	return answers{
		string(Cover): encoded(t, said[string(Cover)]),
		string(Slide): encoded(t, said[string(Slide)]),
	}
}

// InShort says a refusal in one word: the signed reading gave no reason, and no form.
func inShort(t *testing.T, said jsontext.Value) string {
	t.Helper()

	said = said.Clone()

	err := said.Canonicalize()
	if err != nil {
		t.Fatal(err)
	}

	if text := string(said); text != "[]" && !strings.HasPrefix(text, `"`+refused) {
		return text
	}

	return inOneWord
}

func signedPlace(row int, medium Medium) string {
	return fmt.Sprintf("row %d, %s", row, medium)
}

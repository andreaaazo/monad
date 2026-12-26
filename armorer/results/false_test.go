// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"fmt"
	"strings"
	"testing"
)

// Slip is the runs of two things, a part of their sentence, and what a slip writes there.
type slip struct{ first, second, more, right, wrong, seen string }

// TestAFalseSentenceIsSeen gives the reader a right sentence with one part made false, as a slip of
// the code would write it: a check that stops looking takes both.
func TestAFalseSentenceIsSeen(t *testing.T) {
	t.Parallel()

	for name, slip := range slips() {
		slip.more = fmt.Sprintf(`"kind":"things","rule":{"apart":true,"percent":10},"things":[`+
			`{"name":"one","runs":[%s]},{"name":"two","runs":[%s]}]%s`,
			slip.first, slip.second, slip.more)
		slip.first = "sentence"

		t.Run(name, func(t *testing.T) {
			t.Parallel()
			slip.isSeen(t)
		})
	}
}

// TestAFalsePieceIsSeen does the same with a title, a foot, and the claim and the rows of an image,
// which stand in place of the runs of the first thing.
func TestAFalsePieceIsSeen(t *testing.T) {
	t.Parallel()

	for name, slip := range pieceSlips() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			slip.isSeen(t)
		})
	}
}

// FaultWith reads a result as the general test does, with another part in its texts, and gives the
// first fault of the piece that the slip is of.
func (slip *slip) faultWith(t *testing.T, whole []byte, part string) string {
	t.Helper()

	texts := textsOf(t, whole, newCounts(), func(text string) string {
		if strings.Count(text, slip.right) != 1 {
			return text
		}

		return strings.Replace(text, slip.right, part, 1)
	})

	for _, piece := range []string{
		"verdicts", "levels", "sentence", "foot", "image", "title", "page",
	} {
		if len(texts[piece]) == 0 {
			t.Errorf("nothing reads the %s", piece)
		}
	}

	for _, text := range texts[slip.first] {
		if text.fault != "" {
			return text.fault
		}
	}

	return ""
}

func (slip *slip) isSeen(t *testing.T) {
	t.Helper()

	whole := fmt.Appendf(nil, `{"measure":"Wait","unit":"ms","phrase":"in the load",`+
		`"each":{"one":"run","many":"runs"},"conditions":[],"statistic":"median",%s}`, slip.more)

	for _, one := range []struct{ part, seen string }{{slip.right, ""}, {slip.wrong, slip.seen}} {
		fault := slip.faultWith(t, whole, one.part)
		if fault != one.seen && (one.seen == "" || !strings.Contains(fault, one.seen)) {
			t.Errorf("%q instead of %q: got %q, want %q", one.part, slip.right, fault, one.seen)
		}
	}
}

func pieceSlips() map[string]slip {
	const (
		rule = `"kind":"things","rule":{"apart":true,"percent":10},"things":[{"name":"one",`
		rise = rule + `"runs":[10,10]},{"name":"two","runs":[20,20]}]`
		miss = rule + `"runs":[100,100]},{"name":"two","runs":[108,108]}]`
	)

	return map[string]slip{
		"a title that says the contrary": {
			first: "title", more: rise + `,"title":{"holds":"two is [slower|faster]"}`,
			right: "slower", wrong: "faster", seen: `it is not "faster"`,
		},
		"a row of another level": {
			first: "image", more: rise, right: "one: 10", wrong: "one: 11", seen: "no level of it",
		},
		"a claim that its rows do not give": {
			first: "image", more: rise, right: ": +10", wrong: ": +11", seen: "+11",
		},
		"a foot of an image with a run more": {
			first: "image", more: rise, right: "of 2", wrong: "of 3", seen: "of 3",
		},
		"a name of three full stops, and another": {
			first: "sentence",
			more: `"kind":"things","rule":{"apart":true,"percent":10},"things":[` +
				`{"name":"make all...","runs":[10,10]},{"name":"two","runs":[20,20]}]`,
			right: "make all... ",
			wrong: "make all.... ",
			seen:  "stop after another",
		},
		"a verdict that its runs do not give": {
			first: "verdicts", more: rise, right: "+10", wrong: "+12", seen: "another diff",
		},
		"a miss that says nothing of it": {
			first: "image", more: miss, right: "not clear, ", wrong: "", seen: `no "not clear, "`,
		},
		"a foot with no step": {
			first: "foot", more: rule + `"runs":[10,10]},{"name":"two","runs":[20,20]},` +
				`{"name":"three","runs":[30,30]}]`,
			right: " Each step is from one", wrong: "", seen: "Each step is from one",
		},
		"a foot of other decimals than its sentence": {
			first: "foot", more: `"kind":"pairs","things":[{"name":"one","runs":[1,1,1]},` +
				`{"name":"two","runs":[1.02,1.03,1.04]}]`,
			right: "one: +0.02 to +0.04", wrong: "one: +0.020 to +0.040",
			seen: "3 decimals, and the sentence has 2",
		},
		"a foot of other decimals than those asked for": {
			first: "foot", more: `"kind":"pairs","things":[{"name":"one","runs":[1,1,1]},` +
				`{"name":"two","runs":[1.02,1.03,1.04]}],"digits":2`,
			right: "one: +0.02 to +0.04", wrong: "one: +0.020 to +0.040",
			seen: "not the decimals asked for",
		},
	}
}

func slips() map[string]slip {
	return map[string]slip{
		"levels that are none": {
			first: "0.06,0.07,0.09", second: "0.05,0.08,0.09",
			right: "0.08\u00a0ms with two, 0.07 with", wrong: "0\u00a0ms with two, 0 with",
			seen: " is none",
		},
		"a sentence with no full stop": {
			first: "10,10", second: "20,20",
			right: "with one. ", wrong: "with one ", seen: `no "."`,
		},
		"a sentence with two full stops": {
			first: "10,10", second: "20,20",
			right: "with one. ", wrong: "with one.. ", seen: "stop after another",
		},
		"levels of too many decimals": {
			first: "0.06,0.07,0.09", second: "0.05,0.08,0.09",
			right: "0.08\u00a0ms with two, 0.07 with",
			wrong: "0.0800\u00a0ms with two, 0.0700 with",
			seen:  "4 decimals are too many",
		},
		"levels of too few decimals": {
			first: "1.15,1.25,1.5", second: "1.05,1.35,1.4",
			right: "1.35\u00a0ms with two, 1.25 with", wrong: "1.4\u00a0ms with two, 1.3 with",
			seen: "1 decimals are too few",
		},
		"levels of other decimals than those asked for": {
			first: "1.15,1.25,1.5", second: "1.05,1.35,1.4", more: `,"digits":1`,
			right: "1.4\u00a0ms with two, 1.3 with", wrong: "1.35\u00a0ms with two, 1.25 with",
			seen: "not the decimals asked for",
		},
		"one level with a decimal more": {
			first: "0.06,0.07,0.09", second: "0.05,0.08,0.09",
			right: "0.07 with", wrong: "0.070 with",
			seen: "other decimals",
		},
		"levels that give another difference": {
			first: "10.4,10.4", second: "12.4,12.4",
			right: "12.4\u00a0ms with two, 10.4 with", wrong: "12\u00a0ms with two, 10 with",
			seen: "+19%, and the two values give 20.0000",
		},
		"levels that give another miss": {
			first: "10.4,10.4", second: "11.4,11.4",
			right: "11.4\u00a0ms with two, 10.4 with", wrong: "11\u00a0ms with two, 10 with",
			seen: "9.6%, and the two values give 10.0000",
		},
	}
}

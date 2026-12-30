// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

// TwoThings opens a result, up to the runs of the first of two things or more.
const twoThings = `"kind":"things","rule":{"apart":true,"percent":10},"things":[{"name":"one",`

// Slip is the runs of two things, a part of their sentence, and what a slip writes there.
type slip struct{ first, second, more, right, wrong, seen string }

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

func TestAFalsePieceIsSeen(t *testing.T) {
	t.Parallel()

	all := pieceSlips()
	maps.Copy(all, madeSlips())
	maps.Copy(all, titleSlips())

	for name, slip := range all {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			slip.isSeen(t)
		})
	}
}

func TestAFalseCanvasIsSeen(t *testing.T) {
	t.Parallel()

	all := coverSlips()
	all["a slide that does not say what a run is made of"] = slip{
		first: "slide", second: "15,15,15", more: `,"basis":"the median of 3 moves"`,
		right: " Each run is the median of 3 moves.", wrong: "", seen: `no " Each run is`,
	}

	maps.Copy(all, slideSlips())

	for name, slip := range all {
		slip.more = canvasOf(slip.second) + slip.more

		t.Run(name, func(t *testing.T) {
			t.Parallel()
			slip.isSeen(t)
		})
	}
}

func TestAFalseFormIsSeen(t *testing.T) {
	t.Parallel()

	whole := wholeOf(`"conditions":[{"long":"on a bench","short":"bench"}],` +
		canvasOf("15,15,15"))
	held := decoded(t, whole)
	slides, covers := piecesOf(t, whole, result.Slide), piecesOf(t, whole, result.Cover)
	facts, longest := held.facts(), result.Piece{Zero: covers[0].Zero, Claim: covers[0].Claim}

	for _, form := range covers {
		if len(form.Proof) > len(longest.Proof) {
			longest.Proof = form.Proof
		}

		if len(form.Label) > len(longest.Label) {
			longest.Label = form.Label
		}
	}

	slides[0].Claim += " time"
	slides[0].Proof = []string{strings.TrimPrefix(slides[0].Proof[0], "time ")}

	for want, texts := range map[string][]*scan{
		"a claim that ends elsewhere": held.slid(facts, &slides[0], newCounts()),
		"a row too many":              held.covered(facts, &longest, newCounts()),
	} {
		if !slices.ContainsFunc(texts, func(text *scan) bool {
			return strings.HasPrefix(text.fault, want)
		}) {
			t.Errorf("nobody says %q", want)
		}
	}
}

func TestAFalseNumberOfRunsOverTheZeroIsSeen(t *testing.T) {
	t.Parallel()

	whole := wholeOf(`"conditions":[],` + canvasOf("15,15"))
	held, covers := decoded(t, whole), piecesOf(t, whole, result.Cover)
	facts, last := held.facts(), len(covers)-1

	if held.countsRuns(covers[:last]) || !held.countsRuns(covers) {
		t.Error("nobody says that a cover has its runs nowhere")
	}

	for runs, seen := range map[string]bool{"2 runs": false, "3 runs": true} {
		for index, isTwice := range map[int]bool{0: true, last: false} {
			cover := covers[index]
			cover.Runs = runs

			texts := held.covered(facts, &cover, newCounts())
			isSeen := slices.ContainsFunc(texts, func(text *scan) bool {
				return strings.HasPrefix(text.fault, "another number of runs over the zero")
			})

			if isSeen != (seen || isTwice) {
				t.Errorf("%q over the zero of %q: seen %t", runs, cover.Label, isSeen)
			}
		}
	}
}

func TestAPhraseThatDeniesIsSeen(t *testing.T) {
	t.Parallel()

	const denials = "no, not, never, hardly, times, rather than, a third, percent, fail to, " +
		"fails to, stop being, stops being, stopped being, isn't, isnʼt, isn´t, tenfold"

	whole := wholeOf(`"conditions":[],` + canvasOf("15,15,15"))
	held, reading := decoded(t, whole), readingOf(t, whole)
	fault := func() string {
		return held.canvases(reading, result.Slide, newCounts())[0].fault
	}

	if fault() != "" {
		t.Fatalf("the right phrases: %s", fault())
	}

	for place, phrase := range map[string]*string{
		"phrase": &held.Phrase, "difference": &held.Words.Difference,
		"percent": &held.Words.Percent, "whole": &held.Words.Whole,
	} {
		right := *phrase

		for denial := range strings.SplitSeq(denials, ", ") {
			*phrase = right + " " + denial + " it"

			if !strings.HasPrefix(fault(), "a phrase that denies") {
				t.Errorf("%s, %q: got %q", place, *phrase, fault())
			}
		}

		*phrase = right
	}
}

func TestAPairTheWrongWayRoundIsSeen(t *testing.T) {
	t.Parallel()

	held := &given{Unit: "ms"}

	for _, pair := range [][]string{{"less", "more"}, {"fewer", "more"}, {"short", "long"}} {
		for _, way := range []int{-1, 1} {
			facts := []fact{{}, {way: way}}
			right, wrong := held.reads(facts, ""), held.reads(facts, "")

			right.turned(pair)
			wrong.turned([]string{pair[1], pair[0]})

			if right.fault != "" || !strings.Contains(wrong.fault, "went the other way") {
				t.Errorf("%v, %d: %q, and turned %q", pair, way, right.fault, wrong.fault)
			}
		}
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
		"verdicts", "levels", "sentence", "foot", "image", "title", "page", "cover", "sheet",
		"slide",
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

	whole := wholeOf(`"conditions":[],` + slip.more)

	for _, one := range []struct{ part, seen string }{{slip.right, ""}, {slip.wrong, slip.seen}} {
		fault := slip.faultWith(t, whole, one.part)
		if fault != one.seen && (one.seen == "" || !strings.Contains(fault, one.seen)) {
			t.Errorf("%q instead of %q: got %q, want %q", one.part, slip.right, fault, one.seen)
		}
	}
}

func piecesOf(t *testing.T, whole []byte, medium result.Medium) []result.Piece {
	t.Helper()

	read, err := result.Read(whole)
	if err != nil {
		t.Fatal(err)
	}

	reading, err := read.Judge()
	if err != nil {
		t.Fatal(err)
	}

	pieces, err := reading.Pieces(medium)
	if err != nil {
		t.Fatal(err)
	}

	return pieces
}

// WholeOf gives a result with the members that a slip adds.
func wholeOf(more string) []byte {
	if strings.Contains(more, `"kind":"answers"`) {
		return fmt.Appendf(nil, `{"measure":"Wait",%s}`, more)
	}

	statistic := `"statistic":"median",`
	if strings.Contains(more, `"kind":"outcomes"`) {
		statistic = ""
	}

	return fmt.Appendf(nil, `{"measure":"Wait","unit":"ms","phrase":"in the load",`+
		`"each":{"one":"run","many":"runs"},%s%s}`, statistic, more)
}

// CanvasOf gives the members of a canvas of two things, with the runs of the second.
func canvasOf(second string) string {
	return fmt.Sprintf(`"kind":"things","rule":{"apart":true,"percent":10},"things":[`+
		`{"name":"one","runs":[10,10]},{"name":"two","runs":[%s]}],"better":"less","words":{`+
		`"direction":["less","more"],"ways":["short","long"],"verb":"it is",`+
		`"difference":"{word} {unit} to read","percent":"{word} time to read",`+
		`"whole":"{word} time to read a file","when":{"long":"after a wait","short":"wait"}}`,
		second)
}

func coverSlips() map[string]slip {
	const rise = "15,15,15"

	return map[string]slip{
		"a cover of another level": {
			first: "cover", second: rise, right: "two: 15", wrong: "two: 16", seen: "no level of",
		},
		"a cover that says the contrary": {
			first: "cover", second: rise, right: "more time", wrong: "less time", seen: `no "more`,
		},
		"a cover of another figure": {
			first: "cover", second: rise, right: "50%", wrong: "52%", seen: "another sh",
		},
		"a cover of one level with a decimal more": {
			first: "cover", second: rise, right: "two: 15", wrong: "two: 15.0",
			seen: "other decimals",
		},
		"a cover that says nothing of how it was measured": {
			first: "cover", second: rise, right: "Wait", wrong: "Bench",
			seen: "not how it was measured",
		},
		"a cover with no order": {
			first: "cover", second: "15,15,16", right: "0, lowest first", wrong: "0",
			seen: `no ", lowest first`,
		},
	}
}

// MadeSlips gives what is false of how many runs a number is made of, and of whose they are.
func madeSlips() map[string]slip {
	const rule = twoThings

	return map[string]slip{
		"a sentence alone that does not say what its number is": {
			first: "sentence", more: rule + `"runs":[10,10]},{"name":"two","missing":"it broke"}]`,
			right: " Median of 2\u00a0runs.", wrong: "", seen: `no "Median of "`,
		},
		"a sentence whose values are further apart than they were": {
			first: "sentence", more: rule + `"runs":[27.33]},{"name":"two","runs":[27.59]}]`,
			right: "27.59\u00a0ms with two, 27.33 with", wrong: "28\u00a0ms with two, 27 with",
			seen: "two values side by side that give another difference",
		},
		"pairs whose least and largest are alike": {
			first: "sentence", more: `"kind":"pairs","things":[{"name":"one","runs":[10,10,10]},` +
				`{"name":"two","runs":[22.5,23.0,23.4]}]`,
			right: "+13.0\u00a0ms, the median of 3\u00a0pairs, from +12.5 to +13.4",
			wrong: "+13\u00a0ms, the median of 3\u00a0pairs, each +13",
			seen:  "two values side by side that give another difference",
		},
		"an outcome whose least and largest are alike": {
			first: "sentence",
			more: `"kind":"outcomes","thing":{"name":"one",` +
				`"runs":[139.6,140,140.4,254.6,255,255.4]}`,
			right: "from 139.6 to 140.4\u00a0ms, and 3 of 6 runs, from 254.6 to 255.4\u00a0ms",
			wrong: "each 140\u00a0ms, and 3 of 6 runs, each 255\u00a0ms",
			seen:  "two values side by side that give another difference",
		},
		"a sentence with decimals that nothing asks for": {
			first: "sentence", more: rule + `"runs":[27.33]},{"name":"two","runs":[37.33]}]`,
			right: "37\u00a0ms with two, 27 with", wrong: "37.33\u00a0ms with two, 27.33 with",
			seen: "2 decimals, and one less would do",
		},
		"a sentence whose numbers of runs change places": {
			first: "sentence", more: rule + `"runs":[10,10]},{"name":"two","runs":[20]}]`,
			right: "Medians of one run and of 2", wrong: "Medians of 2\u00a0runs and of one",
			seen: `no "one run"`,
		},
		"a foot of three whose numbers of runs change places": {
			first: "foot", more: rule + `"runs":[10,10]},{"name":"two","runs":[20,20,20]},` +
				`{"name":"three","runs":[30,30]}]`,
			right: "2\u00a0runs with one, 3 with two", wrong: "3\u00a0runs with one, 2 with two",
			seen: `no "2`,
		},
		"a foot of three whose numbers of runs have no name": {
			first: "foot", more: rule + `"runs":[10,10]},{"name":"two","runs":[20,20,20]},` +
				`{"name":"three","runs":[30,30]}]`,
			right: "2\u00a0runs with one, 3 with two and 2 with three",
			wrong: "2\u00a0runs, of 3 and of 2", seen: `no " with one"`,
		},
	}
}

func pieceSlips() map[string]slip {
	const (
		rule = twoThings
		rise = rule + `"runs":[10,10]},{"name":"two","runs":[20,20]}]`
		miss = rule + `"runs":[100,100]},{"name":"two","runs":[108,108]}]`
	)

	return map[string]slip{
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

func titleSlips() map[string]slip {
	return map[string]slip{
		"a title that says the contrary": {
			first: "title", more: canvasOf("15,15"),
			right: "More time", wrong: "Less time", seen: `it is not "less"`,
		},
		"a title with a word that is not of its study": {
			first: "title", more: canvasOf("15,15"),
			right: "More time", wrong: "High time", seen: `a word that is not of the study: "high"`,
		},
		"a title that gives the difference to the other": {
			first: "title", more: canvasOf("15,15"), right: "with two than with one",
			wrong: "with one than with two", seen: `no " with two than with one"`,
		},
		"a title that leaves its condition out": {
			first: "title", more: canvasOf("15,15"), right: ", wait", wrong: "",
			seen: `no ", wait"`,
		},
		"a title that claims what is not clear": {
			first: "title", more: canvasOf("10,16"), right: "Not clear if it is more",
			wrong: "More", seen: `no "Not clear if `,
		},
		"a title that states a yes or a no": {
			first: "title", more: `"kind":"answers","things":[{"name":"one","answer":false}]`,
			right: "Wait?", wrong: "Wait", seen: `no "?"`,
		},
		"a title with no capital": {
			first: "title", more: canvasOf("15,15"), right: "More", wrong: "more",
			seen: `no capital in "more"`,
		},
	}
}

// SlideSlips gives what is false of a slide, and of a sheet, which has its words.
func slideSlips() map[string]slip {
	const rise, miss = "15,15,15", "10.5,10.5,10.5"

	return map[string]slip{
		"a slide of other decimals than those asked for": {
			first: "slide", second: rise, more: `,"digits":1`,
			right: "15.0\u00a0ms, not 10.0", wrong: "15.00\u00a0ms, not 10.00",
			seen: "not the decimals asked for",
		},
		"a sheet that says nowhere which way is better": {
			first: "sheet", second: rise,
			right: ", less is better", wrong: "", seen: `no ", less is better"`,
		},
		"a slide of a miss whose values are as far apart as the rule asks": {
			first:  "slide",
			second: miss,
			right:  "10.5\u00a0ms, not 10.0",
			wrong:  "11\u00a0ms, not 10",
			seen:   "two values as far apart",
		},
		"a slide whose values give another figure": {
			first: "slide", second: "12.4,12.4,12.4",
			right: "12.4\u00a0ms, not 10.0", wrong: "12\u00a0ms, not 10",
			seen: "24%, and the two values give 20.0000",
		},
		"a slide whose numbers of runs change places": {
			first: "slide", second: rise,
			right: "3 with two and 2 with one", wrong: "2 with two and 3 with one",
			seen: `no "3"`,
		},
		"a slide whose numbers of runs have no name": {
			first: "slide", second: rise,
			right: "3 with two and 2 with one", wrong: "3 and 2", seen: `no " with two"`,
		},
		"a slide that says the contrary way": {
			first: "slide", second: rise, right: "as long", wrong: "as short", seen: "as long",
		},
		"a slide whose values change places": {
			first: "slide", second: rise,
			right: "15\u00a0ms, not 10", wrong: "10\u00a0ms, not 15", seen: "no level of",
		},
		"a slide of a miss that says what it does not": {
			first: "slide", second: miss, right: "less than 10%", wrong: "less than 5%",
			seen: "another percent",
		},
		"a slide of a miss that is told as a difference": {
			first: "slide", second: miss, right: "Not clear if it is more time",
			wrong: "5% more time", seen: `no "Not clear if "`,
		},
		"a slide with another zero": {
			first: "slide", second: rise, right: "0\u00a0ms", wrong: "5\u00a0ms", seen: `no "0"`,
		},
		"a sheet that leaves its condition out": {
			first: "sheet", second: rise, right: " After a wait.", wrong: "",
			seen: `no " "`,
		},
		"a sheet that says another way is better": {
			first: "sheet", second: rise, right: "ess is better", wrong: "ore is better",
			seen: "is better",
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

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package result reads a result that follows its contract, refuses by name each part that leaves
// it, judges its differences by the rule of its study, and writes the title, the sentence and the
// foot of a page, and the words of an image, a slide, a sheet and a cover.
//
//nolint:maintidx // The members of each kind stay in one table.
package result

import "math/big"

// Kind is what a result holds.
type Kind string

// The kinds of a result: a yes or a no for each thing, the runs of one thing in two groups, two
// things measured two by two, one to three things measured in the same way, and values in the
// order of time or of load.
const (
	Answers  Kind = "answers"
	Outcomes Kind = "outcomes"
	Pairs    Kind = "pairs"
	Things   Kind = "things"
	Trend    Kind = "trend"
)

const (
	memberAnswer     = "answer"
	memberApart      = "apart"
	memberBasis      = "basis"
	memberBetter     = "better"
	memberClaims     = "claims"
	memberConditions = "conditions"
	memberDigits     = "digits"
	memberEach       = "each"
	memberFull       = "full"
	memberKind       = "kind"
	memberLeast      = "least"
	memberMarks      = "marks"
	memberMeasure    = "measure"
	memberMissing    = "missing"
	memberName       = "name"
	memberPercent    = "percent"
	memberPhrase     = "phrase"
	memberRule       = "rule"
	memberRuns       = "runs"
	memberSaid       = "said"
	memberSeries     = "series"
	memberShort      = "short"
	memberSource     = "source"
	memberStatistic  = "statistic"
	memberThing      = "thing"
	memberTitle      = "title"
	memberUnit       = "unit"
	memberWords      = "words"
)

const (
	mean   = "mean"
	median = "median"
)

// Number is a number as the data writes it, with no rounding.
type Number struct {
	big.Rat
}

// Result is the content of the contract: all that a study says of one measure.
type Result struct {
	Digits     *Whole   `json:"digits"`
	Claims     *Claims  `json:"claims"`
	Each       *Noun    `json:"each"`
	Rule       *Rule    `json:"rule"`
	Thing      *Thing   `json:"thing"`
	Title      *Title   `json:"title"`
	Words      *Words   `json:"words"`
	Basis      string   `json:"basis"`
	Better     string   `json:"better"`
	Kind       Kind     `json:"kind"`
	Measure    string   `json:"measure"`
	Phrase     string   `json:"phrase"`
	Source     string   `json:"source"`
	Statistic  string   `json:"statistic"`
	Unit       string   `json:"unit"`
	Conditions []Forms  `json:"conditions"`
	Marks      []Mark   `json:"marks"`
	Series     []Series `json:"series"`
	Things     []Thing  `json:"things"`
}

// Rule says when a difference holds: how large it is at least, and whether the runs of the two
// must lie apart.
type Rule struct {
	Apart   *bool   `json:"apart"`
	Least   *Number `json:"least"`
	Percent *Number `json:"percent"`
}

// Thing is what was measured: with its runs, with the reason why it has none, or with an answer.
type Thing struct {
	Answer  *bool     `json:"answer"`
	Missing string    `json:"missing"`
	Name    string    `json:"name"`
	Said    string    `json:"said"`
	Short   string    `json:"short"`
	Runs    []*Number `json:"runs"`
	Code    bool      `json:"code"`
}

// Whole is a count, as the data writes it.
type Whole int64

// Shape is what a kind asks for: its members, those it may have, the one that each of its things
// holds, and how many things it has.
type shape struct {
	asks   []string
	takes  []string
	holds  []string
	fewest int
	most   int
}

func shapes() map[Kind]shape {
	return map[Kind]shape{
		Answers: {
			asks:   []string{memberKind, memberMeasure, memberConditions, string(Things)},
			takes:  []string{memberBetter},
			holds:  []string{memberAnswer},
			fewest: 1, most: mostThings,
		},
		Outcomes: {
			asks: []string{
				memberKind, memberMeasure, memberUnit, memberEach, memberConditions, memberThing,
			},
			takes:  []string{memberBasis, memberBetter, memberDigits, memberPhrase, memberTitle},
			holds:  []string{memberRuns},
			fewest: 1, most: 1,
		},
		Pairs: {
			asks: []string{
				memberKind, memberMeasure, memberUnit, memberEach, memberStatistic,
				memberConditions, string(Things),
			},
			takes:  []string{memberBasis, memberBetter, memberDigits, memberPhrase},
			holds:  []string{memberRuns},
			fewest: 2, most: 2,
		},
		Things: {
			asks: []string{
				memberKind, memberMeasure, memberUnit, memberEach, memberStatistic,
				memberConditions, memberRule, string(Things),
			},
			takes: []string{
				memberBasis, memberBetter, memberDigits, memberPhrase, memberTitle, memberWords,
			},
			holds:  []string{memberRuns, memberMissing},
			fewest: 1, most: mostThings,
		},
		Trend: {
			asks: []string{
				memberKind, memberMeasure, memberUnit, memberEach, memberConditions, memberMarks,
				memberSeries,
			},
			takes: []string{
				memberBasis, memberBetter, memberClaims, memberDigits, memberPhrase, memberRule,
				memberSource, memberStatistic, memberTitle,
			},
			holds:  []string{memberRuns},
			fewest: 1, most: mostSeries,
		},
	}
}

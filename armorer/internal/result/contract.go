// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package result reads a result that follows its contract, and refuses by name each part that
// leaves it.
//
//nolint:maintidx // The members of each kind stay in one table.
package result

import "math/big"

// Kind is what a result holds.
type Kind string

// Things is a result of one to three things, measured in the same way.
const Things Kind = "things"

const (
	memberApart      = "apart"
	memberBasis      = "basis"
	memberBetter     = "better"
	memberConditions = "conditions"
	memberDigits     = "digits"
	memberEach       = "each"
	memberKind       = "kind"
	memberLeast      = "least"
	memberMeasure    = "measure"
	memberName       = "name"
	memberPercent    = "percent"
	memberPhrase     = "phrase"
	memberRule       = "rule"
	memberSaid       = "said"
	memberShort      = "short"
	memberStatistic  = "statistic"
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
	Digits     *Whole  `json:"digits"`
	Each       *Noun   `json:"each"`
	Rule       *Rule   `json:"rule"`
	Title      *Title  `json:"title"`
	Words      *Words  `json:"words"`
	Basis      string  `json:"basis"`
	Better     string  `json:"better"`
	Kind       Kind    `json:"kind"`
	Measure    string  `json:"measure"`
	Phrase     string  `json:"phrase"`
	Statistic  string  `json:"statistic"`
	Unit       string  `json:"unit"`
	Conditions []Forms `json:"conditions"`
	Things     []Thing `json:"things"`
}

// Rule says when a difference holds: how large it is at least, and whether the runs of the two
// must lie apart.
type Rule struct {
	Apart   *bool   `json:"apart"`
	Least   *Number `json:"least"`
	Percent *Number `json:"percent"`
}

// Thing is what was measured: with its runs, or with the reason why it has none.
type Thing struct {
	Missing string    `json:"missing"`
	Name    string    `json:"name"`
	Said    string    `json:"said"`
	Short   string    `json:"short"`
	Runs    []*Number `json:"runs"`
	Code    bool      `json:"code"`
}

// Whole is a count, as the data writes it.
type Whole int64

type shape struct {
	asks  []string
	takes []string
}

func shapes() map[Kind]shape {
	return map[Kind]shape{
		Things: {
			asks: []string{
				memberKind, memberMeasure, memberUnit, memberEach, memberStatistic,
				memberConditions, memberRule, string(Things),
			},
			takes: []string{
				memberBasis, memberBetter, memberDigits, memberPhrase, memberTitle, memberWords,
			},
		},
	}
}

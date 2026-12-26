// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

const lowestFirst = "lowest first"

// ErrFoot refuses the foot of a kind that has none.
var ErrFoot = errors.New("result: a kind that no foot is written for")

// Foot gives the words under the runs of a page: the zero, which way is better, how many runs there
// are and their order.
func (reading *Reading) Foot() (string, error) {
	result := reading.Result

	switch result.Kind {
	case Answers, Trend:
		return "", result.named(refuse(ErrFoot, memberKind, string(result.Kind),
			"only things, outcomes and pairs have one: leave the foot out: a yes or a no has no "+
				"runs, and a trend has none yet"))
	case Pairs:
		return reading.footOfPairs(), nil
	case Outcomes, Things:
		return reading.under(reading.count(), reading.Groups[0].Thing.says()), nil
	default:
		return "", about(ErrKind, string(result.Kind))
	}
}

// OfEach says how many runs each level is made of, where all are made of as many.
func (result *Result) ofEach(counts []int) string {
	if len(counts) == 1 {
		return result.Each.counted(counts[0])
	}

	return result.Each.counted(counts[0]) + eachOne
}

// Count says how many runs an outcome has, or each thing. Where they differ the sentence says it of
// the two that it judges, and of the only two that there are, so the foot says it of three, and
// whose they are: the sentence names two of them in another order.
func (reading *Reading) count() string {
	counts := reading.counts()

	switch {
	case reading.Result.Kind == Outcomes:
		return reading.Result.Each.counted(len(reading.Result.Thing.Runs))
	case len(counts) == 0:
		return ""
	case slices.Min(counts) == slices.Max(counts):
		return reading.Result.ofEach(counts)
	case len(counts) > twoThings || !reading.judged() && len(reading.Groups) > twoThings:
		return reading.countNamed()
	default:
		return ""
	}
}

// CountAlone says what the levels are too, and how many runs each has where they differ.
func (reading *Reading) countAlone() string {
	result, counts := reading.Result, reading.counts()

	switch {
	case len(counts) == 0:
		return ""
	case slices.Min(counts) != slices.Max(counts):
		return result.taken(counts...)
	case counts[0] == 1:
		return result.ofEach(counts)
	default:
		return result.Statistic + " of " + result.ofEach(counts)
	}
}

// CountNamed says what the levels are, and how many runs stand for each, by its name.
func (reading *Reading) countNamed() string {
	result, parts := reading.Result, make([]string, 0, len(reading.Groups))

	for index := range reading.Groups {
		group := &reading.Groups[index]

		switch runs := len(group.Runs); {
		case runs == 0:
		case len(parts) == 0:
			parts = append(parts, result.Each.counted(runs)+with+group.Thing.says())
		default:
			parts = append(parts, spelled(runs)+with+group.Thing.says())
		}
	}

	return result.Statistic + "s of " + listed(parts)
}

// Counts gives how many runs stand for each level.
func (reading *Reading) counts() []int {
	counts := make([]int, 0, len(reading.Groups))

	for index := range reading.Groups {
		if runs := len(reading.Groups[index].Runs); runs != 0 {
			counts = append(counts, runs)
		}
	}

	return counts
}

// Under gives the foot of things or of an outcome, with the count of its runs as it is given.
func (reading *Reading) under(count, first string) string {
	foot := joined(reading.amount("0"), reading.Result.wish(), count, reading.order())
	if len(reading.Groups) > twoThings && reading.hasStep() {
		foot = closed(foot) + " Each step is from " + first
	}

	return foot
}

func (reading *Reading) footOfPairs() string {
	runs, things := sorted(reading.Groups[0].Runs), reading.Result.Things
	low, high := reading.gap(runs[0]), reading.gap(runs[len(runs)-1])

	order, count := reading.order(), strconv.Itoa(len(runs))+noBreak+string(Pairs)
	gaps := reading.pointed(low + " to " + high)

	switch {
	case len(runs) == 1:
		gaps, count = reading.pointed(low), onePair
	case low == high:
		gaps, order = "each "+reading.pointed(low), ""
	default:
	}

	return things[1].says() + " less " + things[0].says() + ": " +
		joined(gaps, count, reading.Result.wish(), order)
}

// HasStep says whether a drawing has a step: a difference that holds, or one that is too little,
// whose step goes as far as the rule asks.
func (reading *Reading) hasStep() bool {
	return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {
		return verdict.Why == Holds || verdict.Why == TooLittle && verdict.change.Sign() != 0
	})
}

func (reading *Reading) order() string {
	if reading.Result.Kind == Outcomes {
		return lowestFirst
	}

	for index := range reading.Groups {
		runs := reading.Groups[index].Runs
		for _, run := range runs {
			if run.Cmp(runs[0]) != 0 {
				return lowestFirst
			}
		}
	}

	return ""
}

func (result *Result) wish() string {
	if result.Better == "" {
		return ""
	}

	return result.Better + " is better"
}

func joined(parts ...string) string {
	return strings.Join(
		slices.DeleteFunc(parts, func(part string) bool { return part == "" }), comma,
	)
}

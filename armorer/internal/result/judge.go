// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
)

// The refusals of a result that cannot be judged.
var (
	ErrDigits = errors.New("result: digits that hide what was measured")
	ErrGroups = errors.New("result: runs that do not fall in two groups")
)

// Why is what a difference was found to be, by the rule of its study.
type Why string

// The verdicts, from the one that a sentence speaks of first.
const (
	Holds     Why = "holds"
	Mixed     Why = "mixed"
	TooLittle Why = "too little"
	OneRun    Why = "one run"
	Missing   Why = "missing" //nolint:goconst // A verdict, and no member of the data.
)

const (
	fewestRuns = 3
	hundred    = 100
	noVerdict  = -1
	plus       = "+"
)

// Group is what one line of runs holds, with the level that stands for it. The runs of a pair are
// its differences, the second thing less the first, and Thing is the second. A trend has two groups
// for each series that it claims, its first values and its last.
type Group struct {
	Level *big.Rat
	Runs  []*big.Rat
	Thing Thing
}

// Reading is a result with its verdicts: of each later group against the first one, and in a trend
// of the end of each series claimed against its start. Lead is the place of the verdict that a
// sentence speaks of, or -1 when nothing is compared. The title of a trend speaks of its first one
// instead.
type Reading struct {
	Result   *Result
	Groups   []Group
	Verdicts []Verdict
	Lead     int
	digits   int
}

// Verdict is the difference of one thing from the first, or of the last values of a series from its
// first ones. Claim is how a piece says it, and Short how a table does. Left is a unit too long for
// the claim, for the sentence that follows it.
type Verdict struct {
	asks    *big.Rat
	change  *big.Rat
	from    *big.Rat
	least   *big.Rat
	level   *big.Rat
	needs   *big.Rat
	part    *big.Rat
	Claim   string
	Short   string
	Sign    string
	Why     Why
	left    string
	byShare bool
}

// Judge gives the levels of a result, and one verdict for each thing after the first or for each
// series that a trend claims.
func (result *Result) Judge() (*Reading, error) {
	groups, err := result.groups()
	if err != nil {
		return nil, result.named(err)
	}

	reading := &Reading{
		Result: result, Groups: groups, Verdicts: result.compared(groups), Lead: noVerdict,
	}

	err = result.checkLargest(reading.Verdicts)
	if err != nil {
		return nil, result.named(err)
	}

	if !reading.setDigits() {
		return nil, result.named(reading.hidden())
	}

	for index := range reading.Verdicts {
		reading.say(&reading.Verdicts[index])
	}

	reading.setLead()

	return reading, nil
}

// SetLead finds the verdict to speak of: the first of the strongest kind there is.
func (reading *Reading) setLead() {
	for _, why := range []Why{Holds, Mixed, TooLittle, OneRun, Missing} {
		for index := range reading.Verdicts {
			if reading.Verdicts[index].Why == why {
				reading.Lead = index

				return
			}
		}
	}
}

// Compare judges the second group against the first, by the rule of the study.
func (result *Result) compare(first, second *Group) Verdict {
	if len(first.Runs) == 0 || len(second.Runs) == 0 {
		return Verdict{Why: Missing}
	}

	way := between(first.Level, second.Level)
	verdict := Verdict{
		change: size(way), from: first.Level, level: second.Level, needs: new(big.Rat),
		Sign: signOf(way),
	}
	verdict.ask(result.Rule, first.Level)

	switch {
	case len(first.Runs) == 1 || len(second.Runs) == 1:
		verdict.Why = OneRun
	case *result.Rule.Apart && !apart(first.Runs, second.Runs):
		verdict.Why = Mixed
	case way.Sign() == 0 || verdict.change.Cmp(verdict.needs) < 0:
		verdict.Why = TooLittle
	default:
		verdict.Why = Holds
	}

	return verdict
}

// Compared judges each thing after the first against it, and in a trend the last values of each
// series claimed against its first ones.
func (result *Result) compared(groups []Group) []Verdict {
	verdicts := make([]Verdict, 0, len(groups))

	if result.Kind == Things {
		for index := range groups[1:] {
			verdicts = append(verdicts, result.compare(&groups[0], &groups[index+1]))
		}
	}

	if result.Kind == Trend {
		for ends := range slices.Chunk(groups, bothEnds) {
			verdicts = append(verdicts, result.compare(&ends[0], &ends[1]))
		}
	}

	return verdicts
}

// Differences gives, for each pair of runs, the second thing less the first.
func (result *Result) differences() []*big.Rat {
	first, second := exact(result.Things[0].Runs), exact(result.Things[1].Runs)
	runs := make([]*big.Rat, 0, len(first))

	for index := range first {
		runs = append(runs, between(first[index], second[index]))
	}

	return runs
}

func (result *Result) group(thing *Thing, runs []*big.Rat) Group {
	if len(runs) == 0 {
		return Group{Thing: *thing}
	}

	return Group{Thing: *thing, Runs: runs, Level: level(result.Statistic, runs)}
}

// Groups gives the runs that each level stands for.
func (result *Result) groups() ([]Group, error) {
	switch result.Kind {
	case Outcomes:
		return result.parted()
	case Pairs:
		return []Group{result.group(&result.Things[1], result.differences())}, nil
	case Answers, Things:
		groups := make([]Group, 0, len(result.Things))
		for index := range result.Things {
			thing := &result.Things[index]
			groups = append(groups, result.group(thing, exact(thing.Runs)))
		}

		return groups, nil
	case Trend:
		return result.claimed(), nil
	default:
		return nil, about(ErrKind, string(result.Kind))
	}
}

// Parted cuts the runs of one thing at their widest gap, which must be wider than either group.
func (result *Result) parted() ([]Group, error) {
	runs := sorted(exact(result.Thing.Runs))
	cut, widest := 0, new(big.Rat)

	for index := range runs[1:] {
		if gap := between(runs[index], runs[index+1]); gap.Cmp(widest) > 0 {
			cut, widest = index+1, gap
		}
	}

	groups := make([]Group, 0, 2)

	for _, part := range [][]*big.Rat{runs[:cut], runs[cut:]} {
		if len(part) < fewestRuns || widest.Cmp(between(part[0], part[len(part)-1])) <= 0 {
			return nil, refuse(ErrGroups, memberThing+"/"+memberRuns, "",
				"write this thing alone, as the kind things: two groups have three runs each at "+
					"least, and between them more room than within either")
		}

		groups = append(groups, result.group(result.Thing, part))
	}

	return groups, nil
}

// Ask sets how large the difference must be: the larger of the two that the rule may ask.
func (verdict *Verdict) ask(rule *Rule, from *big.Rat) {
	if from.Sign() != 0 {
		verdict.part = partOf(verdict.change, size(from))
	}

	if rule.Least != nil {
		verdict.least, verdict.needs = &rule.Least.Rat, &rule.Least.Rat
	}

	if rule.Percent == nil {
		return
	}

	verdict.asks = &rule.Percent.Rat

	share := new(big.Rat).Mul(size(from), verdict.asks)
	share.Quo(share, big.NewRat(hundred, 1))

	if share.Cmp(verdict.needs) >= 0 {
		verdict.needs, verdict.byShare = share, true
	}
}

func about(cause error, name string) error {
	return fmt.Errorf("%w: %q", cause, name)
}

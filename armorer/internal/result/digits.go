// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The arithmetic stays in one place; every error wraps a refusal.
package result

import (
	"math/big"
	"slices"
	"strconv"
	"strings"
)

const (
	oneMore  = 1
	tenth    = 10
	twoShown = 2
)

// Figure gives the number that a verdict is said with, its digits, and whether it is a share of the
// first level.
func (reading *Reading) figure(verdict *Verdict) (change *big.Rat, digits int, share bool) {
	digits, share = reading.share(verdict)

	switch {
	case share && reading.Result.Unit != percent && (verdict.Why == Holds || verdict.byShare):
		return verdict.part, digits, true
	case verdict.Why == TooLittle:
		return verdict.change, shortest(verdict.change, verdict.needs), false
	default:
		change, _ = reading.shown(verdict)

		return change, reading.digits, false
	}
}

// Finds says whether who subtracts the two levels, as they are written, gets what the verdict says,
// and finds that it reaches what the rule asks, or that it does not. What holds is asked as a share
// as it is said, and in the unit or in points by the share of the two levels, in the digits of the
// percent of the rule.
func (reading *Reading) finds(verdict *Verdict) bool {
	change, digits, share := reading.figure(verdict)
	gap, part := reading.shown(verdict)
	found, reached := gap, part

	if share {
		found = part
	}

	if verdict.Why == Holds && verdict.asks != nil && part != nil {
		reached = rounded(part, reading.finest(verdict))
	}

	missed := under(gap, verdict.least) || under(reached, verdict.asks)
	if verdict.change.Sign() != 0 && (gap.Sign() == 0 || missed == (verdict.Why == Holds)) {
		return false
	}

	return alike(found, change, digits)
}

// Finest gives the digits of the share that what holds is asked by: those it is said with, or in
// the unit and in points those of the percent of the rule, one at least unless the levels have all
// the digits that they can.
func (reading *Reading) finest(verdict *Verdict) int {
	_, digits, share := reading.figure(verdict)

	switch {
	case share:
		return digits
	case reading.digits < mostDigits:
		return max(places(verdict.asks), oneMore)
	default:
		return places(verdict.asks)
	}
}

// Hides finds what the levels no longer say as they are written: that something was measured, a
// difference, or that two groups lie apart.
func (reading *Reading) hides() bool {
	numbers, runs := reading.numbers()
	if reading.Result.Kind == Pairs {
		numbers = append(numbers, runs...)
	}

	if slices.ContainsFunc(numbers, func(number *big.Rat) bool {
		return number.Sign() != 0 && rounded(number, reading.digits).Sign() == 0
	}) {
		return true
	}

	if reading.Result.Kind == Outcomes {
		low, high := reading.Groups[0].Runs, reading.Groups[1].Runs

		return rounded(low[len(low)-1], reading.digits).Cmp(rounded(high[0], reading.digits)) >= 0
	}

	return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {
		return (verdict.Why == Holds || verdict.Why == TooLittle) && !reading.finds(&verdict)
	})
}

// Hidden refuses the digits, and says how many would do. It shows only those that a person wrote.
func (reading *Reading) hidden() error {
	found, instead := "", "write the runs in a smaller unit"
	if reading.Result.Digits != nil {
		found, instead = strconv.Itoa(reading.digits), leaveItOut+", or "+instead
	}

	for reading.digits < mostDigits {
		reading.digits++

		if !reading.hides() {
			return refuse(ErrDigits, memberDigits, found, "write "+strconv.Itoa(reading.digits))
		}
	}

	return refuse(ErrDigits, memberDigits, found, instead)
}

// NeedsMore finds a level that no run holds, and that one digit more would tell better.
func (reading *Reading) needsMore() bool {
	return reading.Result.Kind != Outcomes &&
		slices.ContainsFunc(reading.Groups, func(group Group) bool {
			return group.Level != nil && !slices.ContainsFunc(group.Runs, func(run *big.Rat) bool {
				return run.Cmp(group.Level) == 0
			}) && !alike(rounded(group.Level, reading.digits), group.Level, reading.digits+1)
		})
}

// Numbers gives the levels, and the runs that they stand for: in a trend those of every series,
// which stand on one scale. The runs are the levels where they are what is written: in an outcome,
// and in a trend that claims nothing.
func (reading *Reading) numbers() (levels, runs []*big.Rat) {
	for index := range reading.Groups {
		runs = append(runs, reading.Groups[index].Runs...)

		if reading.Groups[index].Level != nil {
			levels = append(levels, reading.Groups[index].Level)
		}
	}

	for _, series := range reading.Result.Series {
		runs = append(runs, exact(series.Runs)...)
	}

	if reading.Result.Kind == Outcomes || len(levels) == 0 {
		levels = runs
	}

	return levels, runs
}

// SetDigits takes the digits that the study asks for, or finds them: those of the least level, and
// more until the levels give their differences, one past those of the runs at most.
func (reading *Reading) setDigits() {
	if asked := reading.Result.Digits; asked != nil {
		reading.digits = int(*asked)

		return
	}

	levels, runs := reading.numbers()
	reading.digits = digitsOf(levels, runs)

	if reading.needsMore() {
		reading.digits++
	}

	start := reading.digits
	for reading.digits < mostPlaces(runs)+oneMore && (reading.hides() || reading.strays()) {
		reading.digits++
	}

	for reading.digits > start && reading.hides() {
		reading.digits--
	}

	reading.goBack()
}

// GoBack takes the most of the fewer digits that give each share whole, where these do not, and
// where each level still shows two figures. Where none does, or where these hide something, it
// takes none. Points say no share.
func (reading *Reading) goBack() {
	if reading.Result.Unit == percent || reading.hides() || !reading.strays() {
		return
	}

	found := reading.digits
	for fewer := found - 1; fewer >= 0 && reading.figures(fewer); fewer-- {
		reading.digits = fewer
		if !reading.hides() && !reading.strays() {
			return
		}
	}

	reading.digits = found
}

// Figures says whether each level, with as many digits, shows two figures past the zeros at its
// start, or is what it was.
func (reading *Reading) figures(digits int) bool {
	levels, _ := reading.numbers()

	return !slices.ContainsFunc(levels, func(level *big.Rat) bool {
		short := strings.Replace(size(level).FloatString(digits), ".", "", 1)

		return rounded(level, digits).Cmp(level) != 0 &&
			len(strings.TrimLeft(short, "0")) < twoShown
	})
}

// Shown gives the difference of the two levels as they are written, and the share that it is of the
// first, unless that is none.
func (reading *Reading) shown(verdict *Verdict) (gap, part *big.Rat) {
	from := rounded(verdict.from, reading.digits)

	gap = size(between(from, rounded(verdict.level, reading.digits)))
	if from.Sign() != 0 {
		part = partOf(gap, size(from))
	}

	return gap, part
}

// Strays finds a share that who subtracts the levels, as they are written, does not find whole:
// points that are more or fewer than they were measured, or a percent told with a digit more. It
// asks for a digit more, and refuses nothing.
func (reading *Reading) strays() bool {
	return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {
		_, said := reading.share(&verdict)
		missed := verdict.Why == TooLittle && verdict.byShare && reading.Result.Unit != percent

		if !said || verdict.Why != Holds && !missed {
			return false
		}

		_, part := reading.shown(&verdict)

		return !alike(part, verdict.part, shortest(verdict.part, verdict.asks))
	})
}

// Share gives the digits of a difference as a share of the first level, and whether it rounds under
// a hundred. It has one more where the levels as they are written give that alone, as near a half.
func (reading *Reading) share(verdict *Verdict) (digits int, said bool) {
	if verdict.part == nil {
		return 0, false
	}

	digits = shortest(verdict.part, verdict.asks)
	said = rounded(verdict.part, digits).Cmp(big.NewRat(hundred, 1)) < 0

	_, part := reading.shown(verdict)
	if !alike(part, verdict.part, digits) && alike(part, verdict.part, digits+1) {
		digits++
	}

	return digits, said
}

// DigitsOf gives two decimals when the least level is under ten, more when it is under a tenth, so
// that two figures show, and none past those of the runs.
func digitsOf(levels, runs []*big.Rat) int {
	least := new(big.Rat)

	for _, stands := range levels {
		if stands.Sign() != 0 && (least.Sign() == 0 || size(stands).Cmp(least) < 0) {
			least = size(stands)
		}
	}

	ten := big.NewRat(tenth, 1)
	if least.Sign() == 0 || least.Cmp(ten) >= 0 {
		return 0
	}

	digits := twoShown
	for grown := new(big.Rat).Mul(least, big.NewRat(hundred, 1)); grown.Cmp(ten) < 0; digits++ {
		grown.Mul(grown, ten)
	}

	return min(digits, mostPlaces(runs))
}

func mostPlaces(runs []*big.Rat) int {
	most := 0
	for _, run := range runs {
		most = max(most, places(run))
	}

	return most
}

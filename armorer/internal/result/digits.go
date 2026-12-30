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
	default:
		change, _ = reading.shown(verdict)

		return change, reading.digits, false
	}
}

// Finds says whether who subtracts the two levels, as they are written, gets what the verdict says,
// and finds that it reaches what the rule asks, or that it does not. What holds is asked by the
// share of the two levels, in the digits that finest gives.
func (reading *Reading) finds(verdict *Verdict) bool {
	gap, reached := reading.shown(verdict)

	if verdict.Why == Holds && verdict.asks != nil && reached != nil {
		reached = rounded(reached, reading.finest(verdict))
	}

	missed := verdict.misses(gap, reached)
	if verdict.change.Sign() != 0 && (gap.Sign() == 0 || missed == (verdict.Why == Holds)) {
		return false
	}

	return reading.gives(verdict)
}

// Gives says whether the two levels, as they are written, give what was measured: a share as it is
// said, and a miss in the unit in the fewest digits that keep it under what the rule asks.
func (reading *Reading) gives(verdict *Verdict) bool {
	change, digits, share := reading.figure(verdict)
	gap, part := reading.shown(verdict)

	switch {
	case share:
		return alike(part, change, digits)
	case verdict.Why == TooLittle:
		return alike(gap, verdict.change, shortest(verdict.change, verdict.needs))
	default:
		return true
	}
}

// Finest gives the digits of the share that what holds is asked by: those of the percent of the
// rule, one at least unless the levels have all the digits that they can, or those that it is said
// with where no digits write two levels that reach the percent.
func (reading *Reading) finest(verdict *Verdict) int {
	_, digits, share := reading.figure(verdict)

	switch {
	case share && verdict.neverReaches():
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

// Blurs finds what holds and is said in the unit or in points, by levels that are not as far apart
// as was measured, in as many digits: 1.45% and 1.6% as 1% and 2%.
func (reading *Reading) blurs() bool {
	return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {
		if verdict.Why != Holds {
			return false
		}

		gap, _, share := reading.figure(&verdict)

		return !share && !alike(gap, verdict.change, reading.digits)
	})
}

// Beside gives the values that a text sets side by side: those of all the things, of the two groups
// of an outcome, or of the two ends of a series.
func (reading *Reading) beside() [][]*big.Rat {
	together := max(len(reading.Groups), 1)
	if reading.Result.Kind == Trend {
		together = bothEnds
	}

	all := make([][]*big.Rat, 0, len(reading.Groups))

	for some := range slices.Chunk(reading.Groups, together) {
		values := make([]*big.Rat, 0, len(some))
		for index := range some {
			values = append(values, reading.sayable(&some[index])...)
		}

		all = append(all, values)
	}

	return all
}

// Sayable gives the values that a text writes of a group: its level, the least and the largest run
// of an outcome, or the three of pairs.
func (reading *Reading) sayable(group *Group) []*big.Rat {
	runs := sorted(group.Runs)

	switch {
	case len(runs) == 0:
		return nil
	case reading.Result.Kind == Outcomes:
		return []*big.Rat{runs[0], runs[len(runs)-1]}
	case reading.Result.Kind == Pairs:
		return []*big.Rat{group.Level, runs[0], runs[len(runs)-1]}
	default:
		return []*big.Rat{group.Level}
	}
}

// Warps finds two values whose difference, as who subtracts them finds it, is not the one that was
// measured: it is off by a tenth of that or more, or there is none. It asks this of each two that
// stand side by side, whatever the rule says of them, since who reads them compares them.
func (reading *Reading) warps() bool {
	return slices.ContainsFunc(reading.beside(), func(values []*big.Rat) bool {
		for index, first := range values {
			if slices.ContainsFunc(values[:index], func(second *big.Rat) bool {
				return reading.warped(first, second)
			}) {
				return true
			}
		}

		return false
	})
}

func (reading *Reading) warped(first, second *big.Rat) bool {
	measured := between(first, second)
	found := between(rounded(first, reading.digits), rounded(second, reading.digits))
	off := size(between(measured, found))

	return measured.Sign() != 0 && !under(off.Mul(off, big.NewRat(tenth, 1)), size(measured))
}

// Takes says whether the digits hide nothing and warp nothing. Where none that the levels take by
// themselves tells each difference, the most of those is taken, and what is past it. Fewer are not,
// unless none that can be asked tells them and each one after hides something.
func (reading *Reading) takes() bool {
	if reading.hides() {
		return false
	}

	if !reading.warps() {
		return true
	}

	other, last := *reading, reading.mostPlaces()+oneMore

	for other.digits = range mostDigits + 1 {
		own := other.digits <= last

		if !other.hides() && (own && other.digits > reading.digits ||
			(own || reading.digits < last) && !other.warps()) {
			return false
		}
	}

	return true
}

// Hidden refuses the digits, and says the fewest that would do: of those that blur nothing, if any.
// It shows only those that a person wrote.
func (reading *Reading) hidden() error {
	found, instead := "", "write the runs in a smaller unit"
	if reading.Result.Digits != nil {
		found, instead = strconv.Itoa(reading.digits), leaveItOut+", or "+instead
	}

	for _, blurred := range []bool{false, true} {
		for digits := range mostDigits + 1 {
			reading.digits = digits

			if reading.takes() && (blurred || !reading.blurs()) {
				return refuse(ErrDigits, memberDigits, found, toWrite(digits))
			}
		}
	}

	return refuse(ErrDigits, memberDigits, found, instead)
}

// ToWrite asks for some digits, and says why where they are none, which reads as a slip.
func toWrite(digits int) string {
	if digits == 0 {
		return "write 0: whole numbers do not hide it"
	}

	return "write " + strconv.Itoa(digits)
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
// more until the levels give their differences, one past those of the runs at most. Where no more
// of them give those, it takes the most that do and blur nothing, down to those of the least level.
// It says whether there are any.
func (reading *Reading) setDigits() bool {
	if asked := reading.Result.Digits; asked != nil {
		reading.digits = int(*asked)

		return reading.takes()
	}

	levels, _ := reading.numbers()
	most := reading.mostPlaces()
	start := min(digitsOf(levels), most)
	reading.digits = start

	if reading.needsMore() {
		reading.digits++
	}

	for reading.digits < most+oneMore &&
		(reading.hides() || reading.warps() || reading.strays()) {
		reading.digits++
	}

	if reading.hides() && !reading.fewer(start) {
		return false
	}

	reading.goBack()

	return true
}

// Fewer looks for the most of the fewer digits that are taken and blur nothing, down to a least.
func (reading *Reading) fewer(least int) bool {
	for reading.digits > least {
		reading.digits--

		if reading.takes() && !reading.blurs() {
			return true
		}
	}

	return false
}

// GoBack takes the most of the fewer digits that give each share whole, where these do not, and
// where each level still shows two figures. Where none does, it takes none. Points say no share.
func (reading *Reading) goBack() {
	if reading.Result.Unit == percent || !reading.strays() {
		return
	}

	found := reading.digits
	for fewer := found - 1; fewer >= 0 && reading.figures(fewer); fewer-- {
		reading.digits = fewer
		if reading.takes() && !reading.strays() {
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

// Misses says whether two levels, as they are written, differ by less than the rule asks. A miss is
// held to the part of the rule that asks more: its sentence says that one alone.
func (verdict *Verdict) misses(gap, part *big.Rat) bool {
	switch {
	case verdict.Why == Holds:
		return under(gap, verdict.least) || under(part, verdict.asks)
	case verdict.byShare:
		return under(part, verdict.asks)
	default:
		return under(gap, verdict.least)
	}
}

// NeverReaches says whether no digits write two levels whose share is what the rule asks.
func (verdict *Verdict) neverReaches() bool {
	for digits := range mostDigits + 1 {
		_, part := (&Reading{digits: digits}).shown(verdict)
		if part != nil && !under(part, verdict.asks) {
			return false
		}
	}

	return true
}

// Strays finds a share that who subtracts the levels, as they are written, does not find whole:
// points that are more or fewer than they were measured, a percent told with a digit more, or one
// that holds and is less than the rule asks. It asks for a digit more, and refuses nothing.
func (reading *Reading) strays() bool {
	return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {
		_, said := reading.share(&verdict)
		missed := verdict.Why == TooLittle && verdict.byShare && reading.Result.Unit != percent

		if !said || verdict.Why != Holds && !missed {
			return false
		}

		_, part := reading.shown(&verdict)

		return !alike(part, verdict.part, shortest(verdict.part, verdict.asks)) ||
			verdict.Why == Holds && under(part, verdict.asks)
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
// that two figures show.
func digitsOf(levels []*big.Rat) int {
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

	return digits
}

// MostPlaces gives the most decimals of the runs as they were given. The differences of pairs may
// have fewer, as 10.9 and 8.9, which are 2 apart.
func (reading *Reading) mostPlaces() int {
	most := 0

	for _, thing := range reading.Result.all() {
		for _, run := range exact(thing.Runs) {
			most = max(most, places(run))
		}
	}

	return most
}

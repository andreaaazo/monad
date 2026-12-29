// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx,wrapcheck // Test names and fixtures are the specification.
package results

import (
	"errors"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	digitsMost = 4
	fewestRuns = 3
	noDigits   = -1
)

var digitsToWrite = regexp.MustCompile(`: write (\d)(?:: whole numbers do not hide it)?$`)

func rounded(number *big.Rat, digits int) *big.Rat {
	short, _ := new(big.Rat).SetString(number.FloatString(digits))

	return short
}

// Cut gives how many runs stand in the lower of two groups: three at least in each, and between
// the two more room than within either. It is none when the runs do not fall so.
func cut(runs []*big.Rat) int {
	room := func(first, last int) *big.Rat { return new(big.Rat).Sub(runs[last], runs[first]) }

	for place := fewestRuns; place <= len(runs)-fewestRuns; place++ {
		between := room(place-1, place)
		if between.Cmp(room(0, place-1)) > 0 && between.Cmp(room(place, len(runs)-1)) > 0 {
			return place
		}
	}

	return 0
}

// Fewest gives the decimals that the least number needs by itself: none from ten up, else two, and
// more until two figures show. They are never more than those of the runs.
func (whole *given) fewest() int {
	least, ten := new(big.Rat), big.NewRat(10, 1)

	for _, number := range whole.numbers() {
		size := new(big.Rat).Abs(number)
		if size.Sign() > 0 && (least.Sign() == 0 || size.Cmp(least) < 0) {
			least = size
		}
	}

	if least.Sign() == 0 || least.Cmp(ten) >= 0 {
		return 0
	}

	digits := 2
	for least.Mul(least, big.NewRat(100, 1)); least.Cmp(ten) < 0; digits++ {
		least.Mul(least, ten)
	}

	return min(digits, whole.places())
}

// Finer writes a result in a unit a thousand times smaller.
func finer(read *result.Result) *result.Result {
	again, thousand := *read, func(number *result.Number) *result.Number {
		if number == nil {
			return nil
		}

		return &result.Number{Rat: *new(big.Rat).Mul(&number.Rat, big.NewRat(1000, 1))}
	}
	all := func(runs []*result.Number) []*result.Number {
		runs = slices.Clone(runs)
		for index := range runs {
			runs[index] = thousand(runs[index])
		}

		return runs
	}

	again.Things, again.Series = slices.Clone(read.Things), slices.Clone(read.Series)

	for index := range again.Things {
		again.Things[index].Runs = all(again.Things[index].Runs)
	}

	for index := range again.Series {
		again.Series[index].Runs = all(again.Series[index].Runs)
	}

	if read.Rule != nil {
		rule := *read.Rule
		rule.Least, again.Rule = thousand(rule.Least), &rule
	}

	return &again
}

// Judged judges a result again, with other digits than its own, or with none.
func judged(read *result.Result, digits int) (*result.Reading, error) {
	again, whole := *read, result.Whole(digits)

	again.Digits = &whole
	if digits == noDigits {
		again.Digits = nil
	}

	return again.Judge()
}

// Obeyed writes the digits that a refusal asks for. Told no number, it leaves them out, and then
// takes a unit a thousand times smaller, and one a million. It gives what is read then, and none
// where nothing is.
func obeyed(read *result.Result, refusal error) *result.Reading {
	for _, again := range []*result.Result{read, finer(read), finer(finer(read))} {
		if told(refusal) != noDigits {
			break
		}

		read = again

		reading, err := judged(read, noDigits)
		if err == nil {
			return reading
		}

		refusal = err
	}

	reading, err := judged(read, told(refusal))
	if err != nil {
		return nil
	}

	return reading
}

// Told gives the digits that a refusal asks for, if any.
func told(refusal error) int {
	if number := digitsToWrite.FindStringSubmatch(refusal.Error()); number != nil {
		return int(number[1][0] - '0')
	}

	return noDigits
}

// Words gives all that a reading says of its differences.
func words(reading *result.Reading) []string {
	said := make([]string, 0, len(reading.Verdicts))
	for index := range reading.Verdicts {
		said = append(said, reading.Verdicts[index].Claim+"|"+reading.Verdicts[index].Short)
	}

	return said
}

// Written rounds the two levels and subtracts them, as who reads them does. It gives the change
// with its sign, and its size in per cent of the first, unless that is none.
func (found *fact) written(digits int) (change, part *big.Rat) {
	from := rounded(found.from, digits)
	change = new(big.Rat).Sub(rounded(found.level, digits), from)

	if from.Sign() == 0 {
		return change, nil
	}

	part = new(big.Rat).Quo(new(big.Rat).Abs(change), from)

	return change, part.Mul(part, big.NewRat(100, 1))
}

// Astray says whether who reads the levels does not find the share that was measured, in the fewest
// decimals that it needs to be something and on its side of the rule.
func (whole *given) astray(found *fact, part *big.Rat) bool {
	for digits := 0; ; digits++ {
		short := rounded(found.part, digits)
		if short.Sign() != 0 && whole.missed(nil, short) == whole.missed(nil, found.part) {
			return short.Cmp(big.NewRat(100, 1)) < 0 && short.Cmp(rounded(part, digits)) != 0
		}
	}
}

// Owes says whether a share must be whole where the levels give it so in as many decimals: where
// nobody asked for others, in one past those of the runs, and in fewer that show each level.
func (text *scan) owes(digits int) bool {
	last := text.places() + 1

	return text.Digits == nil && (digits == last || digits < last && text.shows(digits))
}

// Shows says whether who reads the levels, in as many decimals, sees two figures of each, past
// the zeros at its start, or all that it was.
func (text *scan) shows(digits int) bool {
	ten := big.NewRat(10, 1)
	for range digits {
		ten.Mul(ten, big.NewRat(1, 10))
	}

	return !slices.ContainsFunc(text.groups(), func(one group) bool {
		if len(one.runs) == 0 {
			return false
		}

		level := levelOf(text.Statistic, one.runs)
		short := rounded(level, digits)

		return short.Cmp(level) != 0 && short.Cmp(ten) < 0
	})
}

// Leads says whether the first series claimed changes more than every other, in the unit and in
// per cent, where both have one.
func (whole *given) leads() bool {
	most := whole.Claims.Series[0]
	first := whole.fact(whole.ends(most))

	return !slices.ContainsFunc(whole.Series, func(one *measured) bool {
		other := whole.fact(whole.ends(one.Name))

		return one.Name != most && (other.change.Cmp(first.change) >= 0 ||
			first.part != nil && other.part != nil && other.part.Cmp(first.part) >= 0)
	})
}

// Levels reads a result again with each number of decimals that its levels may have. One of them
// says what the result says by itself. Where nobody asked for them, they are one more than those of
// the runs at most, and where that gives no whole share, no fewer do that show each level.
func (whole *given) levels(read *result.Result, reading *result.Reading, tally *counts) []*scan {
	facts, own, astray, most := whole.facts(), noDigits, false, whole.places()+1
	texts, better := []*scan{whole.reads(facts, "the decimals")}, whole.better(read)

	for digits := range max(digitsMost, most) + 1 {
		again, err := judged(read, digits)
		if err != nil {
			texts[0].says(
				!whole.would(reading, better, digits),
				"%d of them would do",
				digits,
			)

			continue
		}

		text := whole.reads(facts, strconv.Itoa(digits)+" decimals")
		text.says(!better(digits), "others tell more of the difference")
		text.hides(digits)
		texts = append(texts, text)
		strays := text.subtracts(again, digits)

		if own == noDigits && slices.Equal(words(again), words(reading)) {
			own, astray = digits, strays
		}

		texts[0].says(!astray || strays || !text.owes(digits),
			"%d of them give each share whole", digits)
	}

	if astray {
		tally.add("a share with a decimal")
	}

	texts[0].says(own != noDigits, "none say it so")
	texts[0].says(!astray || whole.sharp(reading, own), "%d of them give another difference", own)
	texts[0].says(whole.Digits != nil || own <= most, "%d of them are too many", own)

	return texts
}

// Missed says whether a difference is less than the rule asks.
func (whole *given) missed(change, part *big.Rat) bool {
	least, percent := whole.Rule.Least, whole.Rule.Percent

	return least != nil && change != nil && change.Cmp(&least.Rat) < 0 ||
		percent != nil && part != nil && part.Cmp(&percent.Rat) < 0
}

// Obeys does what a refusal says, and wants a result that is judged.
func (whole *given) obeys(read *result.Result, refusal error, tally *counts) *scan {
	text := whole.reads(nil, refusal.Error())

	switch {
	case errors.Is(refusal, result.ErrGroups):
		tally.add("groups refused")
		text.says(len(whole.groups()[0].runs) == 0, "two groups")
	case errors.Is(refusal, result.ErrMost):
		tally.add("most refused")
		text.says(!whole.leads(), "the first series changes most")
	default:
		tally.add("digits refused")
		text.says(errors.Is(refusal, result.ErrDigits), "a refusal with no name")

		reading := obeyed(read, refusal)
		text.says(reading != nil, "no way out")
		text.says(
			reading == nil || !whole.wouldAny(read, reading, refusal),
			"decimals that would do",
		)

		best := whole.best(read)
		text.says(told(refusal) == best, "other decimals than the %d that do", best)
	}

	return text
}

// Best looks for the fewest decimals that the judge takes: of those that blur nothing, if any.
func (whole *given) best(read *result.Result) int {
	fewest, sharp := noDigits, false

	for digits := digitsMost; digits >= 0; digits-- {
		reading, err := judged(read, digits)
		if err != nil {
			continue
		}

		if blurs := whole.blurs(reading, digits); !blurs || !sharp {
			fewest, sharp = digits, !blurs
		}
	}

	return fewest
}

// Blurs says whether what holds is told in the unit or in points, and who subtracts the two levels
// finds another difference than the one that was measured, in as many decimals.
func (whole *given) blurs(reading *result.Reading, digits int) bool {
	facts := whole.facts()

	for index := range reading.Verdicts {
		found := &facts[index+1]
		if found.why != result.Holds || strings.HasSuffix(reading.Verdicts[index].Claim, "%") {
			continue
		}

		change, _ := found.written(digits)
		if change.Abs(change).Cmp(rounded(found.change, digits)) != 0 {
			return true
		}
	}

	return false
}

// Sharp says whether the decimals that nobody asked for blur nothing, unless they are the most that
// the levels take by themselves.
func (whole *given) sharp(reading *result.Reading, digits int) bool {
	return whole.Digits != nil || digits > whole.places() || !whole.blurs(reading, digits)
}

// Would says whether the levels, with as many decimals, say what is read with others, and none tell
// more of a difference: then who refuses them is wrong. It works them out from the numbers.
func (whole *given) would(
	reading *result.Reading, better func(digits int) bool, digits int,
) bool {
	text := whole.reads(whole.facts(), "")
	text.hides(digits)
	text.subtracts(reading, digits)

	return text.fault == "" && !better(digits)
}

// WouldAny looks for decimals that were refused and would do: those that the study asks for. Where
// it asks for none, all from those that the least number needs by itself to one more than the runs
// have, and every other from there where the refusal gives no number.
func (whole *given) wouldAny(
	read *result.Result, reading *result.Reading, refusal error,
) bool {
	if whole.Digits != nil {
		return whole.would(reading, whole.better(read), *whole.Digits)
	}

	most, better := whole.places()+1, whole.better(read)
	if !digitsToWrite.MatchString(refusal.Error()) {
		most = max(digitsMost, most)
	}

	for digits := whole.fewest(); digits <= most; digits++ {
		if whole.would(reading, better, digits) && !whole.blurs(reading, digits) {
			return true
		}
	}

	return false
}

// Beside gives the values that a text sets side by side, two by two: the levels of all the things,
// the two ends of a series, or of an outcome and of pairs each number that their sentence says.
func (whole *given) beside() [][]*big.Rat {
	all, together := make([][]*big.Rat, 0, awayMost), awayMost
	if whole.Kind == "trend" {
		together = 2
	}

	for ends := range slices.Chunk(whole.groups(), together) {
		values := make([]*big.Rat, 0, awayMost)
		for _, one := range ends {
			values = append(values, whole.written(one.runs)...)
		}

		for first := range values {
			for second := range first {
				all = append(all, []*big.Rat{values[second], values[first]})
			}
		}
	}

	return all
}

func (whole *given) written(runs []*big.Rat) []*big.Rat {
	values := make([]*big.Rat, 0, awayMost)
	if len(runs) == 0 {
		return values
	}

	if whole.Kind != "outcomes" {
		values = append(values, levelOf(whole.Statistic, runs))
	}

	if whole.Kind == "outcomes" || whole.Kind == "pairs" {
		values = append(values,
			slices.MinFunc(runs, (*big.Rat).Cmp), slices.MaxFunc(runs, (*big.Rat).Cmp))
	}

	return values
}

// Tells says whether who subtracts two values that stand side by side, as they are written, finds
// more than nine tenths of what was measured between them, and less than eleven.
func (whole *given) tells(digits int) bool {
	for _, two := range whole.beside() {
		measured := new(big.Rat).Sub(two[1], two[0])
		if measured.Sign() == 0 {
			continue
		}

		found := new(big.Rat).Sub(rounded(two[1], digits), rounded(two[0], digits))
		found.Quo(found, measured)

		if found.Cmp(big.NewRat(9, 10)) <= 0 || found.Cmp(big.NewRat(11, 10)) >= 0 {
			return false
		}
	}

	return true
}

// Better says whether a number of decimals does not tell each difference, and has a better one
// among those that the judge takes. The levels take one past those of the runs at most by
// themselves: up to there any that tells is better, and so is a larger one. Of fewer, any that can
// be asked and tells.
func (whole *given) better(read *result.Result) func(digits int) bool {
	last, taken := whole.places()+1, make([]int, 0, digitsMost+1)

	for digits := range digitsMost + 1 {
		if _, err := judged(read, digits); err == nil {
			taken = append(taken, digits)
		}
	}

	return func(digits int) bool {
		return !whole.tells(digits) && slices.ContainsFunc(taken, func(other int) bool {
			return other > digits && other <= last ||
				whole.tells(other) && (other <= last || digits < last)
		})
	}
}

// Places gives the decimals of the runs.
func (whole *given) places() int {
	most := 0

	for _, one := range slices.Concat(whole.Things, whole.Series, []*measured{whole.Thing}) {
		if one != nil {
			for _, run := range one.values() {
				places, _ := run.FloatPrec()
				most = max(most, places)
			}
		}
	}

	return most
}

// Numbers gives all that a person would read: each level, the runs too where they are said, and the
// values of a trend that claims nothing.
func (whole *given) numbers() []*big.Rat {
	numbers := make([]*big.Rat, 0, awayMost)

	for _, one := range whole.groups() {
		if len(one.runs) > 0 {
			numbers = append(numbers, levelOf(whole.Statistic, one.runs))
		}

		if whole.Kind == "outcomes" || whole.Kind == "pairs" {
			numbers = append(numbers, one.runs...)
		}
	}

	if whole.Claims == nil {
		for _, one := range whole.Series {
			numbers = append(numbers, one.values()...)
		}
	}

	return numbers
}

// Hides wants each number that a person would read written as something, when it is, and the two
// groups of an outcome apart.
func (text *scan) hides(digits int) {
	for _, number := range text.numbers() {
		text.says(number.Sign() == rounded(number, digits).Sign(), "%s is none", number)
	}

	if groups := text.groups(); text.Kind == "outcomes" {
		low, high := groups[0].runs[len(groups[0].runs)-1], groups[1].runs[0]
		text.says(rounded(low, digits).Cmp(rounded(high, digits)) < 0, "two groups that touch")
	}
}

// Reached says whether some decimals write two levels that are as far apart as the percent asks.
func (whole *given) reached(found *fact) bool {
	for digits := range digitsMost + 1 {
		if _, part := found.written(digits); part != nil && !whole.missed(nil, part) {
			return true
		}
	}

	return false
}

// Slack gives how far under the percent of the rule the share of what holds may read: half of the
// last decimal that the percent has, as who rounds to it reads, and of one decimal at least unless
// the levels have the most there are. A share may fall short by as much as it is rounded, where no
// decimals write two levels that reach the percent.
func (whole *given) slack(found *fact, short string, digits int) *big.Rat {
	half := big.NewRat(1, 2)
	if whole.Rule.Percent == nil || strings.HasSuffix(short, "%") && !whole.reached(found) {
		return half
	}

	places, _ := whole.Rule.Percent.FloatPrec()
	if digits < digitsMost {
		places = max(places, 1)
	}

	for range places {
		half.Mul(half, big.NewRat(1, 10))
	}

	return half
}

// Subtract wants what is said of a difference from who subtracts its two levels as they are
// written, on its side of the rule.
func (text *scan) subtract(found *fact, short string, digits int) bool {
	change, part := found.written(digits)
	text.says(change.Sign() == found.way, "%q goes the other way", short)

	seen, share := change.Abs(change), strings.HasSuffix(short, "%")
	if share {
		seen = part
	}

	said := text.reads(nil, strings.TrimLeft(short, "+−")).number()
	text.says(
		seen != nil && rounded(seen, said.digits).Cmp(said.Rat) == 0,
		"the levels do not give %q",
		short,
	)

	if part == nil {
		text.says(text.missed(change, nil) == (found.why == result.TooLittle),
			"%q is not on its side of the rule", short)

		return false
	}

	held := found.why == result.Holds
	strays := (share || held && text.Unit == "%") && text.astray(found, part)

	switch {
	case held:
		part = part.Add(part, text.slack(found, short, digits))
	case text.shares(found):
		change = nil
	default:
		part = nil
	}

	text.says(text.missed(change, part) != held, "%q is on the other side of the rule", short)

	return strays
}

// Subtracts reads each difference that holds or is too little. It says whether a share is not
// found whole.
func (text *scan) subtracts(again *result.Reading, digits int) bool {
	strays := false

	for index := range again.Verdicts {
		found := &text.facts[index+1]
		if found.way != 0 && (found.why == result.Holds || found.why == result.TooLittle) {
			strays = text.subtract(found, again.Verdicts[index].Short, digits) || strays
		}
	}

	return strays
}

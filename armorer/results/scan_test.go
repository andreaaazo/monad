// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Test names and fixtures are the specification.
package results

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const notClear = "Not clear"

type (
	// Scan reads a text from the left, and keeps the first thing in it that is not understood or
	// is false.
	scan struct {
		*given

		whole string
		rest  string
		fault string
		facts []fact
		named []int

		digits int
		alone  bool
	}
	shown struct {
		*big.Rat

		digits int
	}
)

var (
	digitsShown = regexp.MustCompile(`^−?\d{1,3}(,\d{3})*(\.\d+)?`)
	inShares    = regexp.MustCompile(`(?i)%|％|\b(per ?cent|pct)\b`)
)

// Shares says whether a difference is told as a share of the first level, as what holds is. What is
// too little is told as the larger of the two that the rule asks.
func (whole *given) shares(found *fact) bool {
	return found.part != nil && (found.why == result.Holds || whole.asksShare(found))
}

// AsksShare says whether the percent of the rule asks more of a difference than its least.
func (whole *given) asksShare(found *fact) bool {
	least, percent := whole.Rule.Least, whole.Rule.Percent
	if least == nil || percent == nil {
		return percent != nil
	}

	asked := new(big.Rat).Mul(found.from, &percent.Rat)

	return asked.Cmp(new(big.Rat).Mul(&least.Rat, big.NewRat(100, 1))) >= 0
}

// Reads starts a text, or what a slip makes of it. No full stop follows another, but in a name.
func (whole *given) reads(facts []fact, text string) *scan {
	if whole.slip != nil {
		text = whole.slip(text)
	}

	read := &scan{given: whole, facts: facts, whole: text, rest: text, digits: noDigits}
	read.says(!strings.Contains(whole.stopped(text), ".."), "a full stop after another")

	return read
}

// Stopped gives a text where each name with full stops in a row, as "make all...", has none but the
// one at its end, which ends a sentence too.
func (whole *given) stopped(text string) string {
	names := make([]string, 0, len(whole.Things))
	for _, one := range slices.Concat(whole.Things, whole.Series) {
		names = append(names, one.Name, one.Said, one.Short)
	}

	slices.SortFunc(names, func(one, other string) int { return len(other) - len(one) })

	for _, name := range names {
		if strings.Contains(name, "..") {
			end := strings.Count(name[len(name)-1:], ".")
			text = strings.ReplaceAll(text, name, "name"+strings.Repeat(".", end))
		}
	}

	return text
}

func (value shown) half() *big.Rat {
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(value.digits)), nil)

	return new(big.Rat).SetFrac(big.NewInt(1), power.Mul(power, big.NewInt(2)))
}

// Is says whether a number, rounded to as many digits, is the value.
func (value shown) is(exact *big.Rat) bool {
	away := new(big.Rat).Sub(value.Rat, exact)

	return away.Abs(away).Cmp(value.half()) <= 0
}

// Change reads how large a difference is, and says whether it is told as a share: its unit is not
// read yet.
func (text *scan) change(place int) (value shown, isShare bool) {
	found := text.facts[place]
	value = text.number()
	text.says(found.why != result.TooLittle || text.isLess(&found, value), "not too little")

	switch {
	case inShares.MatchString(text.Unit):
		text.near(value, found.change)
	case text.takes("%"):
		isShare = true

		text.says(text.shares(&found), "a share, and it is told in the unit")
		text.says(found.part != nil && value.is(found.part), "another share")
		text.says(value.Cmp(big.NewRat(100, 1)) < 0, "a share from 100")
		text.says(!text.missed(found.change, value.Rat) == (found.why == result.Holds),
			"the other side of the rule")
	default:
		text.says(!text.shares(&found) || rounded(found.part, 0).Cmp(big.NewRat(100, 1)) >= 0,
			"the unit, and it is told as a share")
		text.near(value, found.change)
	}

	return value, isShare
}

// Claim reads a claim, which leaves a long unit out.
func (text *scan) claim(place int) {
	const longest = 6

	switch text.facts[place].why {
	case result.Holds:
		if utf8.RuneCountInString(text.Unit) > longest && !strings.HasSuffix(text.rest, "%") {
			text.rest += "\u00a0" + text.Unit
		}

		text.difference(place)
	case result.Mixed, result.TooLittle:
		text.wants(notClear)
	case result.OneRun, result.Missing:
		text.wants("")
	default:
	}

	text.ends()
}

func (text *scan) difference(place int) {
	text.wants(text.facts[place].sign())

	switch value, isShare := text.change(place); {
	case isShare:
	case inShares.MatchString(text.Unit):
		text.points(value)
	default:
		text.says(text.takes("\u00a0"+text.Unit) || text.takes(" "+text.Unit), "no unit")
	}
}

func (text *scan) ends() {
	text.says(text.rest == "", "there is more")
}

// IsLess says whether a difference, as it is said, is less than the rule asks too: a percent of the
// first level, in as many decimals.
func (text *scan) isLess(found *fact, said shown) bool {
	from := rounded(found.from, said.digits)
	if from.Sign() == 0 || !inShares.MatchString(text.Unit) && strings.HasPrefix(text.rest, "%") {
		return true
	}

	part := new(big.Rat).Quo(said.Rat, from)

	return found.way == 0 || text.missed(said.Rat, part.Mul(part, big.NewRat(100, 1)))
}

// Matches wants the numbers of a text to have as many decimals as those of the sentence beside it.
func (text *scan) matches(sentence *scan) {
	text.says(text.digits == noDigits || sentence.digits == noDigits ||
		text.digits == sentence.digits, "%d decimals, and the sentence has %d",
		text.digits, sentence.digits)
}

// Near takes a difference of two rounded levels, which is one step away at the most.
func (text *scan) near(value shown, exact *big.Rat) {
	away, step := new(big.Rat).Sub(value.Rat, exact), value.half()

	text.says(away.Abs(away).Cmp(step.Add(step, step)) <= 0, "another difference")
}

func (text *scan) number() shown {
	found := digitsShown.FindString(text.rest)
	if found == "" {
		text.says(false, "no number")

		return shown{Rat: new(big.Rat)}
	}

	text.rest = text.rest[len(found):]
	value, _ := new(big.Rat).SetString(strings.NewReplacer(",", "", "−", "-").Replace(found))

	digits := 0
	if point := strings.Index(found, "."); point >= 0 {
		digits = len(found) - point - 1
	}

	return shown{Rat: value, digits: digits}
}

// Points reads the unit of a difference of two shares, by its number: one point, and more points.
func (text *scan) points(value shown) {
	unit := pointsOf(strings.TrimPrefix(value.FloatString(value.digits), "-"))
	text.says(text.takes("\u00a0"+unit) || text.takes(" "+unit), "no %s", unit)
	text.says(!strings.HasPrefix(text.rest, "s"), "one %s", text.rest)
}

//nolint:revive // What is wanted is the first thing said of a text, as in each check.
func (text *scan) says(isTrue bool, form string, values ...any) {
	if !isTrue && text.fault == "" {
		text.fault = fmt.Sprintf(form, values...) +
			fmt.Sprintf(" at %q of %q", text.rest, text.whole)
	}
}

func (text *scan) short(place int) {
	switch why := text.facts[place].why; why {
	case result.Holds, result.TooLittle:
		text.difference(place)
	case result.Mixed:
		text.wants("not clear")
	case result.OneRun, result.Missing:
		text.wants(string(why))
	default:
	}

	text.ends()
}

// Stops reads the end of a sentence, and what follows it: its last word may have the full stop
// already, as "Inc.", and then there is no other.
func (text *scan) stops(next string) {
	if !strings.HasSuffix(strings.TrimSuffix(text.whole, text.rest), ".") {
		text.wants(".")
	}

	text.wants(next)
}

func (text *scan) takes(part string) bool {
	rest, takes := strings.CutPrefix(text.rest, part)
	text.rest = rest

	return takes && part != ""
}

func (text *scan) wants(part string) {
	text.says(part == "" || text.takes(part), "no %q", part)
}

// PointsOf says what a number of points is called: "1" is one, and "1.0" is more.
func pointsOf(claim string) string {
	if number, _, _ := strings.Cut(claim, " "); number == "1" {
		return "point"
	}

	return "points"
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Test names and fixtures are the specification.
package results

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

type (
	// Scan reads a text from the left, and keeps the first thing in it that is not understood or
	// is false.
	scan struct {
		*given

		whole string
		rest  string
		fault string
		facts []fact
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
	least, percent := whole.Rule.Least, whole.Rule.Percent
	if found.part == nil || found.why == result.Holds || percent == nil || least == nil {
		return found.part != nil && (found.why == result.Holds || percent != nil)
	}

	asked := new(big.Rat).Mul(found.from, &percent.Rat)

	return asked.Cmp(new(big.Rat).Mul(&least.Rat, big.NewRat(100, 1))) >= 0
}

func (whole *given) reads(facts []fact, text string) *scan {
	return &scan{given: whole, facts: facts, whole: text, rest: text}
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
		text.wants("Not clear")
	case result.OneRun, result.Missing:
		text.wants("")
	default:
	}

	text.ends()
}

func (text *scan) difference(place int) {
	found := text.facts[place]
	text.wants(found.sign())

	value := text.number()
	text.says(found.why != result.TooLittle || text.isLess(&found, value), "not too little")

	switch {
	case inShares.MatchString(text.Unit):
		text.points()
		text.near(value, found.change)
	case text.takes("%"):
		text.says(text.shares(&found), "a share, and it is told in the unit")
		text.says(found.part != nil && value.is(found.part), "another share")
		text.says(value.Cmp(big.NewRat(100, 1)) < 0, "a share from 100")
		text.says(!text.missed(found.change, value.Rat) == (found.why == result.Holds),
			"the other side of the rule")
	default:
		text.says(!text.shares(&found) || rounded(found.part, 0).Cmp(big.NewRat(100, 1)) >= 0,
			"the unit, and it is told as a share")
		text.says(text.takes("\u00a0"+text.Unit) || text.takes(" "+text.Unit), "no unit")
		text.near(value, found.change)
	}
}

func (text *scan) ends() {
	text.says(text.rest == "", "there is more")
}

// IsLess says whether a difference, as it is said, is less than the rule asks too.
func (text *scan) isLess(found *fact, said shown) bool {
	if found.part == nil || !inShares.MatchString(text.Unit) && strings.HasPrefix(text.rest, "%") {
		return true
	}

	part := new(big.Rat).Quo(said.Rat, found.from)

	return found.way == 0 || text.missed(said.Rat, part.Mul(part, big.NewRat(100, 1)))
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

func (text *scan) points() {
	text.says(text.takes("\u00a0points") || text.takes(" points"), "no points")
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

func (text *scan) takes(part string) bool {
	rest, takes := strings.CutPrefix(text.rest, part)
	text.rest = rest

	return takes && part != ""
}

func (text *scan) wants(part string) {
	text.says(part == "" || text.takes(part), "no %q", part)
}

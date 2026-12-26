// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The words of a verdict stay in one place.
package result

import (
	"math/big"
	"strings"
	"unicode/utf8"
)

const (
	longUnit = 6
	noBreak  = "\u00a0"
	notClear = "Not clear"
	onePoint = "point"
	points   = "points"
)

// Say writes the claim of a verdict, and how a table says it.
func (reading *Reading) say(verdict *Verdict) {
	switch verdict.Why {
	case Holds:
		reading.sayHeld(verdict)
	case Mixed:
		verdict.Claim, verdict.Short = notClear, "not clear"
	case TooLittle:
		verdict.Claim, verdict.Short = notClear, verdict.Sign+reading.miss(verdict)
	case OneRun, Missing:
		verdict.Short = string(verdict.Why)
	default:
	}
}

// SayHeld writes a difference that holds. A unit too long for a cover leaves its claim.
func (reading *Reading) sayHeld(verdict *Verdict) {
	change, digits, share := reading.figure(verdict)
	number := verdict.Sign + written(change, digits)
	unit := reading.Result.apart(number)

	switch {
	case share:
		verdict.Claim, verdict.Short = number+percent, number+percent
	case utf8.RuneCountInString(unit) > longUnit:
		verdict.Claim, verdict.Short, verdict.left = number, number+" "+unit, unit
	default:
		verdict.Claim, verdict.Short = number+" "+unit, number+noBreak+unit
	}
}

// Miss says how far a difference went that does not reach what the rule asks.
func (reading *Reading) miss(verdict *Verdict) string {
	change, digits, share := reading.figure(verdict)
	if share {
		return written(change, digits) + percent
	}

	return reading.pointed(written(change, digits))
}

// Pointed gives a difference with its unit.
func (reading *Reading) pointed(text string) string {
	return text + noBreak + reading.Result.apart(text)
}

// Apart gives the unit of a difference: two shares are points apart, or one point.
func (result *Result) apart(number string) string {
	switch {
	case result.Unit != percent:
		return result.Unit
	case strings.TrimLeft(number, plus+minus) == "1":
		return onePoint
	default:
		return points
	}
}

// Amount gives a value with its unit.
func (reading *Reading) amount(text string) string {
	if reading.Result.Unit == percent {
		return text + percent
	}

	return text + noBreak + reading.Result.Unit
}

func (reading *Reading) written(group *Group) string {
	return signed(group.Level, reading.digits)
}

// Shortest gives the fewest digits by which a number is neither none, nor on the other side of what
// the rule asks.
func shortest(number, asked *big.Rat) int {
	digits := 0

	for {
		short := rounded(number, digits)
		hidden := short.Sign() == 0 && number.Sign() != 0

		if !hidden && under(number, asked) == under(short, asked) {
			return digits
		}

		digits++
	}
}

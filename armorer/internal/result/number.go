// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The arithmetic stays in one place.
package result

import (
	"math/big"
	"slices"
	"strings"
)

const (
	minus     = "−"
	thousands = 3
)

// Alike says whether two numbers are written the same with so many digits.
func alike(one, other *big.Rat, digits int) bool {
	return one != nil && rounded(one, digits).Cmp(rounded(other, digits)) == 0
}

// Apart says whether no run of one stands within those of the other.
func apart(first, second []*big.Rat) bool {
	return slices.MaxFunc(first, (*big.Rat).Cmp).Cmp(slices.MinFunc(second, (*big.Rat).Cmp)) < 0 ||
		slices.MaxFunc(second, (*big.Rat).Cmp).Cmp(slices.MinFunc(first, (*big.Rat).Cmp)) < 0
}

// Between gives the way from the first to the second.
func between(first, second *big.Rat) *big.Rat {
	return new(big.Rat).Sub(second, first)
}

func exact(numbers []*Number) []*big.Rat {
	runs := make([]*big.Rat, 0, len(numbers))
	for _, number := range numbers {
		if number.measured() {
			runs = append(runs, &number.Rat)
		}
	}

	return runs
}

// InFull writes a number of the rule with all its decimals.
func inFull(number *big.Rat) string {
	return written(number, places(number))
}

// Level gives the one value that stands for the runs.
func level(statistic string, runs []*big.Rat) *big.Rat {
	if statistic == mean {
		sum := new(big.Rat)
		for _, run := range runs {
			sum.Add(sum, run)
		}

		return sum.Quo(sum, big.NewRat(int64(len(runs)), 1))
	}

	ordered := sorted(runs)
	middle := ordered[len(ordered)/2]

	if len(ordered)%2 == 1 {
		return middle
	}

	sum := new(big.Rat).Add(ordered[len(ordered)/2-1], middle)

	return sum.Quo(sum, big.NewRat(2, 1))
}

// PartOf gives a change as a share of where it starts, in per cent.
func partOf(change, from *big.Rat) *big.Rat {
	part := new(big.Rat).Quo(change, from)

	return part.Mul(part, big.NewRat(hundred, 1))
}

// Places gives how many decimals a number has.
func places(number *big.Rat) int {
	digits, _ := number.FloatPrec()

	return digits
}

func rounded(number *big.Rat, digits int) *big.Rat {
	short, _ := new(big.Rat).SetString(number.FloatString(digits))

	return short
}

func signOf(number *big.Rat) string {
	switch number.Sign() {
	case 1:
		return plus
	case -1:
		return minus
	default:
		return ""
	}
}

func signed(number *big.Rat, digits int) string {
	if rounded(number, digits).Sign() < 0 {
		return minus + written(number, digits)
	}

	return written(number, digits)
}

func size(number *big.Rat) *big.Rat {
	return new(big.Rat).Abs(number)
}

func sorted(runs []*big.Rat) []*big.Rat {
	return slices.SortedStableFunc(slices.Values(runs), (*big.Rat).Cmp)
}

// Under says whether a number does not reach what is asked, where both are there.
func under(number, asked *big.Rat) bool {
	return number != nil && asked != nil && number.Cmp(asked) < 0
}

// Written gives the size of a number with its thousands parted.
func written(number *big.Rat, digits int) string {
	whole, part, _ := strings.Cut(size(number).FloatString(digits), ".")
	grouped := whole

	for place := len(whole) - thousands; place > 0; place -= thousands {
		grouped = grouped[:place] + "," + grouped[place:]
	}

	if part == "" {
		return grouped
	}

	return grouped + "." + part
}

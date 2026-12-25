// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"math/big"
	"slices"
)

// ErrMost refuses a claim that the values do not keep.
var ErrMost = errors.New("result: a first series that does not change most")

// Claimed gives the two ends of each series that a trend claims, one after the other. A trend that
// claims nothing has none.
func (result *Result) claimed() []Group {
	if result.Claims == nil {
		return nil
	}

	groups := make([]Group, 0, bothEnds*len(result.Claims.Series))

	for _, name := range result.Claims.Series {
		first, last := result.ended(name)
		groups = append(groups, first, last)
	}

	return groups
}

// CheckLargest wants the first series claimed to change more than every other, in the unit and as a
// share, where the result says that it changes most.
func (result *Result) checkLargest(verdicts []Verdict) error {
	if result.Claims == nil || !result.Claims.Most {
		return nil
	}

	most := &verdicts[0]

	for index := range result.Series {
		name := result.Series[index].Name
		if name == result.Claims.Series[0] {
			continue
		}

		first, last := result.ended(name)
		other := result.compare(&first, &last)

		if reaches(other.change, most.change) || reaches(other.part, most.part) {
			return refuse(
				ErrMost,
				mostClaimed,
				itsTrue,
				leaveItOut+", or claim first the series that changes most, if one does both in "+
					"the unit and in percent: "+name+" changes as much as "+result.Claims.Series[0],
			)
		}
	}

	return nil
}

// Ended gives the values of a series at its two ends: a mark with no value is passed over, and what
// stands between the ends is left out.
func (result *Result) ended(name string) (first, last Group) {
	series := result.all()
	place := slices.IndexFunc(series, func(one placed) bool { return one.Name == name })
	runs := exact(series[place].Runs)
	ends := int(result.Claims.Ends.Num().Int64())

	return result.group(series[place].Thing, runs[:ends]),
		result.group(series[place].Thing, runs[len(runs)-ends:])
}

// Reaches says whether one share or change is as large as another, when both are there: from a
// level that is none there is no share.
func reaches(one, other *big.Rat) bool {
	return one != nil && other != nil && one.Cmp(other) >= 0
}

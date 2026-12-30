// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Checks stay linear.
package result

import "slices"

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

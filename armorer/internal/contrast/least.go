// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The table and its rules stay in one place, as their source writes them.
package contrast

import (
	"fmt"
	"math"
)

const (
	bodyGain   = 15
	bodyLeast  = 75
	largeMost  = 90
	largeOver  = 36
	spotLeast  = 30
	spotLoss   = 20
	weightStep = 100
)

// Use is what a token draws, which says how much contrast it needs.
type Use string

// The uses. Body is a block of more than two lines, Text any other text that is content, Spot
// text that is no content, as a placeholder or a disabled label. Dim is no text and does not
// answer, as the edge of a disabled control, and Nontext is all the rest.
const (
	Body    Use = "body"
	Dim     Use = "dim"
	Nontext Use = "nontext"
	Spot    Use = "spot"
	Text    Use = "text"
)

type tableRow struct {
	size  int
	least [9]float64
}

func (use Use) isText() bool {
	return use != Nontext && use != Dim
}

// limits gives the least and the most contrast of a rule: of the file for what is no text, and
// by the level Gold of ARC for a text. Between two sizes of the table it takes the smaller one,
// which asks more.
func (rule *Rule) limits(pairs *Pairs) (least, most float64, err error) {
	most = math.Inf(1)

	if rule.Use == Nontext {
		return pairs.Nontext, most, nil
	}

	if rule.Use == Dim {
		return pairs.Dim.Least, pairs.Dim.Most, nil
	}

	least = inTable(rule.Size, rule.Weight)
	if least == 0 {
		return 0, 0, fmt.Errorf(
			"%w: %q, %d px at weight %d", ErrText, rule.Token, rule.Size, rule.Weight,
		)
	}

	if rule.Use == Body && least < bodyLeast {
		least = max(bodyLeast, least+bodyGain)
	}

	if rule.Use == Spot {
		least = max(spotLeast, least-spotLoss)
	}

	if rule.Size > largeOver {
		most = largeMost
	}

	return least, most, nil
}

func inTable(size, weight int) float64 {
	var found float64

	for _, row := range table() {
		for column, least := range row.least {
			if row.size <= size && weight == (column+1)*weightStep {
				found = least
			}
		}
	}

	return found
}

// table gives the least contrast of a text by its size, in CSS pixels, and by its weight, from
// 100 to 900, and 0 where no contrast is enough. It is ARC's table by font size of 22 May 2022,
// from 16 pixels up, read on 24 December 2026:
// https://readtech.org/ARC/tests/visual-readability-contrast/
func table() []tableRow {
	return []tableRow{
		{16, [...]float64{0, 0, 0, 90, 75, 70, 60, 60, 0}},
		{18, [...]float64{0, 0, 100, 75, 70, 60, 55, 55, 55}},
		{21, [...]float64{0, 0, 90, 70, 60, 55, 50, 50, 50}},
		{24, [...]float64{0, 0, 75, 60, 55, 50, 45, 45, 45}},
		{28, [...]float64{0, 100, 70, 55, 50, 45, 43, 43, 43}},
		{32, [...]float64{0, 90, 65, 50, 45, 43, 40, 40, 40}},
		{36, [...]float64{0, 75, 60, 45, 43, 40, 38, 38, 38}},
		{48, [...]float64{90, 60, 55, 43, 40, 38, 35, 35, 35}},
		{60, [...]float64{75, 55, 50, 40, 38, 35, 33, 33, 33}},
		{72, [...]float64{60, 50, 45, 38, 35, 33, 30, 30, 30}},
		{96, [...]float64{50, 45, 40, 35, 33, 30, 25, 25, 25}},
	}
}

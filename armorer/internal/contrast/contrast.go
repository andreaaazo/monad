// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package contrast measures the lightness contrast (Lc) of a color on its ground. It gives the
// pairs that a file names, each with the contrast its use asks, and the gaps that another file
// asks between tokens. The formula is written from its published document alone, read on 23
// December 2026:
// https://github.com/Myndex/SAPC-APCA/blob/40da6ee29cbe/documentation/APCA-W3-LaTeX.md
//
//nolint:maintidx // The formula stays in one place, as its source writes it.
package contrast

import (
	"math"

	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	blackPower       = 1.414
	blackThreshold   = 0.022
	blueShare        = 0.0721750
	darkGroundPower  = 0.65
	darkTextPower    = 0.57
	greenShare       = 0.7151522
	hundred          = 100
	largestByte      = 255
	leastDifference  = 0.1
	lightGroundPower = 0.56
	lightTextPower   = 0.62
	offset           = 0.027
	redShare         = 0.2126729
	scale            = 1.14
	screenPower      = 2.4
)

// Lc gives the lightness contrast of a text or a shape on its ground, from the bytes a screen
// of sRGB shows, and does not round it. It is above 0 for dark on light, below 0 for light on
// dark, and 0 when the two are too near. The order of the two counts.
func Lc(shape, ground oklch.RGB) float64 {
	over, under := luminance(shape), luminance(ground)

	difference := math.Pow(under, lightGroundPower) - math.Pow(over, darkTextPower)
	if over > under {
		difference = math.Pow(under, darkGroundPower) - math.Pow(over, lightTextPower)
	}

	difference *= scale
	if math.Abs(difference) < leastDifference {
		return 0
	}

	return (difference - math.Copysign(offset, difference)) * hundred
}

func luminance(color oklch.RGB) float64 {
	var sum float64

	for index, share := range [...]float64{redShare, greenShare, blueShare} {
		sum += share * math.Pow(float64(color[index])/largestByte, screenPower)
	}

	if sum < blackThreshold {
		sum += math.Pow(blackThreshold-sum, blackPower)
	}

	return sum
}

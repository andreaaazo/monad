// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package oklch tells which colors of OKLCH sRGB can show, and gives them in sRGB. It
// converts them as the sample code of CSS Color 4 does, in its Candidate Recommendation Draft
// of 17 December 2026.
//
//nolint:maintidx // The conversion stays in one place, as the standard writes it.
package oklch

import (
	"fmt"
	"math"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	encodedOffset  = 0.055
	encodedPower   = 1 / 2.4
	encodedScale   = 1.055
	gamutTolerance = 1e-9
	halfTurn       = 180
	largestByte    = 255
	linearLimit    = 0.0031308
	linearSlope    = 12.92
)

// RGB is a color of sRGB, one byte for each channel: red, green, blue.
type RGB [3]uint8

type (
	matrix [3]vector
	vector [3]float64
)

// InSRGB tells whether sRGB holds the color, with a tolerance of 1e-9 on each linear channel.
func InSRGB(color dtcg.Color) bool {
	for _, channel := range linearSRGB(color) {
		if !(channel >= -gamutTolerance && channel <= 1+gamutTolerance) {
			return false
		}
	}

	return true
}

// ToRGB gives the color as a screen of sRGB shows it, each channel rounded once to a byte. It
// tells false for a color that sRGB does not hold, and never brings it back inside.
func ToRGB(color dtcg.Color) (RGB, bool) {
	var shown RGB

	if !InSRGB(color) {
		return shown, false
	}

	for index, channel := range linearSRGB(color) {
		shown[index] = uint8(math.Round(encode(channel) * largestByte))
	}

	return shown, true
}

// Hex gives the color as "#" and two capital digits for each channel.
func (shown RGB) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", shown[0], shown[1], shown[2])
}

func (rows matrix) times(column vector) vector {
	var product vector

	for index, row := range rows {
		product[index] = row[0]*column[0] + row[1]*column[1] + row[2]*column[2]
	}

	return product
}

func encode(channel float64) float64 {
	if channel <= linearLimit {
		return linearSlope * channel
	}

	return encodedScale*math.Pow(channel, encodedPower) - encodedOffset
}

func linearSRGB(color dtcg.Color) vector {
	sine, cosine := math.Sincos(color.Hue * math.Pi / halfTurn)
	cones := oklabToLMS().times(vector{
		color.Lightness, color.Chroma * cosine, color.Chroma * sine,
	})

	for index, root := range cones {
		cones[index] = root * root * root
	}

	return xyzToLinearSRGB().times(lmsToXYZ().times(cones))
}

func lmsToXYZ() matrix {
	return matrix{
		{1.2268798758459243, -0.5578149944602171, 0.2813910456659647},
		{-0.0405757452148008, 1.1122868032803170, -0.0717110580655164},
		{-0.0763729366746601, -0.4214933324022432, 1.5869240198367816},
	}
}

func oklabToLMS() matrix {
	return matrix{
		{1, 0.3963377773761749, 0.2158037573099136},
		{1, -0.1055613458156586, -0.0638541728258133},
		{1, -0.0894841775298119, -1.2914855480194092},
	}
}

func xyzToLinearSRGB() matrix {
	return matrix{
		{12831.0 / 3959, -329.0 / 214, -1974.0 / 3959},
		{-851781.0 / 878810, 1648619.0 / 878810, 36519.0 / 878810},
		{705.0 / 12673, -2585.0 / 12673, 705.0 / 667},
	}
}

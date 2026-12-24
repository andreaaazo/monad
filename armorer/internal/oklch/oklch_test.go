// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package oklch

import (
	"math"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const allowedError = 1e-12

func TestLinearSRGBGivesTheValuesOfTheStandard(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name  string
		color dtcg.Color
		want  vector
	}{
		{
			name:  "vivid violet",
			color: dtcg.Color{Lightness: 0.709587963, Chroma: 0.176901996, Hue: 298.81},
			want:  vector{0.4419316482282616, 0.231531736244801, 0.9999999937406294},
		},
		{
			name:  "muted blue",
			color: dtcg.Color{Lightness: 0.619587963, Chroma: 0.072021312, Hue: 273.81},
			want:  vector{0.18810154511022067, 0.22766061373793559, 0.44469806786318966},
		},
		{
			name:  "copper",
			color: dtcg.Color{Lightness: 0.664587963, Chroma: 0.094639557, Hue: 58.81},
			want:  vector{0.5205686125902053, 0.2344356365217423, 0.09450633890831542},
		},
		{
			name:  "near black",
			color: dtcg.Color{Lightness: 0.1015, Chroma: 0.0087, Hue: 273.81},
			want:  vector{0.0008799133716304034, 0.001017941820151147, 0.0016911929429956395},
		},
		{
			name:  "near white",
			color: dtcg.Color{Lightness: 0.9934, Chroma: 0.00448, Hue: 314.81},
			want:  vector{0.9910589985604261, 0.9733215943958798, 0.9999922930850205},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := linearSRGB(testCase.color)
			for index, channel := range got {
				if math.Abs(channel-testCase.want[index]) > allowedError {
					t.Errorf("got %v, want %v", got, testCase.want)
				}
			}
		})
	}
}

func TestInSRGBAtTheEdgeOfTheGamut(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name  string
		color dtcg.Color
		want  bool
	}{
		{name: "black", color: dtcg.Color{}, want: true},
		{name: "white", color: dtcg.Color{Lightness: 1}, want: true},
		{
			name:  "blue just below 1",
			color: dtcg.Color{Lightness: 0.709587963, Chroma: 0.176901996, Hue: 298.81},
			want:  true,
		},
		{
			name:  "blue 9.93e-10 above 1",
			color: dtcg.Color{Lightness: 0.709587963, Chroma: 0.1769019976, Hue: 298.81},
			want:  true,
		},
		{
			name:  "blue 1.45e-9 above 1",
			color: dtcg.Color{Lightness: 0.709587963, Chroma: 0.1769019977, Hue: 298.81},
			want:  false,
		},
		{
			name:  "red 9.44e-10 below 0",
			color: dtcg.Color{Lightness: 0.5, Chroma: 0.1376985854, Hue: 150},
			want:  true,
		},
		{
			name:  "red 1.03e-9 below 0",
			color: dtcg.Color{Lightness: 0.5, Chroma: 0.1376985855, Hue: 150},
			want:  false,
		},
		{name: "not a number", color: dtcg.Color{Lightness: math.NaN()}, want: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := InSRGB(testCase.color); got != testCase.want {
				t.Errorf("InSRGB(%+v) = %t, want %t", testCase.color, got, testCase.want)
			}
		})
	}
}

func TestToRGBRoundsEachChannelOnce(t *testing.T) {
	t.Parallel()

	for want, color := range map[RGB]dtcg.Color{
		{0xB1, 0x84, 0xFF}: {Lightness: 0.709587963, Chroma: 0.176901996, Hue: 298.81},
		{0x78, 0x83, 0xB2}: {Lightness: 0.619587963, Chroma: 0.072021312, Hue: 273.81},
		{0xBF, 0x85, 0x57}: {Lightness: 0.664587963, Chroma: 0.094639557, Hue: 58.81},
		{0x03, 0x03, 0x06}: {Lightness: 0.1015, Chroma: 0.0087, Hue: 273.81},
		{0xFE, 0xFC, 0xFF}: {Lightness: 0.9934, Chroma: 0.00448, Hue: 314.81},
		{0xB2, 0xB0, 0xB6}: {Lightness: 0.76, Chroma: 0.0102, Hue: 304.08},
		{0x14, 0x14, 0x14}: {Lightness: 0.189},
		{0x16, 0x16, 0x16}: {Lightness: 0.198},
	} {
		if got, inside := ToRGB(color); got != want || !inside {
			t.Errorf("%+v is %v, %v; want %v", color, got, inside, want)
		}
	}
}

func TestToRGBNeverClips(t *testing.T) {
	t.Parallel()

	for name, color := range map[string]dtcg.Color{
		"far outside":            {Lightness: 0.7, Chroma: 0.4, Hue: 150},
		"blue just above 1":      {Lightness: 0.709587963, Chroma: 0.1769019977, Hue: 298.81},
		"lightness not a number": {Lightness: math.NaN()},
	} {
		if got, inside := ToRGB(color); inside || got != (RGB{}) {
			t.Errorf("%s gives %v, %v", name, got, inside)
		}
	}
}

func TestHexWritesTwoCapitalDigitsForEachChannel(t *testing.T) {
	t.Parallel()

	for want, color := range map[string]RGB{
		"#000000": {}, "#030306": {3, 3, 6}, "#B184FF": {177, 132, 255}, "#FFFFFF": {255, 255, 255},
	} {
		if got := color.Hex(); got != want {
			t.Errorf("%v is %s, want %s", color, got, want)
		}
	}
}

func TestEncodeGivesTheValuesOfTheStandard(t *testing.T) {
	t.Parallel()

	for channel, want := range map[float64]float64{
		0.0031: 0.040052, 0.0032: 0.04132335862709915, 0.5: 0.7353569830524495,
	} {
		if got := encode(channel); math.Abs(got-want) > allowedError {
			t.Errorf("%v gives %v, want %v", channel, got, want)
		}
	}
}

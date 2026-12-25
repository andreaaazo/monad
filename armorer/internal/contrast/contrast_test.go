// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package contrast

import (
	"math"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

func TestLcGivesTheValuesOfTheCards(t *testing.T) {
	t.Parallel()

	black, white := oklch.RGB{}, oklch.RGB{0xFF, 0xFF, 0xFF}

	for name, card := range map[string]struct {
		shape            oklch.RGB
		onBlack, onWhite float64
	}{
		"primary":   {shape: oklch.RGB{0xB1, 0x84, 0xFF}, onBlack: -48.8, onWhite: 53},
		"secondary": {shape: oklch.RGB{0x78, 0x83, 0xB2}, onBlack: -37.2, onWhite: 64.5},
		"accent":    {shape: oklch.RGB{0xBF, 0x85, 0x57}, onBlack: -43.5, onWhite: 58.2},
		"void":      {shape: oklch.RGB{0x03, 0x03, 0x06}, onBlack: 0, onWhite: 106},
		"paper":     {shape: oklch.RGB{0xFE, 0xFC, 0xFF}, onBlack: -106.3, onWhite: 0},
	} {
		for ground, want := range map[oklch.RGB]float64{black: card.onBlack, white: card.onWhite} {
			if got := math.Round(Lc(card.shape, ground)*10) / 10; got != want {
				t.Errorf("%s on %v is %v, want %v", name, ground, got, want)
			}
		}
	}
}

func TestLcIsZeroUnderTheLimitOfTheSource(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		shape, ground uint8
		want          float64
	}{
		{shape: 0x9C, ground: 0xAE, want: 7.3},
		{shape: 0xC7, ground: 0xD8, want: 0},
		{shape: 0x4A, ground: 0x2E, want: -7.3},
		{shape: 0x42, ground: 0x1E, want: 0},
	} {
		shape := oklch.RGB{example.shape, example.shape, example.shape}
		ground := oklch.RGB{example.ground, example.ground, example.ground}

		if got := math.Round(Lc(shape, ground)*10) / 10; got != example.want {
			t.Errorf("%v on %v is %v, want %v", shape, ground, got, example.want)
		}
	}
}

func TestLcComparesTheLuminanceAndNotOneChannel(t *testing.T) {
	t.Parallel()

	for _, pair := range []struct {
		name          string
		shape, ground oklch.RGB
		want          float64
	}{
		{name: "red on black", shape: oklch.RGB{0xFF}, want: -37.5},
		{name: "green on red", shape: oklch.RGB{0, 0xFF}, ground: oklch.RGB{0xFF}, want: -48.2},
	} {
		if got := math.Round(Lc(pair.shape, pair.ground)*10) / 10; got != pair.want {
			t.Errorf("%s is %v, want %v", pair.name, got, pair.want)
		}
	}
}

func TestLcIsNotRounded(t *testing.T) {
	t.Parallel()

	const want = 44.991

	got := Lc(oklch.RGB{0x0E, 0x0E, 0x0E}, oklch.RGB{0x91, 0x91, 0x91})
	if math.Round(got*1000)/1000 != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

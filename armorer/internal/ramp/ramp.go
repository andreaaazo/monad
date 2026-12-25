// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package ramp gives the color of each step between two colors in OKLCH, by a rule kept as
// data, and a token for each step that others name. Hue runs straight from one end to the
// other. Chroma runs straight up to a peak, then straight down. The same rule and ends give
// the same steps on every processor. A palette is several ramps between the same two ends: it
// gives a token for each step its rule lists too, and each family keeps one hue.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package ramp

import (
	"fmt"
	"math"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	maxRound    = 0.1
	minRound    = 1e-9
	stepsPerOne = 100
)

// Ramp is a rule joined to the colors of its two ends.
type Ramp struct {
	start dtcg.Color
	end   dtcg.Color
	peak  Peak
	round Round
}

type point struct {
	at    float64
	value float64
}

// New joins a rule to the colors of its dark and light ends, and refuses one that does not fit
// them.
func New(rule *Rule, start, end dtcg.Color) (*Ramp, error) {
	if !isPartOfOne(rule.Round.Chroma) || !isPartOfOne(rule.Round.Hue) {
		return nil, refuse(ErrRound, rule.Round)
	}

	if rule.Peak.Chroma <= max(start.Chroma, end.Chroma) ||
		rule.Peak.Lightness <= start.Lightness || rule.Peak.Lightness >= end.Lightness {
		return nil, refuse(ErrPeak, rule.Peak)
	}

	return &Ramp{start: start, end: end, peak: rule.Peak, round: rule.Round}, nil
}

// At gives the color of a step, which is its lightness in hundredths.
func (ramp *Ramp) At(step int) (dtcg.Color, error) {
	lightness := float64(step) / stepsPerOne
	if lightness < ramp.start.Lightness || lightness > ramp.end.Lightness {
		return dtcg.Color{}, refuse(ErrStep, step)
	}

	color := dtcg.Color{
		Lightness: lightness,
		Chroma:    roundTo(ramp.round.Chroma, ramp.chroma(lightness)),
		Hue:       roundTo(ramp.round.Hue, ramp.hue(lightness)),
	}
	if !oklch.InSRGB(color) {
		return dtcg.Color{}, refuse(ErrGamut, step)
	}

	return color, nil
}

func (ramp *Ramp) chroma(lightness float64) float64 {
	peak := point{at: ramp.peak.Lightness, value: ramp.peak.Chroma}
	if lightness <= peak.at {
		return between(lightness, point{at: ramp.start.Lightness, value: ramp.start.Chroma}, peak)
	}

	return between(lightness, peak, point{at: ramp.end.Lightness, value: ramp.end.Chroma})
}

func (ramp *Ramp) hue(lightness float64) float64 {
	return between(
		lightness,
		point{at: ramp.start.Lightness, value: ramp.start.Hue},
		point{at: ramp.end.Lightness, value: ramp.end.Hue},
	)
}

func between(at float64, start, end point) float64 {
	share := (at - start.at) / (end.at - start.at)

	return math.FMA(end.value-start.value, share, start.value)
}

func isPartOfOne(multiple float64) bool {
	return multiple >= minRound && multiple <= maxRound && 1/math.Round(1/multiple) == multiple
}

func refuse(refusal error, detail any) error {
	return fmt.Errorf("%w: %+v", refusal, detail)
}

func roundTo(multiple, value float64) float64 {
	parts := math.Round(1 / multiple)

	return math.Round(value*parts) / parts
}

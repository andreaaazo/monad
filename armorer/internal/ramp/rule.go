// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package ramp

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
)

const fullTurn = 360

// The refusals of a rule, of its ends and of a step.
var (
	ErrDescription = errors.New("ramp: family without a description")
	ErrEmpty       = errors.New("ramp: palette without a family or without a step")
	ErrEnd         = errors.New("ramp: end that is not one token with a color of its own")
	ErrGamut       = errors.New("ramp: step outside sRGB")
	ErrHue         = errors.New("ramp: hue that is missing, outside a turn, or named as another")
	ErrName        = errors.New("ramp: step not named by its lightness in hundredths")
	ErrNoStep      = errors.New("ramp: no token names a step")
	ErrPath        = errors.New("ramp: rule without a path")
	ErrPeak        = errors.New("ramp: peak not between the two ends, or not more vivid than both")
	ErrRound       = errors.New("ramp: round to no whole part of 1 from a billionth to a tenth")
	ErrStep        = errors.New("ramp: step not between the two ends")
)

// Family is one hue of a palette. The whole degrees of its Hue name its steps, and its
// Description ends the one of each.
type Family struct {
	Description string  `json:"description"`
	Hue         float64 `json:"hue"`
	Peak        Peak    `json:"peak"`
}

// Palette is the content of a rule file of several ramps, one for each family. They share the
// Steps, beside those that a token names, and the lightness and the chroma of the two ends; the
// hue of a family never changes.
type Palette struct {
	Schema   string   `json:"$schema"`
	From     string   `json:"from"`
	Group    string   `json:"group"`
	To       string   `json:"to"`
	Families []Family `json:"families"`
	Steps    []int    `json:"steps"`
	Round    Round    `json:"round"`
}

// Peak is the point of a ramp with the most chroma.
type Peak struct {
	Chroma    float64 `json:"chroma"`
	Lightness float64 `json:"lightness"`
}

// Round is what the chroma and the hue of a step are whole multiples of.
type Round struct {
	Chroma float64 `json:"chroma"`
	Hue    float64 `json:"hue"`
}

// Rule is the content of a rule file. From and To are the paths of the tokens at the dark and
// at the light end. Group is the path of the group that holds the steps.
type Rule struct {
	Schema string `json:"$schema"`
	From   string `json:"from"`
	Group  string `json:"group"`
	To     string `json:"to"`
	Peak   Peak   `json:"peak"`
	Round  Round  `json:"round"`
}

// Read decodes a rule file. It refuses an unknown or repeated member, and a missing path.
func Read(content []byte) (*Rule, error) {
	rule := new(Rule)

	err := decode(content, rule)
	if err != nil {
		return nil, err
	}

	err = checkPaths(rule.From, rule.Group, rule.To)
	if err != nil {
		return nil, err
	}

	return rule, nil
}

// ReadPalette decodes the rule file of a palette. It refuses what Read refuses.
func ReadPalette(content []byte) (*Palette, error) {
	palette := new(Palette)

	err := decode(content, palette)
	if err != nil {
		return nil, err
	}

	err = checkPaths(palette.From, palette.Group, palette.To)
	if err != nil {
		return nil, err
	}

	return palette, nil
}

func (palette *Palette) groups() ([]string, error) {
	if len(palette.Families) == 0 || len(palette.Steps) == 0 {
		return nil, refuse(ErrEmpty, palette.Group)
	}

	groups := make([]string, 0, len(palette.Families))

	for _, family := range palette.Families {
		name := math.Round(family.Hue)
		group := palette.Group + "." + strconv.Itoa(int(name))

		if family.Hue <= 0 || name >= fullTurn || slices.Contains(groups, group) {
			return nil, refuse(ErrHue, family.Hue)
		}

		if family.Description == "" {
			return nil, refuse(ErrDescription, group)
		}

		groups = append(groups, group)
	}

	return groups, nil
}

func checkPaths(start, group, end string) error {
	switch "" {
	case start:
		return refuse(ErrPath, "from")
	case group:
		return refuse(ErrPath, "group")
	case end:
		return refuse(ErrPath, "to")
	default:
		return nil
	}
}

func decode(content []byte, rule any) error {
	err := json.Unmarshal(content, rule, json.RejectUnknownMembers(true))
	if err != nil {
		return fmt.Errorf("ramp: rule not readable: %w", err)
	}

	return nil
}

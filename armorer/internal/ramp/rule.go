// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package ramp

import (
	"encoding/json/v2"
	"errors"
	"fmt"
)

// The refusals of a rule, of its ends and of a step.
var (
	ErrDecimals = errors.New("ramp: decimals outside 1 to 9")
	ErrEnd      = errors.New("ramp: end that is not one token with a color of its own")
	ErrGamut    = errors.New("ramp: step outside sRGB")
	ErrName     = errors.New("ramp: step not named by its lightness in hundredths")
	ErrNoStep   = errors.New("ramp: no token names a step")
	ErrPath     = errors.New("ramp: rule without a path")
	ErrPeak     = errors.New("ramp: peak not between the two ends, or not more vivid than both")
	ErrStep     = errors.New("ramp: step not between the two ends")
)

// Peak is the point of a ramp with the most chroma.
type Peak struct {
	Chroma    float64 `json:"chroma"`
	Lightness float64 `json:"lightness"`
}

// Round is how many decimals a step keeps.
type Round struct {
	Chroma int `json:"chroma"`
	Hue    int `json:"hue"`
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

	err := json.Unmarshal(content, rule, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, fmt.Errorf("ramp: rule not readable: %w", err)
	}

	if rule.From == "" {
		return nil, refuse(ErrPath, "from")
	}

	if rule.Group == "" {
		return nil, refuse(ErrPath, "group")
	}

	if rule.To == "" {
		return nil, refuse(ErrPath, "to")
	}

	return rule, nil
}

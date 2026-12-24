// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package contrast

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	fewest       = 2
	gapTolerance = 1e-9
)

// The refusals of a file of constraints that a file of pairs does not have.
var (
	ErrFew   = errors.New("contrast: fewer than two tokens")
	ErrLeast = errors.New("contrast: no least gap above 0")
)

// Constraints is the content of a file of constraints: the tokens that stay apart, and those
// that grow fainter one after the other.
type Constraints struct {
	Schema   string     `json:"$schema"`
	Distinct []Distinct `json:"distinct"`
	Fainter  []Fainter  `json:"fainter"`
}

// Distinct names tokens of which any two differ by at least Least in OKLCH lightness.
type Distinct struct {
	Why    string   `json:"why"`
	Tokens []string `json:"tokens"`
	Least  float64  `json:"least"`
}

// Fainter names tokens from the strongest to the faintest. On the ground On, each has less
// contrast than the one before it, by at least Least.
type Fainter struct {
	On     string   `json:"on"`
	Why    string   `json:"why"`
	Tokens []string `json:"tokens"`
	Least  float64  `json:"least"`
}

// Gap is how far two tokens are, with the least their constraint asks. With a ground, On, Size
// is the contrast lost from the first to the second, below 0 when the second is the stronger.
// With none, it is their difference in OKLCH lightness.
type Gap struct {
	From  string
	To    string
	On    string
	Size  float64
	Least float64
}

// ReadConstraints decodes a file of constraints. It refuses an unknown or repeated member, and
// each absence that would let a gap pass, by its place in the file: of a list, of a ground, of
// a least gap, of a second token.
func ReadConstraints(content []byte) (*Constraints, error) {
	constraints := new(Constraints)

	err := json.Unmarshal(content, constraints, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, fmt.Errorf("contrast: constraints not readable: %w", err)
	}

	err = constraints.check()
	if err != nil {
		return nil, err
	}

	return constraints, nil
}

// Holds tells whether the gap is as large as its constraint asks, with a tolerance of 1e-9:
// two decimals subtracted can fall short of their difference.
func (gap Gap) Holds() bool {
	return gap.Size >= gap.Least-gapTolerance
}

// Measure gives each gap that the constraints name, in their order: first of the tokens that
// stay apart, any two of them, then of those that grow fainter, each with the next.
func (constraints *Constraints) Measure(tokens []dtcg.Token) ([]Gap, error) {
	colors := colorsOf(tokens)
	gaps := make([]Gap, 0)

	for _, constraint := range constraints.Distinct {
		ofConstraint, err := constraint.measure(colors)
		if err != nil {
			return nil, err
		}

		gaps = append(gaps, ofConstraint...)
	}

	for _, constraint := range constraints.Fainter {
		ofConstraint, err := constraint.measure(colors)
		if err != nil {
			return nil, err
		}

		gaps = append(gaps, ofConstraint...)
	}

	for index, gap := range gaps {
		if slices.ContainsFunc(gaps[:index], gap.repeats) {
			return nil, refuse(ErrRepeated, gap.From)
		}
	}

	return gaps, nil
}

func (constraints *Constraints) check() error {
	if len(constraints.Distinct) == 0 {
		return refuse(ErrRules, "/distinct")
	}

	if len(constraints.Fainter) == 0 {
		return refuse(ErrRules, "/fainter")
	}

	for index, constraint := range constraints.Distinct {
		err := checkGroup(fmt.Sprintf("/distinct/%d", index), constraint.Tokens, constraint.Least)
		if err != nil {
			return err
		}
	}

	for index, constraint := range constraints.Fainter {
		place := fmt.Sprintf("/fainter/%d", index)
		if constraint.On == "" {
			return refuse(ErrGround, place)
		}

		err := checkGroup(place, constraint.Tokens, constraint.Least)
		if err != nil {
			return err
		}
	}

	return nil
}

func (constraint *Distinct) measure(colors map[string]dtcg.Color) ([]Gap, error) {
	gaps := make([]Gap, 0)

	for index, path := range constraint.Tokens {
		_, err := shown(path, colors)
		if err != nil {
			return nil, err
		}

		for _, earlier := range constraint.Tokens[:index] {
			gaps = append(gaps, Gap{
				From: earlier, To: path, Least: constraint.Least,
				Size: math.Abs(colors[earlier].Lightness - colors[path].Lightness),
			})
		}
	}

	return gaps, nil
}

func (constraint *Fainter) measure(colors map[string]dtcg.Color) ([]Gap, error) {
	ground, err := shown(constraint.On, colors)
	if err != nil {
		return nil, err
	}

	gaps := make([]Gap, 0)
	before := 0.0

	for index, path := range constraint.Tokens {
		var shape oklch.RGB

		shape, err = shown(path, colors)
		if err != nil {
			return nil, err
		}

		size := math.Abs(Lc(shape, ground))
		if index > 0 {
			gaps = append(gaps, Gap{
				From: constraint.Tokens[index-1], To: path, On: constraint.On,
				Size: before - size, Least: constraint.Least,
			})
		}

		before = size
	}

	return gaps, nil
}

func (gap Gap) repeats(other Gap) bool {
	same := gap.From == other.From && gap.To == other.To
	turned := gap.From == other.To && gap.To == other.From

	return gap.On == other.On && (same || turned)
}

func checkGroup(place string, tokens []string, least float64) error {
	switch {
	case len(tokens) < fewest:
		return refuse(ErrFew, place)
	case least <= 0:
		return refuse(ErrLeast, place)
	default:
		return nil
	}
}

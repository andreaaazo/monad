// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package contrast

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

// The refusals of a file of pairs, and of the input and the tokens it is measured on.
var (
	ErrDim      = errors.New("contrast: no limits of what is dim, above 0 and under nontext")
	ErrGamut    = errors.New("contrast: color outside sRGB")
	ErrGround   = errors.New("contrast: rule without a ground")
	ErrInput    = errors.New("contrast: input without a choice that a rule names")
	ErrNontext  = errors.New("contrast: no least contrast above 0 for what is no text")
	ErrPath     = errors.New("contrast: path that names no whole color")
	ErrRepeated = errors.New("contrast: pair measured twice")
	ErrRules    = errors.New("contrast: no rule")
	ErrSized    = errors.New("contrast: size or weight of what is no text")
	ErrText     = errors.New("contrast: text that no contrast makes fit to read")
	ErrUse      = errors.New("contrast: unknown use")
)

// Pair is a token measured on one of its grounds, with the least and the most contrast its use
// allows. Most is infinite when nothing limits it.
type Pair struct {
	Token  string
	Ground string
	Use    Use
	Size   int
	Weight int
	Lc     float64
	Least  float64
	Most   float64
}

// Limits are the least and the most contrast of a use that has both in the file.
type Limits struct {
	Least float64 `json:"least"`
	Most  float64 `json:"most"`
}

// Pairs is the content of a file of pairs. Nontext is the least contrast of what is no text.
// Dim holds the limits of what is no text and does not answer: its most is under Nontext, so
// it stays behind every shape that does.
type Pairs struct {
	Schema  string  `json:"$schema"`
	Rules   []Rule  `json:"rules"`
	Nontext float64 `json:"nontext"`
	Dim     Limits  `json:"dim"`
}

// Rule names the grounds, On, that a token may sit on for one use. A text has the smallest
// Size, in CSS pixels, and the lightest Weight it is set in. The rule is for every input, or
// for those that match an entry of When, whole.
type Rule struct {
	Token  string       `json:"token"`
	Use    Use          `json:"use"`
	Why    string       `json:"why"`
	On     []string     `json:"on"`
	When   []dtcg.Input `json:"when"`
	Size   int          `json:"size"`
	Weight int          `json:"weight"`
}

// ReadPairs decodes a file of pairs. It refuses an unknown or repeated member, and each absence
// that would let a pair pass: of a limit of what is no text, of the rules, of a ground, of a
// known use.
func ReadPairs(content []byte) (*Pairs, error) {
	pairs := new(Pairs)

	err := json.Unmarshal(content, pairs, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, fmt.Errorf("contrast: pairs not readable: %w", err)
	}

	if pairs.Nontext <= 0 {
		return nil, ErrNontext
	}

	if dim := pairs.Dim; dim.Least <= 0 || dim.Least >= dim.Most ||
		dim.Most >= pairs.Nontext {
		return nil, ErrDim
	}

	if len(pairs.Rules) == 0 {
		return nil, ErrRules
	}

	for index := range pairs.Rules {
		err = pairs.Rules[index].check()
		if err != nil {
			return nil, err
		}
	}

	return pairs, nil
}

// Holds tells whether the contrast is inside the limits of the pair, either way round.
func (pair *Pair) Holds() bool {
	size := math.Abs(pair.Lc)

	return size >= pair.Least && size <= pair.Most
}

// Measure gives each pair that the rules name for an input, in their order. The tokens are
// those the resolver gives for the same input. It refuses an input that leaves out a choice a
// rule names, since the rule could then be skipped in silence.
func (pairs *Pairs) Measure(input dtcg.Input, tokens []dtcg.Token) ([]Pair, error) {
	colors := colorsOf(tokens)
	measured := make([]Pair, 0)

	for index := range pairs.Rules {
		ofRule, err := pairs.Rules[index].measure(pairs, input, colors)
		if err != nil {
			return nil, err
		}

		measured = append(measured, ofRule...)
	}

	for index, pair := range measured {
		if slices.Contains(measured[:index], pair) {
			return nil, refuse(ErrRepeated, pair.Token)
		}
	}

	return measured, nil
}

func (rule *Rule) appliesTo(input dtcg.Input) (bool, error) {
	applies := len(rule.When) == 0

	for _, choice := range rule.When {
		matches := true

		for _, name := range slices.Sorted(maps.Keys(choice)) {
			chosen, given := input[name]
			if !given {
				return false, refuse(ErrInput, name)
			}

			matches = matches && chosen == choice[name]
		}

		applies = applies || matches
	}

	return applies, nil
}

func (rule *Rule) check() error {
	switch {
	case len(rule.On) == 0:
		return refuse(ErrGround, rule.Token)
	case !slices.Contains([]Use{Body, Dim, Nontext, Spot, Text}, rule.Use):
		return refuse(ErrUse, rule.Token)
	case !rule.Use.isText() && (rule.Size != 0 || rule.Weight != 0):
		return refuse(ErrSized, rule.Token)
	default:
		return nil
	}
}

func (rule *Rule) measure(
	pairs *Pairs,
	input dtcg.Input,
	colors map[string]dtcg.Color,
) ([]Pair, error) {
	applies, err := rule.appliesTo(input)
	if err != nil || !applies {
		return nil, err
	}

	least, most, err := rule.limits(pairs)
	if err != nil {
		return nil, err
	}

	shape, err := shown(rule.Token, colors)
	if err != nil {
		return nil, err
	}

	measured := make([]Pair, 0, len(rule.On))

	for _, path := range rule.On {
		var ground oklch.RGB

		ground, err = shown(path, colors)
		if err != nil {
			return nil, err
		}

		measured = append(measured, Pair{
			Token: rule.Token, Ground: path, Use: rule.Use, Size: rule.Size, Weight: rule.Weight,
			Lc: Lc(shape, ground), Least: least, Most: most,
		})
	}

	return measured, nil
}

func colorsOf(tokens []dtcg.Token) map[string]dtcg.Color {
	colors := make(map[string]dtcg.Color)
	for _, token := range tokens {
		if color, isColor := token.Value.(dtcg.Color); isColor {
			colors[token.Path] = color
		}
	}

	return colors
}

func refuse(refusal error, name string) error {
	return fmt.Errorf("%w: %q", refusal, name)
}

func shown(path string, colors map[string]dtcg.Color) (oklch.RGB, error) {
	color, found := colors[path]
	if !found {
		return oklch.RGB{}, refuse(ErrPath, path)
	}

	shape, held := oklch.ToRGB(color)
	if !held {
		return oklch.RGB{}, refuse(ErrGamut, path)
	}

	return shape, nil
}

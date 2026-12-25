// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package ramp

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

// Generate gives a token for each step that an alias of the declared tokens names, in order and
// once. The same tokens hold the two ends.
func Generate(rule *Rule, declared []dtcg.Token) ([]dtcg.Token, error) {
	start, end, err := findEnds(rule.From, rule.To, declared)
	if err != nil {
		return nil, err
	}

	steps, err := namedSteps(rule.Group, declared)
	if err != nil {
		return nil, err
	}

	if len(steps) == 0 {
		return nil, refuse(ErrNoStep, rule.Group)
	}

	return derive(rule, start, end, steps, fmt.Sprintf(", between %s and %s.", rule.From, rule.To))
}

// GeneratePalette gives a token for each step of each family, in the order of the rule, and for
// each other step of a family that an alias of the declared tokens names. The same tokens hold
// the two ends.
func GeneratePalette(palette *Palette, declared []dtcg.Token) ([]dtcg.Token, error) {
	start, end, err := findEnds(palette.From, palette.To, declared)
	if err != nil {
		return nil, err
	}

	groups, err := palette.groups()
	if err != nil {
		return nil, err
	}

	tokens := make([]dtcg.Token, 0, len(groups)*len(palette.Steps))

	for index, family := range palette.Families {
		rule := &Rule{Group: groups[index], Peak: family.Peak, Round: palette.Round}

		steps, refusal := namedSteps(rule.Group, declared)
		if refusal != nil {
			return nil, refusal
		}

		start.Hue, end.Hue = family.Hue, family.Hue
		steps = append(steps, palette.Steps...)

		derived, refusal := derive(rule, start, end, steps, ". "+family.Description)
		if refusal != nil {
			return nil, fmt.Errorf("%s: %w", rule.Group, refusal)
		}

		tokens = append(tokens, derived...)
	}

	return tokens, nil
}

func derive(
	rule *Rule, start, end dtcg.Color, steps []int, words string,
) ([]dtcg.Token, error) {
	ramp, err := New(rule, start, end)
	if err != nil {
		return nil, err
	}

	slices.Sort(steps)

	tokens := make([]dtcg.Token, 0, len(steps))

	for _, step := range slices.Compact(steps) {
		color, refusal := ramp.At(step)
		if refusal != nil {
			return nil, refusal
		}

		tokens = append(tokens, dtcg.Token{
			Path:        rule.Group + "." + strconv.Itoa(step),
			Description: fmt.Sprintf("Step %d of %s%s", step, rule.Group, words),
			Value:       color,
		})
	}

	return tokens, nil
}

func findEnd(path string, declared []dtcg.Token) (dtcg.Color, error) {
	ends := slices.DeleteFunc(slices.Clone(declared), func(token dtcg.Token) bool {
		return token.Path != path
	})

	if len(ends) != 1 {
		return dtcg.Color{}, refuse(ErrEnd, path)
	}

	color, isColor := ends[0].Value.(dtcg.Color)
	if !isColor {
		return dtcg.Color{}, refuse(ErrEnd, path)
	}

	return color, nil
}

func findEnds(dark, light string, declared []dtcg.Token) (start, end dtcg.Color, err error) {
	start, err = findEnd(dark, declared)
	if err != nil {
		return start, end, err
	}

	end, err = findEnd(light, declared)

	return start, end, err
}

func namedSteps(group string, declared []dtcg.Token) ([]int, error) {
	steps := make([]int, 0)

	for _, token := range declared {
		name, found := strings.CutPrefix(token.Alias, group+".")
		if !found {
			continue
		}

		step, err := strconv.Atoi(name)
		if err != nil || strconv.Itoa(step) != name {
			return nil, refuse(ErrName, token.Alias)
		}

		steps = append(steps, step)
	}

	return steps, nil
}

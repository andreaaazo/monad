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
	start, err := findEnd(rule.From, declared)
	if err != nil {
		return nil, err
	}

	end, err := findEnd(rule.To, declared)
	if err != nil {
		return nil, err
	}

	steps, err := namedSteps(rule.Group, declared)
	if err != nil {
		return nil, err
	}

	ramp, err := New(rule, start, end)
	if err != nil {
		return nil, err
	}

	tokens := make([]dtcg.Token, 0, len(steps))

	for _, step := range steps {
		color, refusal := ramp.At(step)
		if refusal != nil {
			return nil, refusal
		}

		tokens = append(tokens, dtcg.Token{
			Path: rule.Group + "." + strconv.Itoa(step),
			Description: fmt.Sprintf(
				"Step %d of %s, between %s and %s.", step, rule.Group, rule.From, rule.To,
			),
			Value: color,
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

	if len(steps) == 0 {
		return nil, refuse(ErrNoStep, group)
	}

	slices.Sort(steps)

	return slices.Compact(steps), nil
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Loops stay linear.
package dtcg

import (
	"fmt"
	"maps"
)

// Permutation is the tokens of one choice of contexts, one for each modifier.
type Permutation struct {
	Input  Input
	Tokens []Token
}

// Permutations resolves every choice of contexts. The first modifier changes slowest, and the
// contexts of each come sorted. A refusal names the choice, then the *Error inside it.
func (document *Document) Permutations() ([]Permutation, error) {
	inputs := document.inputs()
	permutations := make([]Permutation, 0, len(inputs))

	for _, input := range inputs {
		tokens, err := document.Resolve(input)
		if err != nil {
			return nil, fmt.Errorf("%v: %w", input, err)
		}

		permutations = append(permutations, Permutation{Input: input, Tokens: tokens})
	}

	return permutations, nil
}

func (document *Document) inputs() []Input {
	inputs := []Input{{}}

	for _, declared := range document.Modifiers() {
		longer := make([]Input, 0, len(inputs)*len(declared.Contexts))

		for _, input := range inputs {
			for _, context := range declared.Contexts {
				chosen := maps.Clone(input)
				chosen[declared.Name] = context
				longer = append(longer, chosen)
			}
		}

		inputs = longer
	}

	return inputs
}

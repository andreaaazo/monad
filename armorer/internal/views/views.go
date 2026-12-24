// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package views writes the colors of design tokens as JSON, resolved for every choice of
// contexts: each one in OKLCH, and in HEX for a reader that does not take OKLCH.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package views

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

var (
	// ErrColor says that a token holds another type, which has no form in the file.
	ErrColor = errors.New("a value that is no color")
	// ErrGamut says that sRGB does not hold a color, which then has no HEX.
	ErrGamut = errors.New("color outside sRGB")
	// ErrTwice says that two permutations have one input, so a reader would find two views.
	ErrTwice = errors.New("given twice")
)

// File says how the views are written. Schema is the address of their JSON Schema, seen from
// the file. Description says what makes the file.
type File struct {
	Schema      string
	Description string
}

type (
	view struct {
		Input  dtcg.Input       `json:"input"`
		Tokens map[string]color `json:"tokens"`
	}
	color struct {
		ColorSpace string    `json:"colorSpace"`
		Hex        string    `json:"hex"`
		Components []float64 `json:"components"`
	}
)

// Write gives the file of the permutations, in their order: one view for each, with its input and
// each token by its path. The order of the members, the texts and the numbers are those of
// RFC 8785.
func (file *File) Write(permutations []dtcg.Permutation) ([]byte, error) {
	views := make([]view, 0, len(permutations))

	for _, permutation := range permutations {
		if slices.ContainsFunc(views, func(shown view) bool {
			return maps.Equal(shown.Input, permutation.Input)
		}) {
			return nil, fmt.Errorf("%v: %w", permutation.Input, ErrTwice)
		}

		tokens, err := resolved(permutation)
		if err != nil {
			return nil, err
		}

		views = append(views, view{Input: permutation.Input, Tokens: tokens})
	}

	content, err := json.Marshal(map[string]any{
		"$schema": file.Schema, "description": file.Description, "views": views,
	})
	if err != nil {
		return nil, fmt.Errorf("encode the views: %w", err)
	}

	value := jsontext.Value(content)

	err = value.Canonicalize(jsontext.WithIndent("  "), jsontext.SpaceAfterColon(true))
	if err != nil {
		return nil, fmt.Errorf("order the views: %w", err)
	}

	return append(value, '\n'), nil
}

func resolved(permutation dtcg.Permutation) (map[string]color, error) {
	tokens := make(map[string]color, len(permutation.Tokens))

	for _, token := range permutation.Tokens {
		name := strings.TrimSuffix(token.Path, ".$root")

		exact, isColor := token.Value.(dtcg.Color)
		if !isColor {
			return nil, fmt.Errorf("%s in %v holds %w", name, permutation.Input, ErrColor)
		}

		shown, held := oklch.ToRGB(exact)
		if !held {
			return nil, fmt.Errorf("%s in %v: %w", name, permutation.Input, ErrGamut)
		}

		tokens[name] = color{
			ColorSpace: "oklch",
			Hex:        shown.Hex(),
			Components: []float64{exact.Lightness, exact.Chroma, exact.Hue},
		}
	}

	return tokens, nil
}

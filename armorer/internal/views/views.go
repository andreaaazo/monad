// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package views writes design tokens as JSON, resolved for every choice of contexts: each color
// in OKLCH, and in HEX for a reader that does not take OKLCH, with its alpha where it lets
// something through, and each style of text with its ink.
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
	// ErrForm says that a token holds a value that the file cannot say.
	ErrForm = errors.New("a value with no form in the file")
	// ErrGamut says that sRGB does not hold a color, which then has no HEX.
	ErrGamut = errors.New("color outside sRGB")
	// ErrOld says that a view holds an old name without the one in its place.
	ErrOld = errors.New("an old name, and the view holds no")
	// ErrTwice says that two permutations have one input, so a reader would find two views.
	ErrTwice = errors.New("given twice")
)

// File says how the views are written. Schema is the address of their JSON Schema, seen from
// the file. Description says what makes the file. Extension is the key of $extensions under
// which a style of text says what the format has no member for.
type File struct {
	Schema      string
	Description string
	Extension   string
}

type (
	aspects struct {
		Figures   string `json:"figures,omitzero"`
		Ink       string `json:"ink"`
		Ligatures string `json:"ligatures,omitzero"`
		Trim      string `json:"trim,omitzero"`
		Wrap      string `json:"wrap,omitzero"`
	}
	color struct {
		Alpha      *float64  `json:"alpha,omitzero"`
		ColorSpace string    `json:"colorSpace"`
		Hex        string    `json:"hex"`
		Components []float64 `json:"components"`
	}
	length struct {
		Unit  dtcg.Unit `json:"unit"`
		Value float64   `json:"value"`
	}
	resolved struct {
		Schema      string            `json:"$schema"`
		Deprecated  map[string]string `json:"deprecated,omitempty"`
		Description string            `json:"description"`
		Views       []view            `json:"views"`
	}
	style struct {
		aspects

		FontFamily    dtcg.FontFamily `json:"fontFamily"`
		FontSize      length          `json:"fontSize"`
		LetterSpacing length          `json:"letterSpacing"`
		FontWeight    dtcg.FontWeight `json:"fontWeight"`
		LineHeight    float64         `json:"lineHeight"`
	}
	view struct {
		Input  dtcg.Input     `json:"input"`
		Tokens map[string]any `json:"tokens"`
	}
)

// Write gives the file of the permutations, in their order: one view for each, with its input and
// each token by its path. An old name holds what the one in its place holds, and the file says once
// which one to take. The order of the members, the texts and the numbers are those of RFC 8785.
func (file *File) Write(permutations []dtcg.Permutation) ([]byte, error) {
	views := make([]view, 0, len(permutations))
	old := make(map[string]string)

	for _, permutation := range permutations {
		if slices.ContainsFunc(views, func(shown view) bool {
			return maps.Equal(shown.Input, permutation.Input)
		}) {
			return nil, fmt.Errorf("%v: %w", permutation.Input, ErrTwice)
		}

		tokens, err := file.resolve(permutation, old)
		if err != nil {
			return nil, err
		}

		views = append(views, view{Input: permutation.Input, Tokens: tokens})
	}

	content, err := json.Marshal(resolved{
		Schema: file.Schema, Deprecated: old, Description: file.Description,
		Views: views,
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

func (file *File) form(value dtcg.Value, extensions jsontext.Value) (any, error) {
	if exact, isColor := dtcg.WithAlpha(value); isColor {
		return colored(exact)
	}

	if text, isStyle := value.(dtcg.Typography); isStyle {
		return file.styled(&text, extensions)
	}

	return nil, ErrForm
}

func (file *File) forms(
	permutation dtcg.Permutation, old map[string]string,
) (map[string]any, error) {
	tokens := make(map[string]any, len(permutation.Tokens))

	for _, token := range permutation.Tokens {
		form, err := file.form(token.Value, token.Extensions)
		if err != nil {
			return nil, fmt.Errorf("%s in %v: %w", nameOf(token.Path), permutation.Input, err)
		}

		tokens[nameOf(token.Path)] = form
	}

	for _, token := range permutation.Tokens {
		if token.Deprecated == "" {
			continue
		}

		form, stands := tokens[nameOf(token.Alias)]
		if !stands {
			return nil, fmt.Errorf("%s in %v: %w %s",
				nameOf(token.Path), permutation.Input, ErrOld, nameOf(token.Alias))
		}

		tokens[nameOf(token.Path)], old[nameOf(token.Path)] = form, token.Deprecated
	}

	return tokens, nil
}

func (file *File) resolve(
	permutation dtcg.Permutation, old map[string]string,
) (map[string]any, error) {
	tokens, err := file.forms(permutation, old)
	if err != nil {
		return nil, err
	}

	for _, name := range slices.Sorted(maps.Keys(tokens)) {
		text, isStyle := tokens[name].(style)
		ink, isColor := tokens[text.Ink].(color)

		if isStyle && (!isColor || ink.Alpha != nil) {
			return nil, fmt.Errorf(
				"%s in %v: %q is no ink: %w", name, permutation.Input, text.Ink, ErrForm,
			)
		}
	}

	return tokens, nil
}

func (file *File) styled(text *dtcg.Typography, extensions jsontext.Value) (style, error) {
	if len(text.FontFamily) == 0 {
		return style{}, fmt.Errorf("no font: %w", ErrForm)
	}

	asked := make(map[string]aspects)

	if len(extensions) > 0 {
		err := json.Unmarshal(extensions, &asked, json.RejectUnknownMembers(true))
		if err != nil {
			return style{}, fmt.Errorf("%w: %w", ErrForm, err)
		}
	}

	return style{
		aspects:       asked[file.Extension],
		FontFamily:    text.FontFamily,
		FontSize:      length(text.FontSize),
		LetterSpacing: length(text.LetterSpacing),
		FontWeight:    text.FontWeight,
		LineHeight:    text.LineHeight,
	}, nil
}

func colored(exact dtcg.Translucent) (color, error) {
	shown, held := oklch.ToRGB(exact.Color)
	if !held {
		return color{}, ErrGamut
	}

	form := color{
		ColorSpace: "oklch",
		Hex:        shown.Hex(),
		Components: []float64{exact.Lightness, exact.Chroma, exact.Hue},
	}

	if exact.Alpha != 1 {
		form.Alpha = &exact.Alpha
	}

	return form, nil
}

func nameOf(path string) string {
	return strings.TrimSuffix(path, ".$root")
}

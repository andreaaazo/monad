// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Checks stay linear, one rule after the other.
package dtcg

import "slices"

// The units of a dimension.
const (
	Pixel Unit = "px"
	Rem   Unit = "rem"
)

// Value is the value of a token: a Color, a Dimension, a FontFamily, a FontWeight or a
// Typography. It is nil when it is not known.
type Value interface{ kind() string }

type (
	// Color is a color in OKLCH.
	Color struct {
		Lightness float64
		Chroma    float64
		Hue       float64
	}

	// Dimension is a length.
	Dimension struct {
		Unit  Unit
		Value float64
	}

	// FontFamily is the names of fonts, the preferred one first.
	FontFamily []string

	// FontWeight is a weight from 1 to 1000, as OpenType counts it.
	FontWeight float64

	// Typography is a style of text. LineHeight counts in font sizes.
	Typography struct {
		FontFamily    FontFamily
		FontSize      Dimension
		LetterSpacing Dimension
		FontWeight    FontWeight
		LineHeight    float64
	}

	// Unit is the unit of a dimension.
	Unit string
)

func (Color) kind() string { return typeColor }

func (Dimension) kind() string { return typeDimension }

func (FontFamily) kind() string { return typeFontFamily }

func (FontWeight) kind() string { return typeFontWeight }

func (Typography) kind() string { return typeTypography }

func (token *Token) clone() Token {
	copied := *token
	copied.Extensions = slices.Clone(token.Extensions)

	if family, isFamily := token.Value.(FontFamily); isFamily {
		copied.Value = slices.Clone(family)
	}

	if style, isStyle := token.Value.(Typography); isStyle {
		style.FontFamily = slices.Clone(style.FontFamily)
		copied.Value = style
	}

	return copied
}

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

// The styles of a line.
const (
	Solid  StrokeStyle = "solid"
	Dashed StrokeStyle = "dashed"
	Dotted StrokeStyle = "dotted"
	Double StrokeStyle = "double"
	Groove StrokeStyle = "groove"
	Ridge  StrokeStyle = "ridge"
	Outset StrokeStyle = "outset"
	Inset  StrokeStyle = "inset"
)

// Value is the value of a token: a Color, a CubicBezier, a Dimension, a Duration, a FontFamily,
// a FontWeight, a StrokeStyle, a Transition, a Translucent or a Typography. It is nil when it is
// not known.
type Value interface{ kind() string }

type (
	// Color is a color in OKLCH that lets nothing through.
	Color struct {
		Lightness float64
		Chroma    float64
		Hue       float64
	}

	// CubicBezier is how a change is spread over its time: the curve from 0, 0 to 1, 1 that these
	// two points draw. X1 and X2 are from 0 to 1.
	CubicBezier struct {
		X1 float64
		Y1 float64
		X2 float64
		Y2 float64
	}

	// Dimension is a length.
	Dimension struct {
		Unit  Unit
		Value float64
	}

	// Duration is a time in milliseconds.
	Duration float64

	// FontFamily is the names of fonts, the preferred one first.
	FontFamily []string

	// FontWeight is a weight from 1 to 1000, as OpenType counts it.
	FontWeight float64

	// StrokeStyle is how a line is drawn, by one of the names of the format.
	StrokeStyle string

	// Transition is how a change happens: it waits for Delay, then lasts for Duration.
	Transition struct {
		TimingFunction CubicBezier
		Delay          Duration
		Duration       Duration
	}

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

	number float64
)

func (Color) kind() string { return typeColor }

func (CubicBezier) kind() string { return typeCubicBezier }

func (Dimension) kind() string { return typeDimension }

func (Duration) kind() string { return typeDuration }

func (FontFamily) kind() string { return typeFontFamily }

func (FontWeight) kind() string { return typeFontWeight }

func (StrokeStyle) kind() string { return typeStrokeStyle }

func (Transition) kind() string { return typeTransition }

func (Typography) kind() string { return typeTypography }

func (number) kind() string { return typeNumber }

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

func (token *Token) setPart(member string, part Value) bool {
	taken := false

	if change, isChange := token.Value.(Transition); isChange {
		taken = setTransitionPart(&change, member, part)
		token.Value = change
	}

	if style, isStyle := token.Value.(Typography); isStyle {
		taken = setTypographyPart(&style, member, part)
		token.Value = style
	}

	return taken
}

func setTransitionPart(change *Transition, member string, part Value) bool {
	taken := false

	switch member {
	case memberDelay:
		change.Delay, taken = part.(Duration)
	case typeDuration:
		change.Duration, taken = part.(Duration)
	case memberTimingFunction:
		change.TimingFunction, taken = part.(CubicBezier)
	default:
	}

	return taken
}

func setTypographyPart(style *Typography, member string, part Value) bool {
	taken := false

	switch member {
	case typeFontFamily:
		style.FontFamily, taken = part.(FontFamily)
	case memberFontSize:
		style.FontSize, taken = part.(Dimension)
	case typeFontWeight:
		style.FontWeight, taken = part.(FontWeight)
	case memberLetterSpacing:
		style.LetterSpacing, taken = part.(Dimension)
	case memberLineHeight:
		height, isNumber := part.(number)
		style.LineHeight, taken = float64(height), isNumber
	default:
	}

	return taken
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Checks stay linear, one rule after the other.
package dtcg

import (
	"encoding/json/jsontext"
	"math"
	"slices"
	"strconv"
)

const (
	componentCount = 3
	floatBits      = 64
	fullTurn       = 360

	memberComponents = "components"
	memberSpace      = "colorSpace"
	noValue          = "none"
	spaceOKLCH       = "oklch"
)

func (reader *tokenReader) readColor(path string, value jsontext.Value) Color {
	members := make(map[string]jsontext.Value)

	fault := decode(value, &members)
	if fault != nil {
		reader.faults.add(fault.Kind, path, fault.Detail)

		return Color{}
	}

	for _, name := range sortedKeys(members) {
		switch name {
		case memberComponents, memberSpace:
		case "alpha", "hex":
			reader.faults.add(Unsupported, path, name)
		default:
			reader.faults.add(UnknownMember, path, name)
		}
	}

	reader.readSpace(path, members)

	return reader.readComponents(path, members)
}

func (reader *tokenReader) readComponent(path string, value jsontext.Value) float64 {
	text, isText := readString(value)

	switch {
	case value.Kind() == jsontext.KindNumber:
		number, err := strconv.ParseFloat(string(value), floatBits)
		if err != nil {
			return math.Inf(1)
		}

		return number
	case isReference(value):
		reader.faults.add(Unsupported, path, memberReference)
	case isText && text == noValue:
		reader.faults.add(Unsupported, path, noValue)
	case isText:
		reader.faults.add(InvalidValue, path, string(value))
	default:
		reader.faults.add(MemberType, path, memberComponents)
	}

	return 0
}

func (reader *tokenReader) readComponents(path string, members map[string]jsontext.Value) Color {
	value, found := members[memberComponents]

	switch {
	case !found:
		reader.faults.add(MissingMember, path, memberComponents)

		return Color{}
	case isReference(value):
		reader.faults.add(Unsupported, path, memberReference)

		return Color{}
	default:
	}

	components := make([]jsontext.Value, 0, componentCount)

	fault := decode(value, &components)
	if fault != nil {
		reader.faults.add(fault.Kind, path, memberComponents)

		return Color{}
	}

	if len(components) != componentCount {
		reader.faults.add(InvalidValue, path, strconv.Itoa(len(components))+" components")

		return Color{}
	}

	color := Color{
		Lightness: reader.readComponent(path, components[0]),
		Chroma:    reader.readComponent(path, components[1]),
		Hue:       reader.readComponent(path, components[2]),
	}

	switch {
	case color.Lightness < 0, color.Lightness > 1:
		reader.faults.add(Range, path, "lightness "+string(components[0]))
	case color.Chroma < 0, math.IsInf(color.Chroma, 1):
		reader.faults.add(Range, path, "chroma "+string(components[1]))
	case color.Hue < 0, color.Hue >= fullTurn:
		reader.faults.add(Range, path, "hue "+string(components[2]))
	default:
	}

	return color
}

func (reader *tokenReader) readSpace(path string, members map[string]jsontext.Value) {
	value, found := members[memberSpace]
	space, isText := readString(value)

	switch {
	case !found:
		reader.faults.add(MissingMember, path, memberSpace)
	case isReference(value):
		reader.faults.add(Unsupported, path, memberReference)
	case !isText:
		reader.faults.add(MemberType, path, memberSpace)
	case !slices.Contains(colorSpaces(), space):
		reader.faults.add(InvalidValue, path, space)
	case space != spaceOKLCH:
		reader.faults.add(Unsupported, path, space)
	default:
	}
}

func colorSpaces() []string {
	return []string{
		"a98-rgb", "display-p3", "hsl", "hwb", "lab", "lch", "oklab", spaceOKLCH, "prophoto-rgb",
		"rec2020", "srgb", "srgb-linear", "xyz-d50", "xyz-d65",
	}
}

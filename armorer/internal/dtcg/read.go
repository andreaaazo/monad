// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Checks stay linear, one rule after the other.
package dtcg

import (
	"encoding/json/jsontext"
	"slices"
	"strconv"
	"strings"
)

const (
	maximumWeight = 1000

	memberFontSize      = "fontSize"
	memberLetterSpacing = "letterSpacing"
	memberLineHeight    = "lineHeight"
	memberNumber        = "value"
	memberUnit          = "unit"
)

type (
	place struct{ owner, member string }

	reading struct {
		value Value
		alias string
	}
)

func (spot place) path() string {
	if spot.member == memberValue {
		return spot.owner
	}

	return joinPath(spot.owner, spot.member)
}

func (reader *tokenReader) readAlias(spot place, kind, text string) string {
	target, isAlias := cutBraces(text)

	switch {
	case isAlias:
		return target
	case kind == typeFontFamily,
		kind == typeFontWeight && slices.Contains(weightWords(), text):
		reader.faults.add(Unsupported, spot.path(), kind+" as a text")
	case kind == typeFontWeight:
		reader.faults.add(InvalidValue, spot.path(), text)
	default:
		reader.faults.add(InvalidAlias, spot.path(), text)
	}

	return ""
}

func (reader *tokenReader) readDimension(path string, value jsontext.Value) Dimension {
	members := reader.readMembers(path, value, memberNumber, memberUnit)
	dimension := Dimension{}

	if number, found := members[memberNumber]; found {
		dimension.Value = reader.readNumber(place{owner: path, member: memberNumber}, number)
	}

	unit, found := members[memberUnit]
	spot := place{owner: path, member: memberUnit}
	text, isText := readString(unit)

	switch {
	case !found:
	case isReference(unit):
		reader.faults.add(Unsupported, spot.path(), memberReference)
	case !isText:
		reader.faults.add(MemberType, spot.owner, spot.member)
	case !slices.Contains([]Unit{Pixel, Rem}, Unit(text)):
		reader.faults.add(InvalidValue, spot.path(), text)
	default:
		dimension.Unit = Unit(text)
	}

	return dimension
}

func (reader *tokenReader) readFontFamily(spot place, value jsontext.Value) FontFamily {
	names := make([]jsontext.Value, 0)

	fault := decode(value, &names)
	if fault != nil {
		reader.faults.add(fault.Kind, spot.owner, spot.member)

		return nil
	}

	if len(names) == 0 {
		reader.faults.add(InvalidValue, spot.path(), "0 names")
	}

	family := make(FontFamily, 0, len(names))

	for _, name := range names {
		text, isText := readString(name)
		_, isAlias := cutBraces(text)

		switch {
		case isReference(name):
			reader.faults.add(Unsupported, spot.path(), memberReference)
		case !isText:
			reader.faults.add(MemberType, spot.owner, spot.member)
		case isAlias:
			reader.faults.add(InvalidValue, spot.path(), text)
		default:
			family = append(family, text)
		}
	}

	return family
}

func (reader *tokenReader) readFontWeight(spot place, value jsontext.Value) FontWeight {
	weight := reader.readNumber(spot, value)
	if weight < 1 || weight > maximumWeight {
		reader.faults.add(Range, spot.path(), string(value))
	}

	return FontWeight(weight)
}

func (reader *tokenReader) readMembers(
	path string,
	value jsontext.Value,
	names ...string,
) map[string]jsontext.Value {
	members := make(map[string]jsontext.Value)

	fault := decode(value, &members)
	if fault != nil {
		reader.faults.add(fault.Kind, path, fault.Detail)

		return nil
	}

	for _, name := range sortedKeys(members) {
		if !slices.Contains(names, name) {
			reader.faults.add(UnknownMember, path, name)
		}
	}

	for _, name := range names {
		if _, found := members[name]; !found {
			reader.faults.add(MissingMember, path, name)
		}
	}

	return members
}

func (reader *tokenReader) readNumber(spot place, value jsontext.Value) float64 {
	switch {
	case isReference(value):
		reader.faults.add(Unsupported, spot.path(), memberReference)

		return 0
	case value.Kind() != jsontext.KindNumber:
		reader.faults.add(MemberType, spot.owner, spot.member)

		return 0
	default:
	}

	number, err := strconv.ParseFloat(string(value), floatBits)
	if err != nil {
		reader.faults.add(Range, spot.path(), string(value))
	}

	return number
}

func (reader *tokenReader) readStrokeStyle(path string, value jsontext.Value) StrokeStyle {
	text, isText := readString(value)

	switch {
	case isReference(value):
		reader.faults.add(Unsupported, path, memberReference)
	case value.Kind() == jsontext.KindBeginObject:
		reader.faults.add(Unsupported, path, typeStrokeStyle+" as an object")
	case !isText:
		reader.faults.add(MemberType, path, memberValue)
	case !slices.Contains(strokeStyles(), StrokeStyle(text)):
		reader.faults.add(InvalidValue, path, text)
	default:
	}

	return StrokeStyle(text)
}

func (reader *tokenReader) readToken(node tokenNode) declaredToken {
	declared := declaredToken{
		file:  reader.faults.file,
		kind:  node.kind,
		token: Token{Path: node.path, Extensions: node.members[memberExtensions]},
	}
	declared.token.Description, _ = readString(node.members[memberDescription])

	value, found := node.members[memberValue]
	text, _ := readString(value)
	_, isAlias := cutBraces(text)

	switch {
	case !found:
	case node.kind == typeStrokeStyle && !isAlias:
		declared.token.Value = reader.readStrokeStyle(node.path, value)
	case node.kind == typeTypography && value.Kind() == jsontext.KindBeginObject:
		declared.token.Value, declared.aliases = reader.readTypography(node.path, value)
	default:
		read := reader.readValue(place{owner: node.path, member: memberValue}, node.kind, value)
		declared.token.Value, declared.token.Alias = read.value, read.alias
	}

	return declared
}

func (reader *tokenReader) readTypography(
	path string,
	value jsontext.Value,
) (style Typography, aliases map[string]string) {
	aliases = make(map[string]string)

	if isReference(value) {
		reader.faults.add(Unsupported, path, memberReference)

		return style, aliases
	}

	members := reader.readMembers(path, value, sortedKeys(typographyKinds())...)

	for _, name := range sortedKeys(typographyKinds()) {
		spot := place{owner: path, member: name}

		member, found := members[name]
		if !found {
			continue
		}

		if name == memberLineHeight && member.Kind() != jsontext.KindString {
			style.LineHeight = reader.readNumber(spot, member)

			continue
		}

		read := reader.readValue(spot, typographyKinds()[name], member)
		if read.alias != "" {
			aliases[name] = read.alias
		}

		setPart(&style, name, read.value)
	}

	return style, aliases
}

func (reader *tokenReader) readValue(spot place, kind string, value jsontext.Value) reading {
	text, isText := readString(value)

	switch {
	case isText:
		return reading{alias: reader.readAlias(spot, kind, text)}
	case isReference(value):
		reader.faults.add(Unsupported, spot.path(), memberReference)
	case value.Kind() != valueKinds()[kind]:
		reader.faults.add(MemberType, spot.owner, spot.member)
	case kind == typeColor:
		return reading{value: reader.readColor(spot.path(), value)}
	case kind == typeDimension:
		return reading{value: reader.readDimension(spot.path(), value)}
	case kind == typeFontFamily:
		return reading{value: reader.readFontFamily(spot, value)}
	case kind == typeFontWeight:
		return reading{value: reader.readFontWeight(spot, value)}
	default:
	}

	return reading{}
}

func cutBraces(text string) (target string, isAlias bool) {
	inner, opened := strings.CutPrefix(text, "{")
	target, closed := strings.CutSuffix(inner, "}")

	return target, opened && closed && target != "" && !strings.ContainsAny(target, "{}")
}

func isReference(value jsontext.Value) bool {
	if value.Kind() != jsontext.KindBeginObject {
		return false
	}

	members := make(map[string]jsontext.Value)
	fault := decode(value, &members)
	_, found := members[memberReference]

	return fault == nil && found
}

func setPart(style *Typography, member string, value Value) bool {
	taken := false

	switch member {
	case typeFontFamily:
		style.FontFamily, taken = value.(FontFamily)
	case memberFontSize:
		style.FontSize, taken = value.(Dimension)
	case typeFontWeight:
		style.FontWeight, taken = value.(FontWeight)
	case memberLetterSpacing:
		style.LetterSpacing, taken = value.(Dimension)
	default:
	}

	return taken
}

func strokeStyles() []StrokeStyle {
	return []StrokeStyle{Solid, Dashed, Dotted, Double, Groove, Ridge, Outset, Inset}
}

func typographyKinds() map[string]string {
	return map[string]string{
		typeFontFamily:      typeFontFamily,
		memberFontSize:      typeDimension,
		typeFontWeight:      typeFontWeight,
		memberLetterSpacing: typeDimension,
		memberLineHeight:    typeNumber,
	}
}

func valueKinds() map[string]jsontext.Kind {
	return map[string]jsontext.Kind{
		typeColor:      jsontext.KindBeginObject,
		typeDimension:  jsontext.KindBeginObject,
		typeFontFamily: jsontext.KindBeginArray,
		typeFontWeight: jsontext.KindNumber,
	}
}

func weightWords() []string {
	return []string{
		"thin", "hairline", "extra-light", "ultra-light", "light", "normal", "regular", "book",
		"medium", "semi-bold", "demi-bold", "bold", "extra-bold", "ultra-bold", "black", "heavy",
		"extra-black", "ultra-black",
	}
}

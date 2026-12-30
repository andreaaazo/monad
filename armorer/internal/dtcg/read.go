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
	curveNumbers  = 4
	maximumWeight = 1000

	memberDelay          = "delay"
	memberFontSize       = "fontSize"
	memberLetterSpacing  = "letterSpacing"
	memberLineHeight     = "lineHeight"
	memberNumber         = "value"
	memberTimingFunction = "timingFunction"
	memberUnit           = "unit"

	unitMillisecond = "ms"
	unitSecond      = "s"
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

func (reader *tokenReader) readCubicBezier(spot place, value jsontext.Value) CubicBezier {
	numbers := make([]jsontext.Value, 0, curveNumbers)

	fault := decode(value, &numbers)
	if fault != nil {
		reader.faults.add(fault.Kind, spot.owner, spot.member)

		return CubicBezier{}
	}

	if len(numbers) != curveNumbers {
		reader.faults.add(InvalidValue, spot.path(), strconv.Itoa(len(numbers))+" numbers")

		return CubicBezier{}
	}

	curve := CubicBezier{
		X1: reader.readNumber(spot, numbers[0]),
		Y1: reader.readNumber(spot, numbers[1]),
		X2: reader.readNumber(spot, numbers[2]),
		Y2: reader.readNumber(spot, numbers[3]),
	}

	switch {
	case curve.X1 < 0, curve.X1 > 1:
		reader.faults.add(Range, spot.path(), "x1 "+string(numbers[0]))
	case curve.X2 < 0, curve.X2 > 1:
		reader.faults.add(Range, spot.path(), "x2 "+string(numbers[2]))
	default:
	}

	return curve
}

func (reader *tokenReader) readDimension(path string, value jsontext.Value) Dimension {
	amount, unit := reader.readMeasure(path, value, string(Pixel), string(Rem))

	return Dimension{Unit: Unit(unit), Value: amount}
}

func (reader *tokenReader) readDuration(path string, value jsontext.Value) Duration {
	amount, unit := reader.readMeasure(path, value, unitMillisecond, unitSecond)
	if unit == unitSecond {
		reader.faults.add(Unsupported, joinPath(path, memberUnit), unit)
	}

	return Duration(amount)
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

func (reader *tokenReader) readKind(spot place, kind string, value jsontext.Value) reading {
	switch kind {
	case typeColor:
		return reader.readColor(spot.path(), value)
	case typeCubicBezier:
		return reading{value: reader.readCubicBezier(spot, value)}
	case typeDimension:
		return reading{value: reader.readDimension(spot.path(), value)}
	case typeDuration:
		return reading{value: reader.readDuration(spot.path(), value)}
	case typeFontFamily:
		return reading{value: reader.readFontFamily(spot, value)}
	case typeFontWeight:
		return reading{value: reader.readFontWeight(spot, value)}
	case typeNumber:
		return reading{value: number(reader.readNumber(spot, value))}
	default:
		return reading{}
	}
}

func (reader *tokenReader) readMeasure(
	path string,
	value jsontext.Value,
	units ...string,
) (amount float64, unit string) {
	members := reader.readMembers(path, value, memberNumber, memberUnit)

	if written, found := members[memberNumber]; found {
		amount = reader.readNumber(place{owner: path, member: memberNumber}, written)
	}

	written, found := members[memberUnit]
	spot := place{owner: path, member: memberUnit}
	unit, isText := readString(written)

	switch {
	case !found:
	case isReference(written):
		reader.faults.add(Unsupported, spot.path(), memberReference)
	case !isText:
		reader.faults.add(MemberType, spot.owner, spot.member)
	case !slices.Contains(units, unit):
		reader.faults.add(InvalidValue, spot.path(), unit)
	default:
	}

	return amount, unit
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

func (reader *tokenReader) readParts(declared *declaredToken, value jsontext.Value) {
	declared.aliases = make(map[string]string)
	path := declared.token.Path

	if isReference(value) {
		reader.faults.add(Unsupported, path, memberReference)

		return
	}

	kinds := partKinds()[declared.kind]
	members := reader.readMembers(path, value, sortedKeys(kinds)...)

	for _, name := range sortedKeys(kinds) {
		member, found := members[name]
		if !found {
			continue
		}

		read := reader.readValue(place{owner: path, member: name}, kinds[name], member)
		if read.alias != "" {
			declared.aliases[name] = read.alias
		}

		declared.token.setPart(name, read.value)
	}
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
	declared.token.Deprecated, _ = readString(node.members[memberDeprecated])

	value, found := node.members[memberValue]
	text, _ := readString(value)
	_, isAlias := cutBraces(text)

	switch {
	case !found:
	case node.kind == typeStrokeStyle && !isAlias:
		declared.token.Value = reader.readStrokeStyle(node.path, value)
	case partKinds()[node.kind] != nil && value.Kind() == jsontext.KindBeginObject:
		declared.token.Value = wholeValues()[node.kind]
		reader.readParts(&declared, value)
	default:
		read := reader.readValue(place{owner: node.path, member: memberValue}, node.kind, value)
		declared.token.Value, declared.token.Alias = read.value, read.alias
	}

	return declared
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
	default:
		return reader.readKind(spot, kind, value)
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

func partKinds() map[string]map[string]string {
	return map[string]map[string]string{
		typeTransition: {
			memberDelay:          typeDuration,
			typeDuration:         typeDuration,
			memberTimingFunction: typeCubicBezier,
		},
		typeTypography: {
			typeFontFamily:      typeFontFamily,
			memberFontSize:      typeDimension,
			typeFontWeight:      typeFontWeight,
			memberLetterSpacing: typeDimension,
			memberLineHeight:    typeNumber,
		},
	}
}

func strokeStyles() []StrokeStyle {
	return []StrokeStyle{Solid, Dashed, Dotted, Double, Groove, Ridge, Outset, Inset}
}

func valueKinds() map[string]jsontext.Kind {
	return map[string]jsontext.Kind{
		typeColor:       jsontext.KindBeginObject,
		typeCubicBezier: jsontext.KindBeginArray,
		typeDimension:   jsontext.KindBeginObject,
		typeDuration:    jsontext.KindBeginObject,
		typeFontFamily:  jsontext.KindBeginArray,
		typeFontWeight:  jsontext.KindNumber,
		typeNumber:      jsontext.KindNumber,
	}
}

func weightWords() []string {
	return []string{
		"thin", "hairline", "extra-light", "ultra-light", "light", "normal", "regular", "book",
		"medium", "semi-bold", "demi-bold", "bold", "extra-bold", "ultra-bold", "black", "heavy",
		"extra-black", "ultra-black",
	}
}

func wholeValues() map[string]Value {
	return map[string]Value{typeTransition: Transition{}, typeTypography: Typography{}}
}

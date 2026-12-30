// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import (
	"encoding/json/jsontext"
	"slices"
	"strings"
)

const (
	memberDeprecated  = "$deprecated"
	memberDescription = "$description"
	memberExtends     = "$extends"
	memberExtensions  = "$extensions"
	memberReference   = "$ref"
	memberRoot        = "$root"
	memberSchema      = "$schema"
	memberType        = "$type"
	memberValue       = "$value"

	formatSchema = "https://www.designtokens.org/schemas/2025.10/format.json"

	typeColor       = "color"
	typeCubicBezier = "cubicBezier"
	typeDimension   = "dimension"
	typeDuration    = "duration"
	typeFontFamily  = "fontFamily"
	typeFontWeight  = "fontWeight"
	typeNumber      = "number"
	typeStrokeStyle = "strokeStyle"
	typeTransition  = "transition"
	typeTypography  = "typography"
)

type declaredToken struct {
	aliases map[string]string
	file    string
	kind    string
	token   Token
}

type tokenFile struct {
	tokens map[string]declaredToken
	name   string
	groups []string
}

type tokenNode struct {
	members map[string]jsontext.Value
	path    string
	kind    string
}

type tokenReader struct {
	faults faults
	nodes  []tokenNode
}

func readTokenFile(name string, content []byte) (*tokenFile, error) {
	reader := &tokenReader{faults: faults{file: name}}

	members := make(map[string]jsontext.Value)

	fault := decode(content, &members)
	if fault != nil {
		fault.File = name

		return nil, fault
	}

	reader.checkRoot(members)
	reader.checkMembers()
	reader.checkTypes()

	file := &tokenFile{name: name, tokens: make(map[string]declaredToken)}

	for _, node := range reader.nodes {
		if !node.isToken() {
			file.groups = append(file.groups, node.path)

			continue
		}

		if slices.Contains(readTypes(), node.kind) || node.isAlias() {
			file.tokens[node.path] = reader.readToken(node)
		}
	}

	err := reader.faults.first()
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (node tokenNode) has(member string) bool {
	_, found := node.members[member]

	return found
}

func (node tokenNode) isAlias() bool {
	return node.kind == "" && node.members[memberValue].Kind() == jsontext.KindString
}

func (node tokenNode) isOldName() bool {
	value, _ := readString(node.members[memberValue])
	words, _ := readString(node.members[memberDeprecated])
	target, isAlias := cutBraces(value)

	return isAlias && strings.Count(words, "{") == 1 &&
		strings.Contains(words, "{"+strings.TrimSuffix(target, "."+memberRoot)+"}")
}

func (node tokenNode) isToken() bool {
	return node.has(memberValue) || node.has(memberReference)
}

func (node tokenNode) takes(member string) bool {
	switch member {
	case memberDeprecated:
		return node.isOldName()
	case memberExtends, memberReference:
		return false
	case memberExtensions:
		return node.isToken() && !node.has(memberDeprecated)
	default:
		return true
	}
}

func (reader *tokenReader) checkChild(parent tokenNode, name string) {
	child := tokenNode{path: joinPath(parent.path, name), kind: parent.kind}
	value := parent.members[name]

	switch {
	case !validName(name):
		reader.faults.add(InvalidName, parent.path, name)
	case parent.isToken():
		reader.faults.add(TokenAndGroup, parent.path, name)
	case value.Kind() != jsontext.KindBeginObject:
		reader.faults.add(MemberType, parent.path, name)
	default:
		fault := decode(value, &child.members)
		if fault != nil {
			reader.faults.add(fault.Kind, child.path, fault.Detail)

			return
		}

		if name == memberRoot && !child.isToken() {
			reader.faults.add(InvalidName, parent.path, name)
		}

		reader.checkNode(child)
	}
}

func (reader *tokenReader) checkMembers() {
	for _, node := range reader.nodes {
		for _, name := range sortedKeys(node.members) {
			if !node.takes(name) {
				reader.faults.add(Unsupported, node.path, name)
			}
		}
	}
}

func (reader *tokenReader) checkNode(node tokenNode) {
	names := sortedKeys(node.members)

	for _, name := range names {
		if isMember(name) {
			reader.checkOwnMember(node, name)
		}
	}

	if declared, valid := readString(node.members[memberType]); valid {
		node.kind = declared

		if !slices.Contains(tokenTypes(), declared) {
			reader.faults.add(InvalidType, node.path, declared)
		}
	}

	reader.nodes = append(reader.nodes, node)

	for _, name := range names {
		if !isMember(name) {
			reader.checkChild(node, name)
		}
	}
}

func (reader *tokenReader) checkOwnMember(node tokenNode, name string) {
	kinds, known := memberKinds()[name]

	switch {
	case !known && (node.isToken() || name == memberSchema):
		reader.faults.add(UnknownMember, node.path, name)
	case !known:
		reader.faults.add(InvalidName, node.path, name)
	case name != memberValue && !slices.Contains(kinds, node.members[name].Kind()):
		reader.faults.add(MemberType, node.path, name)
	default:
	}
}

func (reader *tokenReader) checkRoot(members map[string]jsontext.Value) {
	if value, found := members[memberSchema]; found {
		schema, valid := readString(value)

		switch {
		case !valid:
			reader.faults.add(MemberType, "", memberSchema)
		case schema != formatSchema:
			reader.faults.add(Schema, "", schema)
		default:
		}

		delete(members, memberSchema)
	}

	if _, found := members[memberValue]; found {
		reader.faults.add(InvalidName, "", memberValue)

		return
	}

	reader.checkNode(tokenNode{members: members})
}

func (reader *tokenReader) checkTypes() {
	for _, node := range reader.nodes {
		declared, valid := readString(node.members[memberType])

		switch {
		case valid && !slices.Contains(readTypes(), declared):
			reader.faults.add(Unsupported, node.path, declared)
		case node.kind == "" && isReference(node.members[memberValue]):
			reader.faults.add(Unsupported, node.path, memberReference)
		case node.kind == "" && node.has(memberValue) && !node.isAlias():
			reader.faults.add(MissingType, node.path, "")
		default:
		}
	}
}

func isMember(name string) bool {
	return strings.HasPrefix(name, "$") && name != memberRoot
}

func joinPath(parent, name string) string {
	if parent == "" {
		return name
	}

	return parent + "." + name
}

func memberKinds() map[string][]jsontext.Kind {
	text := []jsontext.Kind{jsontext.KindString}

	return map[string][]jsontext.Kind{
		memberDeprecated:  {jsontext.KindString, jsontext.KindTrue, jsontext.KindFalse},
		memberDescription: text,
		memberExtends:     text,
		memberExtensions:  {jsontext.KindBeginObject},
		memberReference:   text,
		memberType:        text,
		memberValue:       nil,
	}
}

func readTypes() []string {
	return []string{
		typeColor, typeCubicBezier, typeDimension, typeDuration, typeFontFamily, typeFontWeight,
		typeStrokeStyle, typeTransition, typeTypography,
	}
}

func readString(value jsontext.Value) (string, bool) {
	if value.Kind() != jsontext.KindString {
		return "", false
	}

	text, err := jsontext.AppendUnquote(nil, value)

	return string(text), err == nil
}

func tokenTypes() []string {
	return []string{
		"border", typeColor, typeCubicBezier, typeDimension, typeDuration, typeFontFamily,
		typeFontWeight, "gradient", typeNumber, "shadow", typeStrokeStyle, typeTransition,
		typeTypography,
	}
}

func validName(name string) bool {
	return name != "" && !strings.ContainsAny(name, "{}.")
}

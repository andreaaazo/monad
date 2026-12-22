// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import (
	"encoding/json/jsontext"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	documentContexts  = "contexts"
	documentModifiers = "modifiers"
	documentOrder     = "resolutionOrder"
	documentPointer   = "pointer"
	documentSets      = "sets"
	documentSources   = "sources"

	documentSchema  = "https://www.designtokens.org/schemas/2025.10/resolver.json"
	documentVersion = "2025.10"

	minimumContexts = 2

	modifiersPointer jsontext.Pointer = "/" + documentModifiers
	orderPointer     jsontext.Pointer = "/" + documentOrder
	setsPointer      jsontext.Pointer = "/" + documentSets
)

type documentMembers struct {
	Schema          *string                    `json:"$schema"`
	Name            *string                    `json:"name"`
	Description     *string                    `json:"description"`
	Version         *string                    `json:"version"`
	Sets            map[string]setMembers      `json:"sets"`
	Modifiers       map[string]modifierMembers `json:"modifiers"`
	Defs            jsontext.Value             `json:"$defs"`
	ResolutionOrder []sourceMembers            `json:"resolutionOrder"`
}

type modifierMembers struct {
	Description *string                    `json:"description"`
	Default     *string                    `json:"default"`
	Contexts    map[string][]sourceMembers `json:"contexts"`
	Extensions  jsontext.Value             `json:"$extensions"`
}

type setMembers struct {
	Description *string         `json:"description"`
	Extensions  jsontext.Value  `json:"$extensions"`
	Sources     []sourceMembers `json:"sources"`
}

type sourceMembers struct {
	Ref  *string                   `json:"$ref"`
	Rest map[string]jsontext.Value `json:",embed"` //nolint:revive // An option of encoding/json/v2.
}

type reference struct {
	file     string
	modifier string
	set      string
}

type documentReader struct {
	members documentMembers
	faults  faults
	order   []reference
}

func readDocument(name string, content []byte) (*documentReader, error) {
	reader := &documentReader{faults: faults{file: name}}

	fault := decode(content, &reader.members)
	if fault != nil {
		fault.File = name

		return nil, fault
	}

	reader.checkHeader()

	for _, set := range sortedKeys(reader.members.Sets) {
		reader.checkSet(setsPointer.AppendToken(set), reader.members.Sets[set])
	}

	for _, declared := range sortedKeys(reader.members.Modifiers) {
		reader.checkModifier(
			modifiersPointer.AppendToken(declared),
			reader.members.Modifiers[declared],
		)
	}

	reader.checkOrder()
	reader.checkUse()

	return reader, reader.faults.first()
}

func (reader *documentReader) checkExtensions(pointer jsontext.Pointer, extensions jsontext.Value) {
	if extensions == nil {
		return
	}

	reader.checkObject(pointer, memberExtensions, extensions)
	reader.faults.add(Unsupported, string(pointer), memberExtensions)
}

func (reader *documentReader) checkHeader() {
	members := reader.members

	if members.Schema != nil && *members.Schema != documentSchema {
		reader.faults.add(Schema, "", *members.Schema)
	}

	if members.Defs != nil {
		reader.checkObject("", "$defs", members.Defs)
	}

	switch {
	case members.Version == nil:
		reader.faults.add(MissingMember, "", "version")
	case *members.Version != documentVersion:
		reader.faults.add(Version, "", *members.Version)
	default:
	}

	switch {
	case members.ResolutionOrder == nil:
		reader.faults.add(MissingMember, "", documentOrder)
	case len(members.ResolutionOrder) == 0:
		reader.faults.add(EmptyOrder, "", "")
	default:
	}
}

func (reader *documentReader) checkModifier(pointer jsontext.Pointer, declared modifierMembers) {
	reader.checkExtensions(pointer, declared.Extensions)

	if declared.Contexts == nil {
		reader.faults.add(MissingMember, string(pointer), documentContexts)

		return
	}

	if count := len(declared.Contexts); count < minimumContexts {
		reader.faults.add(ContextCount, string(pointer), strconv.Itoa(count))
	}

	contexts := pointer.AppendToken(documentContexts)

	if _, found := declared.Contexts[""]; found {
		reader.faults.add(InvalidName, string(contexts), "")
	}

	if declared.Default != nil {
		if _, found := declared.Contexts[*declared.Default]; !found {
			reader.faults.add(DefaultOutside, string(pointer), *declared.Default)
		}
	}

	for _, context := range sortedKeys(declared.Contexts) {
		reader.checkSources(contexts.AppendToken(context), declared.Contexts[context])
	}
}

func (reader *documentReader) checkObject(
	pointer jsontext.Pointer, name string, value jsontext.Value,
) {
	if value.Kind() != jsontext.KindBeginObject {
		reader.faults.add(MemberType, string(pointer), name)
	}
}

func (reader *documentReader) checkOrder() {
	names := make(map[string]struct{})

	for index, item := range reader.members.ResolutionOrder {
		pointer := string(orderPointer.AppendToken(strconv.Itoa(index)))

		if item.Ref == nil {
			reader.faults.add(Unsupported, pointer, "inline sets and modifiers")

			continue
		}

		named, valid := reader.readReference(pointer, item)
		if !valid {
			continue
		}

		if named.file != "" {
			reader.faults.add(Unsupported, pointer, "file in the order")

			continue
		}

		name := named.set + named.modifier
		if _, found := names[name]; found {
			reader.faults.add(DuplicateName, pointer, name)
		}

		names[name] = struct{}{}

		reader.checkOrdered(pointer, *item.Ref, named)
		reader.order = append(reader.order, named)
	}
}

func (reader *documentReader) checkOrdered(pointer, text string, named reference) {
	_, isSet := reader.members.Sets[named.set]
	_, isModifier := reader.members.Modifiers[named.modifier]

	switch {
	case named.set != "" && !isSet, named.modifier != "" && !isModifier:
		reader.faults.add(InvalidReference, pointer, text)
	case named.set != "" && slices.ContainsFunc(reader.order, func(before reference) bool {
		return before.modifier != ""
	}):
		reader.faults.add(Unsupported, pointer, "set after a modifier")
	default:
	}
}

func (reader *documentReader) checkSet(pointer jsontext.Pointer, set setMembers) {
	reader.checkExtensions(pointer, set.Extensions)

	if set.Sources == nil {
		reader.faults.add(MissingMember, string(pointer), documentSources)
	}

	reader.checkSources(pointer.AppendToken(documentSources), set.Sources)
}

func (reader *documentReader) checkSource(pointer, text string, named reference) {
	_, isSet := reader.members.Sets[named.set]

	switch {
	case named.file == "" && !isSet:
		reader.faults.add(InvalidReference, pointer, text)
	case named.file == "":
		reader.faults.add(Unsupported, pointer, "set reference")
	case path.IsAbs(named.file), !fs.ValidPath(reader.locate(named.file)):
		reader.faults.add(Escape, pointer, text)
	default:
	}
}

func (reader *documentReader) checkSources(pointer jsontext.Pointer, sources []sourceMembers) {
	for index, source := range sources {
		position := string(pointer.AppendToken(strconv.Itoa(index)))

		if source.Ref == nil {
			reader.faults.add(Unsupported, position, "inline tokens")

			continue
		}

		if strings.HasPrefix(*source.Ref, "#"+string(modifiersPointer)+"/") {
			reader.faults.add(ModifierReference, position, *source.Ref)

			continue
		}

		named, valid := reader.readReference(position, source)
		if valid {
			reader.checkSource(position, *source.Ref, named)
		}
	}
}

func (reader *documentReader) checkUse() {
	for _, set := range sortedKeys(reader.members.Sets) {
		if !slices.Contains(reader.order, reference{set: set}) {
			reader.faults.add(
				Unsupported, string(setsPointer.AppendToken(set)), "set outside the order",
			)
		}
	}

	for _, declared := range sortedKeys(reader.members.Modifiers) {
		if !slices.Contains(reader.order, reference{modifier: declared}) {
			reader.faults.add(
				Unsupported,
				string(modifiersPointer.AppendToken(declared)),
				"modifier outside the order",
			)
		}
	}
}

func (reader *documentReader) locate(file string) string {
	return path.Join(path.Dir(reader.faults.file), file)
}

func (reader *documentReader) readReference(
	pointer string,
	source sourceMembers,
) (reference, bool) {
	if len(source.Rest) > 0 {
		reader.faults.add(Unsupported, pointer, "members beside $ref")
	}

	named, kind, detail := parseReference(*source.Ref)
	if kind != "" {
		reader.faults.add(kind, pointer, detail)
	}

	return named, kind == ""
}

func parsePointer(text, pointer string) (reference, Kind, string) {
	section, name, _ := strings.Cut(strings.TrimPrefix(pointer, "/"), "/")

	switch {
	case pointer != "" && !strings.HasPrefix(pointer, "/"), section == documentOrder:
		return reference{}, InvalidReference, text
	case strings.Contains(pointer, "~"):
		return reference{}, Unsupported, "escaped pointer"
	case name == "" || strings.Contains(name, "/"):
		return reference{}, Unsupported, documentPointer
	case section == documentSets:
		return reference{set: name}, "", ""
	case section == documentModifiers:
		return reference{modifier: name}, "", ""
	default:
		return reference{}, Unsupported, documentPointer
	}
}

func parseReference(text string) (reference, Kind, string) {
	address, err := url.Parse(text)

	switch {
	case err != nil:
		return reference{}, InvalidReference, text
	case address.Scheme != "", address.Host != "", address.RawQuery != "":
		return reference{}, Unsupported, "address"
	case strings.HasPrefix(text, "#"):
		return parsePointer(text, address.Fragment)
	case strings.Contains(text, "#"):
		return reference{}, Unsupported, "fragment"
	case address.Path == "":
		return reference{}, InvalidReference, text
	default:
		return reference{file: address.Path}, "", ""
	}
}

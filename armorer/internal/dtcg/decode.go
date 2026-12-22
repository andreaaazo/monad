// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"maps"
	"slices"
)

var errNull = errors.New("null is not a value here")

type faults struct {
	file string
	list []*Error
}

func (all *faults) add(kind Kind, path, detail string) {
	all.list = append(all.list, &Error{Kind: kind, File: all.file, Path: path, Detail: detail})
}

func (all *faults) first() error {
	if len(all.list) == 0 {
		return nil
	}

	return slices.MinFunc(all.list, func(left, right *Error) int {
		return cmp.Compare(turn(left.Kind), turn(right.Kind))
	})
}

func decode(content []byte, target any) *Error {
	err := json.Unmarshal(
		content,
		target,
		json.RejectUnknownMembers(true),
		json.WithUnmarshalers(json.UnmarshalFromFunc(refuseNull)),
	)
	if err == nil {
		return nil
	}

	semantic, found := errors.AsType[*json.SemanticError](err)
	if !found {
		return &Error{Kind: Syntax, Err: err}
	}

	kind := MemberType
	if errors.Is(err, json.ErrUnknownName) {
		kind = UnknownMember
	}

	return &Error{
		Kind:   kind,
		Path:   string(semantic.JSONPointer.Parent()),
		Detail: semantic.JSONPointer.LastToken(),
		Err:    err,
	}
}

func refuseNull(decoder *jsontext.Decoder, _ any) error {
	if decoder.PeekKind() == jsontext.KindNull {
		return errNull
	}

	return errors.ErrUnsupported
}

func sortedKeys[Value any](values map[string]Value) []string {
	return slices.Sorted(maps.Keys(values))
}

func turn(kind Kind) int {
	if kind == Unsupported {
		return 1
	}

	if slices.Contains([]Kind{Escape, MissingType, Range}, kind) {
		return 2
	}

	return 0
}

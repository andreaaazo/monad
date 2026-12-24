// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package schema describes what a host file may say, as the ISO wrote it from
// the contract of the hosts.
//
//nolint:maintidx // The order of the fields is one comparison.
package schema

import (
	"cmp"
	"maps"
	"slices"
)

// Kinds of field.
const (
	Choice  Kind = "choice"
	Group   Kind = "group"
	List    Kind = "list"
	Switch  Kind = "switch"
	Table   Kind = "table"
	Text    Kind = "text"
	Variant Kind = "variant"
)

// Field is one field of a host file, with the fields inside it.
type Field struct {
	Fields      map[string]*Field `json:"fields"`
	Description string            `json:"description"`
	Kind        Kind              `json:"kind"`
	Pattern     string            `json:"pattern"`
	Values      []string          `json:"values"`
	Optional    bool              `json:"optional"`
	Required    bool              `json:"required"`
}

// Kind says how a field is asked.
type Kind string

// Names lists the fields inside this one in the order they are asked: those
// that may be left out come last.
func (field *Field) Names() []string {
	return slices.SortedFunc(maps.Keys(field.Fields), func(left, right string) int {
		return cmp.Or(
			cmp.Compare(rank(field.Fields[left]), rank(field.Fields[right])),
			cmp.Compare(left, right),
		)
	})
}

func rank(field *Field) int {
	if field.Optional {
		return 1
	}

	return 0
}

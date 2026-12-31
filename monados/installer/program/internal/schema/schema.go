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
	Worked  Kind = "worked"
)

// Field is one field of a host file, with the fields inside it.
type Field struct {
	Fields      map[string]*Field `json:"fields"`
	Description string            `json:"description"`
	Kind        Kind              `json:"kind"`
	Pattern     string            `json:"pattern"`
	NotYet      []string          `json:"notYet"`
	Values      []string          `json:"values"`
	Optional    bool              `json:"optional"`
	Required    bool              `json:"required"`
}

// Kind says how a field is asked.
type Kind string

// Installs says whether the installer can install a role: a list it cannot read has none.
func (field *Field) Installs(role string) bool {
	if field == nil || field.Fields["role"] == nil {
		return false
	}

	return field.Fields["role"].Fields[role] != nil
}

// Later lists the roles that a host may have, and that the installer cannot
// install yet.
func (field *Field) Later() []string {
	if role, known := field.Fields["role"]; known {
		return role.NotYet
	}

	return nil
}

// Names lists the fields inside this one: those that may be left out come last.
func (field *Field) Names() []string {
	return slices.SortedFunc(maps.Keys(field.Fields), func(left, right string) int {
		return cmp.Or(
			cmp.Compare(rank(field.Fields[left]), rank(field.Fields[right])),
			cmp.Compare(left, right),
		)
	})
}

// Role gives the name of the role that a host file has, or no name.
func Role(host map[string]any) string {
	if roles, hasRoles := host["role"].(map[string]any); hasRoles {
		for _, role := range slices.Sorted(maps.Keys(roles)) {
			if _, isGroup := roles[role].(map[string]any); isGroup {
				return role
			}
		}
	}

	return ""
}

func rank(field *Field) int {
	if field.Optional {
		return 1
	}

	return 0
}

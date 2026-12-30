// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The text of an error stays in one place.
package dtcg

// Kind names the rule that a document, a token file or an input breaks.
type Kind string

// The kinds, one per rule.
const (
	ContextCount      Kind = "ContextCount"
	Cycle             Kind = "Cycle"
	DefaultOutside    Kind = "DefaultOutside"
	DuplicateName     Kind = "DuplicateName"
	EmptyOrder        Kind = "EmptyOrder"
	Escape            Kind = "Escape"
	InvalidAlias      Kind = "InvalidAlias"
	InvalidName       Kind = "InvalidName"
	InvalidReference  Kind = "InvalidReference"
	InvalidType       Kind = "InvalidType"
	InvalidValue      Kind = "InvalidValue"
	MemberType        Kind = "MemberType"
	MissingInput      Kind = "MissingInput"
	MissingMember     Kind = "MissingMember"
	MissingTarget     Kind = "MissingTarget"
	MissingType       Kind = "MissingType"
	ModifierReference Kind = "ModifierReference"
	Range             Kind = "Range"
	Read              Kind = "Read"
	Schema            Kind = "Schema"
	Syntax            Kind = "Syntax"
	TokenAndGroup     Kind = "TokenAndGroup"
	TypeMismatch      Kind = "TypeMismatch"
	UnknownContext    Kind = "UnknownContext"
	UnknownInput      Kind = "UnknownInput"
	UnknownMember     Kind = "UnknownMember"
	Unsupported       Kind = "Unsupported"
	Version           Kind = "Version"
)

// Error is every refusal of this package, inside the choice that Permutations names. Path is the
// path of a token in a token file, with the part of its value when it has parts, the name of a
// modifier for an input, and a JSON pointer in the resolver document. Detail is what breaks the
// rule: for Unsupported, the name of the feature, or the number of an alpha.
type Error struct {
	Err    error
	Kind   Kind
	File   string
	Path   string
	Detail string
}

// Error describes the refusal on one line.
func (refusal *Error) Error() string {
	text := "dtcg: " + string(refusal.Kind)

	if refusal.File != "" {
		text += " in " + refusal.File
	}

	if refusal.Path != "" {
		text += " at " + refusal.Path
	}

	if refusal.Detail != "" {
		text += ": " + refusal.Detail
	}

	if refusal.Err != nil {
		text += ": " + refusal.Err.Error()
	}

	return text
}

// Unwrap returns the cause, when another package gave one.
func (refusal *Error) Unwrap() error {
	return refusal.Err
}

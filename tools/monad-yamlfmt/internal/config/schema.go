// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package config defines and validates the composite formatter schema.
package config

const supportedVersion = 2

// Config is the root composite formatter schema.
type Config struct {
	Rules   RulesConfig `yaml:"rules"`
	Version int         `yaml:"version"`
}

// RulesConfig combines upstream yamlfmt rules and custom transformations.
type RulesConfig struct {
	YAMLFmt YAMLFmtRulesConfig `yaml:",inline"`
	Custom  CustomRulesConfig  `yaml:",inline"`
}

// YAMLFmtRulesConfig defines the supported Google yamlfmt contract.
type YAMLFmtRulesConfig struct {
	ForceArrayStyle string `yaml:"force_array_style"`
	ForceQuoteStyle string `yaml:"force_quote_style"`
	LineEnding      string `yaml:"line_ending"`
	Type            string `yaml:"type"`

	ArrayIndent     int `yaml:"array_indent"`
	Indent          int `yaml:"indent"`
	MaxLineLength   int `yaml:"max_line_length"`
	PadLineComments int `yaml:"pad_line_comments"`

	DisableAliasKeyCorrection bool `yaml:"disable_alias_key_correction"`
	DisallowAnchors           bool `yaml:"disallow_anchors"`
	DropMergeTag              bool `yaml:"drop_merge_tag"`
	EOFNewline                bool `yaml:"eof_newline"`
	IncludeDocumentStart      bool `yaml:"include_document_start"`
	IndentRootArray           bool `yaml:"indent_root_array"`
	IndentlessArrays          bool `yaml:"indentless_arrays"`
	RetainLineBreaks          bool `yaml:"retain_line_breaks"`
	RetainLineBreaksSingle    bool `yaml:"retain_line_breaks_single"`
	ScanFoldedAsLiteral       bool `yaml:"scan_folded_as_literal"`
	StripDirectives           bool `yaml:"strip_directives"`
	TrimTrailingWhitespace    bool `yaml:"trim_trailing_whitespace"`
}

// CustomRulesConfig selects the formatter-specific transformations.
type CustomRulesConfig struct {
	DocumentEnd   bool `yaml:"document_end"`
	EmptyValues   bool `yaml:"empty_values"`
	KeyOrdering   bool `yaml:"key_ordering"`
	QuotedStrings bool `yaml:"quoted_strings"`
	ScalarLayout  bool `yaml:"scalar_layout"`
}

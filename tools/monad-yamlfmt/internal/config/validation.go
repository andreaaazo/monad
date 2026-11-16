// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Schema invariants remain explicit and exhaustive.
package config

import (
	"errors"
	"fmt"
)

const (
	expectedArrayStyle = "block"
	expectedLineEnding = "lf"
	expectedQuoteStyle = "double"
	expectedType       = "basic"
)

var (
	errArrayIndent = errors.New(
		"configuration: rules.array_indent must be greater than zero",
	)
	errDocumentEnd = errors.New(
		"configuration: rules.document_end must be true",
	)
	errEOFNewline = errors.New(
		"configuration: rules.eof_newline must be true",
	)
	errForceArrayStyle = errors.New(
		"configuration: rules.force_array_style must be block",
	)
	errForceQuoteStyle = errors.New(
		"configuration: rules.force_quote_style must be double",
	)
	errIncludeDocumentStart = errors.New(
		"configuration: rules.include_document_start must be true",
	)
	errIndent = errors.New(
		"configuration: rules.indent must be greater than zero",
	)
	errLineEnding = errors.New(
		"configuration: rules.line_ending must be lf",
	)
	errMaxLineLength = errors.New(
		"configuration: rules.max_line_length must be greater than zero",
	)
	errNilConfig       = errors.New("configuration: schema is nil")
	errPadLineComments = errors.New(
		"configuration: rules.pad_line_comments must be at least one",
	)
	errScalarLayoutConflict = errors.New(
		"configuration: rules.scan_folded_as_literal must be false when rules.scalar_layout is true",
	)
	errTrimTrailingWhitespace = errors.New(
		"configuration: rules.trim_trailing_whitespace must be true",
	)
	errType    = errors.New("configuration: rules.type must be basic")
	errVersion = errors.New("configuration: unsupported version")
)

// Validate enforces every invariant required by formatter stages.
func (configuration *Config) Validate() error {
	if configuration == nil {
		return errNilConfig
	}

	return errors.Join(
		validateVersion(configuration.Version),
		validateYAMLFmtRules(&configuration.Rules.YAMLFmt),
		validateCustomRules(&configuration.Rules.Custom),
		validateCrossRules(&configuration.Rules),
	)
}

func require(condition bool, violation error) error {
	if !condition {
		return violation
	}

	return nil
}

func validateCrossRules(rules *RulesConfig) error {
	compatible := !rules.Custom.ScalarLayout || !rules.YAMLFmt.ScanFoldedAsLiteral
	if violation := require(compatible, errScalarLayoutConflict); violation != nil {
		return fmt.Errorf("validate cross-rule constraints: %w", violation)
	}

	return nil
}

func validateCustomRules(rules *CustomRulesConfig) error {
	if violation := require(rules.DocumentEnd, errDocumentEnd); violation != nil {
		return fmt.Errorf("validate custom rules: %w", violation)
	}

	return nil
}

func validateYAMLFmtIdentity(rules *YAMLFmtRulesConfig) error {
	return errors.Join(
		require(rules.LineEnding == expectedLineEnding, errLineEnding),
		require(rules.Type == expectedType, errType),
	)
}

func validateYAMLFmtLayout(rules *YAMLFmtRulesConfig) error {
	return errors.Join(
		require(rules.Indent > 0, errIndent),
		require(rules.ArrayIndent > 0, errArrayIndent),
		require(rules.MaxLineLength > 0, errMaxLineLength),
		require(rules.PadLineComments >= 1, errPadLineComments),
	)
}

func validateYAMLFmtOutput(rules *YAMLFmtRulesConfig) error {
	return errors.Join(
		require(rules.ForceArrayStyle == expectedArrayStyle, errForceArrayStyle),
		require(rules.ForceQuoteStyle == expectedQuoteStyle, errForceQuoteStyle),
		require(rules.IncludeDocumentStart, errIncludeDocumentStart),
		require(rules.EOFNewline, errEOFNewline),
		require(rules.TrimTrailingWhitespace, errTrimTrailingWhitespace),
	)
}

func validateYAMLFmtRules(rules *YAMLFmtRulesConfig) error {
	return errors.Join(
		validateYAMLFmtIdentity(rules),
		validateYAMLFmtLayout(rules),
		validateYAMLFmtOutput(rules),
	)
}

func validateVersion(version int) error {
	if version != supportedVersion {
		return fmt.Errorf(
			"%w: expected %d, got %d",
			errVersion,
			supportedVersion,
			version,
		)
	}

	return nil
}

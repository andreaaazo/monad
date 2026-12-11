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
		"configuration: rules.scan_folded_as_literal must be false " +
			"when rules.scalar_layout is true",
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

func validateCrossRules(rules *RulesConfig) error {
	if rules.Custom.ScalarLayout && rules.YAMLFmt.ScanFoldedAsLiteral {
		return fmt.Errorf("validate cross-rule constraints: %w", errScalarLayoutConflict)
	}

	return nil
}

func validateCustomRules(rules *CustomRulesConfig) error {
	if !rules.DocumentEnd {
		return fmt.Errorf("validate custom rules: %w", errDocumentEnd)
	}

	return nil
}

func validateYAMLFmtIdentity(rules *YAMLFmtRulesConfig) error {
	var violations []error
	if rules.LineEnding != expectedLineEnding {
		violations = append(violations, errLineEnding)
	}

	if rules.Type != expectedType {
		violations = append(violations, errType)
	}

	return errors.Join(violations...)
}

func validateYAMLFmtLayout(rules *YAMLFmtRulesConfig) error {
	var violations []error
	if rules.Indent <= 0 {
		violations = append(violations, errIndent)
	}

	if rules.ArrayIndent <= 0 {
		violations = append(violations, errArrayIndent)
	}

	if rules.MaxLineLength <= 0 {
		violations = append(violations, errMaxLineLength)
	}

	if rules.PadLineComments < 1 {
		violations = append(violations, errPadLineComments)
	}

	return errors.Join(violations...)
}

func validateYAMLFmtOutput(rules *YAMLFmtRulesConfig) error {
	var violations []error
	if rules.ForceArrayStyle != expectedArrayStyle {
		violations = append(violations, errForceArrayStyle)
	}

	if rules.ForceQuoteStyle != expectedQuoteStyle {
		violations = append(violations, errForceQuoteStyle)
	}

	if !rules.IncludeDocumentStart {
		violations = append(violations, errIncludeDocumentStart)
	}

	if !rules.EOFNewline {
		violations = append(violations, errEOFNewline)
	}

	if !rules.TrimTrailingWhitespace {
		violations = append(violations, errTrimTrailingWhitespace)
	}

	return errors.Join(violations...)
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

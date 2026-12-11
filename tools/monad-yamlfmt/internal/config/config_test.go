// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const validConfigurationYAML = `---
rules:
  array_indent: 2
  document_end: true
  eof_newline: true
  force_array_style: block
  force_quote_style: double
  include_document_start: true
  indent: 2
  line_ending: lf
  max_line_length: 80
  pad_line_comments: 1
  scan_folded_as_literal: false
  trim_trailing_whitespace: true
  type: basic
version: 2
...
`

type documentCase struct {
	name    string
	content string
	want    string
}

type validationCase struct {
	mutate func(*Config)
	target error
	name   string
}

type configFixture struct{}

func (configFixture) clone(source *Config) *Config {
	cloned := *source

	return &cloned
}

func (fixture configFixture) invalidCases() []validationCase {
	return slices.Concat(fixture.invalidSchemaCases(), fixture.invalidFormatterCases())
}

func (configFixture) invalidDocuments() []documentCase {
	return []documentCase{
		{name: "empty", content: "", want: "decode primary document"},
		{name: "malformed primary", content: "version: [", want: "decode primary document"},
		{
			name: "unknown field",
			content: strings.Replace(
				validConfigurationYAML,
				"version: 2\n...",
				"version: 2\nunknown: true\n...",
				1,
			),
			want: "field unknown not found",
		},
		{
			name: "removed files section",
			content: strings.Replace(
				validConfigurationYAML,
				"rules:",
				"files:\n  extensions: [.yml]\nrules:",
				1,
			),
			want: "field files not found",
		},
		{
			name:    "previous version",
			content: strings.Replace(validConfigurationYAML, "version: 2", "version: 1", 1),
			want:    errVersion.Error(),
		},
		{
			name:    "multiple documents",
			content: validConfigurationYAML + "---\nvalue: second\n",
			want:    errMultipleDocuments.Error(),
		},
		{
			name:    "malformed trailing document",
			content: validConfigurationYAML + "---\n[\n",
			want:    "inspect trailing document",
		},
		{
			name:    "invalid schema",
			content: strings.Replace(validConfigurationYAML, "version: 2", "version: 9", 1),
			want:    errVersion.Error(),
		},
	}
}

func (configFixture) invalidFormatterCases() []validationCase {
	return []validationCase{
		{
			name:   "line ending",
			target: errLineEnding,
			mutate: func(value *Config) { value.Rules.YAMLFmt.LineEnding = "crlf" },
		},
		{
			name:   "formatter type",
			target: errType,
			mutate: func(value *Config) { value.Rules.YAMLFmt.Type = "unknown" },
		},
		{
			name:   "indent",
			target: errIndent,
			mutate: func(value *Config) { value.Rules.YAMLFmt.Indent = 0 },
		},
		{
			name:   "array indent",
			target: errArrayIndent,
			mutate: func(value *Config) { value.Rules.YAMLFmt.ArrayIndent = 0 },
		},
		{
			name:   "line length",
			target: errMaxLineLength,
			mutate: func(value *Config) { value.Rules.YAMLFmt.MaxLineLength = 0 },
		},
		{
			name:   "comment padding",
			target: errPadLineComments,
			mutate: func(value *Config) { value.Rules.YAMLFmt.PadLineComments = 0 },
		},
		{
			name:   "array style",
			target: errForceArrayStyle,
			mutate: func(value *Config) { value.Rules.YAMLFmt.ForceArrayStyle = "flow" },
		},
		{
			name:   "quote style",
			target: errForceQuoteStyle,
			mutate: func(value *Config) { value.Rules.YAMLFmt.ForceQuoteStyle = "single" },
		},
		{
			name:   "document start",
			target: errIncludeDocumentStart,
			mutate: func(value *Config) { value.Rules.YAMLFmt.IncludeDocumentStart = false },
		},
		{
			name:   "EOF newline",
			target: errEOFNewline,
			mutate: func(value *Config) { value.Rules.YAMLFmt.EOFNewline = false },
		},
		{
			name:   "trailing whitespace",
			target: errTrimTrailingWhitespace,
			mutate: func(value *Config) { value.Rules.YAMLFmt.TrimTrailingWhitespace = false },
		},
	}
}

func (configFixture) invalidSchemaCases() []validationCase {
	return []validationCase{
		{
			name:   "previous version",
			target: errVersion,
			mutate: func(value *Config) { value.Version = 1 },
		},
		{
			name:   "future version",
			target: errVersion,
			mutate: func(value *Config) { value.Version = 3 },
		},
		{
			name:   "document end",
			target: errDocumentEnd,
			mutate: func(value *Config) { value.Rules.Custom.DocumentEnd = false },
		},
		{
			name:   "scalar layout conflict",
			target: errScalarLayoutConflict,
			mutate: func(value *Config) {
				value.Rules.Custom.ScalarLayout = true
				value.Rules.YAMLFmt.ScanFoldedAsLiteral = true
			},
		},
	}
}

func (configFixture) valid() *Config {
	return &Config{
		Version: supportedVersion,
		Rules: RulesConfig{
			YAMLFmt: YAMLFmtRulesConfig{
				ArrayIndent:            2,
				EOFNewline:             true,
				ForceArrayStyle:        expectedArrayStyle,
				ForceQuoteStyle:        expectedQuoteStyle,
				IncludeDocumentStart:   true,
				Indent:                 2,
				LineEnding:             expectedLineEnding,
				MaxLineLength:          80,
				PadLineComments:        1,
				TrimTrailingWhitespace: true,
				Type:                   expectedType,
			},
			Custom: CustomRulesConfig{DocumentEnd: true},
		},
	}
}

func TestConfigValidateAcceptsCompleteSchema(t *testing.T) {
	t.Parallel()

	if validationErr := (configFixture{}).valid().Validate(); validationErr != nil {
		t.Fatalf("Validate() error = %v", validationErr)
	}
}

func TestConfigValidateRejectsNilSchema(t *testing.T) {
	t.Parallel()

	var configuration *Config
	if validationErr := configuration.Validate(); !errors.Is(validationErr, errNilConfig) {
		t.Errorf("Validate() error = %v", validationErr)
	}
}

func TestConfigValidateEnforcesEveryInvariant(t *testing.T) {
	t.Parallel()

	fixture := configFixture{}
	for _, testCase := range fixture.invalidCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			configuration := fixture.clone(fixture.valid())
			testCase.mutate(configuration)
			validationErr := configuration.Validate()
			if !errors.Is(validationErr, testCase.target) {
				t.Errorf("Validate() error = %v, want target %v", validationErr, testCase.target)
			}
		})
	}
}

func TestConfigValidateAggregatesIndependentViolations(t *testing.T) {
	t.Parallel()

	configuration := &Config{}
	validationErr := configuration.Validate()
	for _, target := range []error{errVersion, errIndent, errDocumentEnd} {
		if !errors.Is(validationErr, target) {
			t.Errorf("Validate() error = %v, want target %v", validationErr, target)
		}
	}
}

func TestLoadReadsStrictValidatedConfiguration(t *testing.T) {
	t.Parallel()

	path := writeConfigurationFixture(t, validConfigurationYAML)
	configuration, loadErr := Load(path)
	if loadErr != nil {
		t.Fatalf("Load() error = %v", loadErr)
	}
	if configuration.Version != supportedVersion {
		t.Errorf("Version = %d, want %d", configuration.Version, supportedVersion)
	}
	if configuration.Rules.YAMLFmt.Indent != 2 {
		t.Errorf("Indent = %d, want 2", configuration.Rules.YAMLFmt.Indent)
	}
}

func TestLoadRejectsInvalidDocuments(t *testing.T) {
	t.Parallel()

	for _, testCase := range (configFixture{}).invalidDocuments() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, loadErr := Load(writeConfigurationFixture(t, testCase.content))
			if loadErr == nil || !strings.Contains(loadErr.Error(), testCase.want) {
				t.Errorf("Load() error = %v, want substring %q", loadErr, testCase.want)
			}
		})
	}
}

func TestLoadReportsReadFailure(t *testing.T) {
	t.Parallel()

	missingPath := filepath.Join(t.TempDir(), "missing.yml")
	_, loadErr := Load(missingPath)
	if loadErr == nil || !strings.Contains(loadErr.Error(), "read configuration") {
		t.Errorf("Load() error = %v", loadErr)
	}
}

func writeConfigurationFixture(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "configuration.yml")
	if writeErr := os.WriteFile(path, []byte(content), 0o600); writeErr != nil {
		t.Fatalf("WriteFile() error = %v", writeErr)
	}

	return path
}

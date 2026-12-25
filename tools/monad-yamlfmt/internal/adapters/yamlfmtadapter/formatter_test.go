// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package yamlfmtadapter

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"
)

var errTestDelegateFailure = errors.New("delegate failure")

type delegateStub struct {
	format func([]byte) ([]byte, error)
}

func (delegateStub) ConfigMap() (map[string]any, error) {
	return make(map[string]any), nil
}

func (stub delegateStub) Format(source []byte) ([]byte, error) {
	result, formatErr := stub.format(source)
	if formatErr != nil {
		return nil, fmt.Errorf("format delegate fixture: %w", formatErr)
	}

	return result, nil
}

func (delegateStub) Type() string {
	return "stub"
}

func TestNewRejectsNilRules(t *testing.T) {
	t.Parallel()

	_, creationErr := New(nil)
	if !errors.Is(creationErr, errNilRules) {
		t.Errorf("New(nil) error = %v", creationErr)
	}
}

func TestNewBuildsWorkingBasicFormatter(t *testing.T) {
	t.Parallel()

	formatter, creationErr := New(validRules())
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	result, formatErr := formatter.Format(context.Background(), []byte("key:   value\n"))
	if formatErr != nil {
		t.Fatalf("Format() error = %v", formatErr)
	}
	if !strings.Contains(string(result), "key: value") {
		t.Errorf("Format() = %q", result)
	}
}

func TestFormatTrimsSpacesAndKeepsTheLastLineBreak(t *testing.T) {
	t.Parallel()

	formatter, creationErr := New(validRules())
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "last break", source: "a: |\n  one\n", want: "---\na: |\n  one\n"},
		{name: "no last break", source: "a: |\n  one", want: "---\na: |-\n  one\n"},
		{name: "spaces", source: "a: |  \n  one\n  \n  two\n", want: "---\na: |\n  one\n\n  two\n"},
		{name: "CRLF", source: "a: |  \r\n  one  \r\n", want: "---\na: |\n  one\n"},
	}
	for _, testCase := range testCases {
		result, formatErr := formatter.Format(t.Context(), []byte(testCase.source))
		if formatErr != nil {
			t.Fatalf("Format() %s error = %v", testCase.name, formatErr)
		}
		if string(result) != testCase.want {
			t.Errorf("Format() %s = %q, want %q", testCase.name, result, testCase.want)
		}
	}
}

func TestFormatLeavesLongLinesToTheScalarLayout(t *testing.T) {
	t.Parallel()

	formatter, creationErr := New(validRules())
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	source := "---\na: >\n  " + strings.Repeat("word ", 16) + "end\n"
	result, formatErr := formatter.Format(t.Context(), []byte(source))
	if formatErr != nil || string(result) != source {
		t.Errorf("Format() = %q, error %v, want %q", result, formatErr, source)
	}
}

func TestFormatRejectsCancellationBeforeDelegate(t *testing.T) {
	t.Parallel()

	called := false
	formatter := &Formatter{delegate: delegateStub{format: func(source []byte) ([]byte, error) {
		called = true

		return source, nil
	}}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, formatErr := formatter.Format(ctx, []byte("value"))
	if !errors.Is(formatErr, context.Canceled) || called {
		t.Errorf("Format() error = %v, delegate called = %t", formatErr, called)
	}
}

func TestFormatChecksCancellationAfterDelegate(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	formatter := &Formatter{delegate: delegateStub{format: func(source []byte) ([]byte, error) {
		cancel()

		return source, nil
	}}}
	_, formatErr := formatter.Format(ctx, []byte("value"))
	if !errors.Is(formatErr, context.Canceled) {
		t.Errorf("Format() error = %v", formatErr)
	}
}

func TestFormatPropagatesDelegateFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		format func([]byte) ([]byte, error)
		target error
		name   string
	}{
		{
			name:   "error",
			format: func([]byte) ([]byte, error) { return nil, errTestDelegateFailure },
			target: errTestDelegateFailure,
		},
		{
			name:   "nil output",
			format: func([]byte) ([]byte, error) { return nil, nil },
			target: errNilOutput,
		},
	}
	for _, testCase := range testCases {
		formatter := &Formatter{delegate: delegateStub{format: testCase.format}}
		_, formatErr := formatter.Format(context.Background(), []byte("value"))
		if !errors.Is(formatErr, testCase.target) {
			t.Errorf("Format() %s error = %v", testCase.name, formatErr)
		}
	}
}

func TestSettingsFromRulesMapsEverySupportedField(t *testing.T) {
	t.Parallel()

	rules := validRules()
	rules.DisableAliasKeyCorrection = true
	rules.DisallowAnchors = true
	rules.DropMergeTag = true
	rules.IndentRootArray = true
	rules.IndentlessArrays = true
	rules.RetainLineBreaks = true
	rules.RetainLineBreaksSingle = true
	rules.StripDirectives = true

	want := map[string]any{
		"array_indent": 2, "disable_alias_key_correction": true,
		"disallow_anchors": true, "drop_merge_tag": true, "eof_newline": true,
		"force_array_style": "block", "force_quote_style": "double",
		"include_document_start": true, "indent": 2, "indent_root_array": true,
		"indentless_arrays": true, "line_ending": "lf",
		"pad_line_comments": 1, "retain_line_breaks": true,
		"retain_line_breaks_single": true, "scan_folded_as_literal": true,
		"strip_directives": true,
	}
	if got := settingsFromRules(rules); !reflect.DeepEqual(got, want) {
		t.Errorf("settingsFromRules() = %#v, want %#v", got, want)
	}
}

func validRules() *config.YAMLFmtRulesConfig {
	return &config.YAMLFmtRulesConfig{
		ArrayIndent:            2,
		EOFNewline:             true,
		ForceArrayStyle:        "block",
		ForceQuoteStyle:        "double",
		IncludeDocumentStart:   true,
		Indent:                 2,
		LineEnding:             "lf",
		MaxLineLength:          80,
		PadLineComments:        1,
		ScanFoldedAsLiteral:    true,
		TrimTrailingWhitespace: true,
		Type:                   "basic",
	}
}

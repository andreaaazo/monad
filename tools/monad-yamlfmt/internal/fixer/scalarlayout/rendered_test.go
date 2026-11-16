// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and local fixtures are the executable specification; production metrics do not improve them.
package scalarlayout

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

var errTestRenderedViolation = errors.New("violation")

func TestRenderedFixerRewritesSupportedFoldedSections(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "empty", source: "", want: ""},
		{name: "ordinary content", source: "---\nkey: value\n", want: "---\nkey: value\n"},
		{name: "mapping", source: "message: >-\n  one two three four\nnext: value\n", want: "message: >-\n  one two\n  three four\nnext: value\n"},
		{name: "sequence scalar", source: "- >-\n  one two three four\n", want: "- >-\n    one two\n    three\n    four\n"},
		{name: "mapping in sequence", source: "- message: > # note\n    one two three four\n", want: "- message: > # note\n    one two\n    three\n    four\n"},
		{name: "no trailing newline", source: "message: >-\n  one two three four", want: "message: >-\n  one two\n  three four"},
	}

	fixer := NewRendered(12, 2)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result, applyErr := fixer.Apply(context.Background(), []byte(testCase.source))
			if applyErr != nil {
				t.Fatalf("Apply() error = %v", applyErr)
			}
			if string(result) != testCase.want {
				t.Errorf("Apply() = %q, want %q", result, testCase.want)
			}
		})
	}
	if fixer.Name() != "scalar-layout" {
		t.Errorf("Name() = %q", fixer.Name())
	}
}

func TestRenderedFixerRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		target   error
		source   []byte
		fixer    RenderedFixer
		canceled bool
	}{
		{name: "invalid indent", fixer: NewRendered(80, 0), target: errInvalidIndent},
		{name: "invalid width", fixer: NewRendered(0, 2), target: errInvalidMaximumWidth},
		{name: "CRLF", fixer: NewRendered(80, 2), source: []byte("a\r\n"), target: errUnsupportedLineEnding},
		{name: "canceled", fixer: NewRendered(80, 2), target: context.Canceled, canceled: true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := testContext(testCase.canceled)
			_, applyErr := testCase.fixer.Apply(ctx, testCase.source)
			if !errors.Is(applyErr, testCase.target) {
				t.Errorf("Apply() error = %v, want target %v", applyErr, testCase.target)
			}
		})
	}
}

func TestRewriteLinesReportsMidStreamCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, rewriteErr := NewRendered(80, 2).rewriteLines(ctx, []string{"value"})
	if !errors.Is(rewriteErr, context.Canceled) {
		t.Errorf("rewriteLines() error = %v", rewriteErr)
	}
}

func TestFoldedContentDiscoveryStopsAtStructuralBoundary(t *testing.T) {
	t.Parallel()

	lines := []string{"header: >", "  first", "", "  second", "next: value", "\tinvalid"}
	if got := foldedContentEnd(lines, 1, 0); got != 4 {
		t.Errorf("foldedContentEnd() = %d, want 4", got)
	}
	if got := foldedContentEnd(lines, 5, 0); got != 5 {
		t.Errorf("foldedContentEnd(tab) = %d, want 5", got)
	}
}

func TestFoldedFragmentsRequireConsistentSafeIndentation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content []string
		valid   bool
	}{
		{name: "valid", content: []string{"  one two", "  three four"}, valid: true},
		{name: "empty", content: nil},
		{name: "blank", content: []string{"  "}},
		{name: "not indented", content: []string{"value"}},
		{name: "tab", content: []string{"\tvalue"}},
		{name: "inconsistent", content: []string{"  one", "    two"}},
		{name: "unsafe spaces", content: []string{"  one  two"}},
	}
	for _, testCase := range testCases {
		_, valid := foldedFragments(testCase.content, 0)
		if valid != testCase.valid {
			t.Errorf("%s: foldedFragments() valid = %t", testCase.name, valid)
		}
	}
}

func TestHeaderParsingRecognizesSupportedForms(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		line     string
		indent   int
		sequence bool
		found    bool
	}{
		{line: "key: >", found: true},
		{line: "  key: >- # comment", indent: 2, found: true},
		{line: "- >+", sequence: true, found: true},
		{line: "- key: >", sequence: true, found: true},
		{line: "key: |"},
		{line: "ordinary"},
		{line: "\tkey: >"},
	}
	for _, testCase := range testCases {
		header, found := parseFoldedHeader(testCase.line)
		if found != testCase.found || header.indent != testCase.indent || header.sequence != testCase.sequence {
			t.Errorf("parseFoldedHeader(%q) = %#v, %t", testCase.line, header, found)
		}
	}
}

func TestRenderedDocumentHelpers(t *testing.T) {
	t.Parallel()

	if got := indentLines([]string{"one", "two"}, 2); !reflect.DeepEqual(got, []string{"  one", "  two"}) {
		t.Errorf("indentLines() = %#v", got)
	}
	document := newRenderedDocument([]byte("one\n"))
	if !document.trailingNewline || !reflect.DeepEqual(document.lines, []string{"one"}) {
		t.Errorf("newRenderedDocument() = %#v", document)
	}
}

func TestRenderedIndicatorAndIndentHelpers(t *testing.T) {
	t.Parallel()

	if !isFoldedIndicator(">") || !isFoldedIndicator(">- # comment") || isFoldedIndicator("|") {
		t.Error("isFoldedIndicator() classification mismatch")
	}
	if indent, tab := leadingIndent("  \tvalue"); indent != 2 || !tab {
		t.Errorf("leadingIndent(tab) = %d, %t", indent, tab)
	}
	if indent, tab := leadingIndent("   "); indent != 3 || tab {
		t.Errorf("leadingIndent(spaces) = %d, %t", indent, tab)
	}
}

func TestWrappingEnforcesWidthAndSingleSpacing(t *testing.T) {
	t.Parallel()

	lines, wrapped := wrapSingleSpaced("one two three", 7)
	if !wrapped || !reflect.DeepEqual(lines, []string{"one two", "three"}) {
		t.Errorf("wrapSingleSpaced() = %#v, %t", lines, wrapped)
	}
	for _, value := range []string{"", " one", "one  two", "one\ttwo"} {
		if _, valid := wrapSingleSpaced(value, 8); valid {
			t.Errorf("wrapSingleSpaced(%q) accepted", value)
		}
	}
	if _, valid := wrapSingleSpaced("one two", 0); valid {
		t.Error("non-positive width accepted")
	}
}

func TestSectionAndValidationHelpers(t *testing.T) {
	t.Parallel()

	original := []string{"  original"}
	rewritten := []string{"  rewritten"}
	if got := renderSection("key: >", original, rewritten, true); !reflect.DeepEqual(got, []string{"key: >", "  rewritten"}) {
		t.Errorf("renderSection(changed) = %#v", got)
	}
	if got := renderSection("key: >", original, rewritten, false); !reflect.DeepEqual(got, []string{"key: >", "  original"}) {
		t.Errorf("renderSection(unchanged) = %#v", got)
	}
	if requireErr := requireRendered(true, errTestRenderedViolation); requireErr != nil {
		t.Errorf("requireRendered(true) error = %v", requireErr)
	}
	if requireErr := requireRendered(false, errTestRenderedViolation); !errors.Is(requireErr, errTestRenderedViolation) {
		t.Errorf("requireRendered(false) error = %v", requireErr)
	}
	if lines, valid := appendFinalLine([]string{"one"}, ""); !valid || !reflect.DeepEqual(lines, []string{"one"}) {
		t.Errorf("appendFinalLine(existing) = %#v, %t", lines, valid)
	}
	if lines, valid := appendFinalLine(nil, ""); valid || lines != nil {
		t.Errorf("appendFinalLine(empty) = %#v, %t", lines, valid)
	}
}

func testContext(canceled bool) context.Context {
	if !canceled {
		return context.Background()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

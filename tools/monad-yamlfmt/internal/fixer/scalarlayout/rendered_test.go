// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package scalarlayout

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestRenderedFixerRewritesSupportedFoldedSections(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "empty", source: "", want: ""},
		{name: "ordinary content", source: "---\nkey: value\n", want: "---\nkey: value\n"},
		{
			name:   "mapping",
			source: "message: >-\n  one two three four\nnext: value\n",
			want:   "message: >-\n  one two\n  three four\nnext: value\n",
		},
		{
			name:   "sequence scalar",
			source: "- >-\n  one two three four\n",
			want:   "- >-\n    one two\n    three\n    four\n",
		},
		{
			name:   "mapping in sequence",
			source: "- message: > # note\n    one two three four\n",
			want:   "- message: > # note\n    one two\n    three\n    four\n",
		},
		{
			name:   "folded header inside a literal",
			source: "text: |\n  key: >-\n    one two three four\n",
			want:   "text: |\n  key: >-\n    one two three four\n",
		},
		{
			name:   "second document",
			source: "---\na: one\n---\nmessage: >-\n  one two three four\n",
			want:   "---\na: one\n---\nmessage: >-\n  one two\n  three four\n",
		},
		{
			name:   "no trailing newline",
			source: "message: >-\n  one two three four",
			want:   "message: >-\n  one two\n  three four",
		},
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
		{
			name:   "CRLF",
			fixer:  NewRendered(80, 2),
			source: []byte("a\r\n"),
			target: errUnsupportedLineEnding,
		},
		{name: "canceled", fixer: NewRendered(80, 2), target: context.Canceled, canceled: true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			if testCase.canceled {
				ctx = canceledContext()
			}
			_, applyErr := testCase.fixer.Apply(ctx, testCase.source)
			if !errors.Is(applyErr, testCase.target) {
				t.Errorf("Apply() error = %v, want target %v", applyErr, testCase.target)
			}
		})
	}
}

func TestRenderedFixerReportsMalformedYAML(t *testing.T) {
	t.Parallel()

	_, applyErr := NewRendered(80, 2).Apply(t.Context(), []byte("key: ["))
	if applyErr == nil || !strings.Contains(applyErr.Error(), "find folded scalars") {
		t.Errorf("Apply() error = %v", applyErr)
	}
}

func TestRewriteLinesReportsMidStreamCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, rewriteErr := NewRendered(80, 2).rewriteLines(ctx, []string{"value"}, nil)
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
		if found != testCase.found || header.indent != testCase.indent ||
			header.sequence != testCase.sequence {
			t.Errorf("parseFoldedHeader(%q) = %#v, %t", testCase.line, header, found)
		}
	}
}

func TestRenderedFixerHoldsAtTheEdgesOfItsSettings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
		width  int
		indent int
	}{
		{name: "a line break alone", source: "\n", want: "\n", width: 12, indent: 2},
		{
			name:   "an empty block before another",
			source: "first: >-\nmessage: >-\n  one two three four\n",
			want:   "first: >-\nmessage: >-\n  one two\n  three four\n",
			width:  12,
			indent: 2,
		},
		{
			name:   "an indent of one",
			source: "message: >-\n  one two three four\n",
			want:   "message: >-\n one two\n three four\n",
			width:  11,
			indent: 1,
		},
		{
			name:   "room for one letter",
			source: "message: >-\n  one two\n",
			want:   "message: >-\n  one\n  two\n",
			width:  3,
			indent: 2,
		},
		{
			name:   "no room after the indent",
			source: "message: >-\n  one two\n",
			want:   "message: >-\n  one two\n",
			width:  1,
			indent: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fixer := NewRendered(testCase.width, testCase.indent)
			result, applyErr := fixer.Apply(t.Context(), []byte(testCase.source))
			if applyErr != nil {
				t.Fatalf("Apply() error = %v", applyErr)
			}
			if string(result) != testCase.want {
				t.Errorf("Apply() = %q, want %q", result, testCase.want)
			}
		})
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

func TestSectionHelpers(t *testing.T) {
	t.Parallel()

	section := renderSection("key: >", []string{"  content"})
	if !reflect.DeepEqual(section, []string{"key: >", "  content"}) {
		t.Errorf("renderSection() = %#v", section)
	}
	lines, valid := appendFinalLine([]string{"one"}, "")
	if !valid || !reflect.DeepEqual(lines, []string{"one"}) {
		t.Errorf("appendFinalLine(existing) = %#v, %t", lines, valid)
	}
	lines, valid = appendFinalLine(nil, "")
	if valid || lines != nil {
		t.Errorf("appendFinalLine(empty) = %#v, %t", lines, valid)
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

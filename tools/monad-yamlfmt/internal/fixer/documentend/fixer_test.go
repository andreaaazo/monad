// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and local fixtures are the executable specification; production metrics do not improve them.
package documentend

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

var errTestViolation = errors.New("violation")

func TestApplyAddsAndNormalizesDocumentEndMarkers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "empty", source: "", want: ""},
		{name: "comment only", source: "# comment\n\n", want: "# comment\n\n"},
		{name: "single document", source: "---\nkey: value\n", want: "---\nkey: value\n...\n"},
		{name: "existing end", source: "---\nkey: value\n\n...\n", want: "---\nkey: value\n...\n"},
		{name: "implicit multi document end", source: "---\na: one\n---\nb: two\n", want: "---\na: one\n...\n---\nb: two\n...\n"},
		{name: "directive between documents", source: "%YAML 1.2\n---\na: one\n%TAG ! tag:example.com,2026:\n---\nb: two\n", want: "%YAML 1.2\n---\na: one\n...\n%TAG ! tag:example.com,2026:\n---\nb: two\n...\n"},
	}

	fixer := New()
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
	if fixer.Name() != "document_end" {
		t.Errorf("Name() = %q", fixer.Name())
	}
}

func TestApplyRejectsInvalidStreams(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		target   error
		source   []byte
		canceled bool
	}{
		{name: "canceled", source: []byte("---\n"), target: context.Canceled, canceled: true},
		{name: "CRLF", source: []byte("---\r\n"), target: errLineEndings},
		{name: "byte order mark", source: append([]byte{0xEF, 0xBB, 0xBF}, []byte("---\n")...), target: errByteOrderMark},
		{name: "content before start", source: []byte("key: value\n"), target: errContentOutsideDocument},
		{name: "unexpected end", source: []byte("...\n"), target: errUnexpectedEnd},
		{name: "directive without document", source: []byte("%YAML 1.2\n"), target: errDirectiveWithoutDocument},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := testContext(testCase.canceled)
			_, applyErr := New().Apply(ctx, testCase.source)
			if !errors.Is(applyErr, testCase.target) {
				t.Errorf("Apply() error = %v, want target %v", applyErr, testCase.target)
			}
		})
	}
}

func TestStreamEditorReportsCancellationDuringProcessing(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	editor := streamEditor{}
	processErr := editor.process(ctx, []string{"---"})
	if !errors.Is(processErr, context.Canceled) {
		t.Errorf("process() error = %v", processErr)
	}
}

func TestLineClassificationHelpers(t *testing.T) {
	t.Parallel()

	if hasContent("  # comment") || hasContent(" \t") || !hasContent(" key: value") {
		t.Error("hasContent() classification mismatch")
	}
	for _, indicator := range []string{"---", "--- # document", "---\tcomment"} {
		if !hasIndicator(indicator, documentStartMarker) {
			t.Errorf("hasIndicator(%q) = false", indicator)
		}
	}
	if hasIndicator("----", documentStartMarker) || hasIndicator("--", documentStartMarker) {
		t.Error("invalid document marker accepted")
	}
	if !isDirective("%YAML 1.2") || isDirective(" # %YAML") {
		t.Error("isDirective() classification mismatch")
	}
}

func TestStreamHelpersPreserveExpectedLayout(t *testing.T) {
	t.Parallel()

	lines := []string{"one", "", "  "}
	if got := trimTrailingBlankLines(lines); !reflect.DeepEqual(got, []string{"one"}) {
		t.Errorf("trimTrailingBlankLines() = %#v", got)
	}
	if got := appendDocumentEnd(lines); !reflect.DeepEqual(got, []string{"one", "..."}) {
		t.Errorf("appendDocumentEnd() = %#v", got)
	}
	if got := splitLines([]byte("one\ntwo\n")); !reflect.DeepEqual(got, []string{"one", "two"}) {
		t.Errorf("splitLines() = %#v", got)
	}
}

func TestProcessLineWrapsStateErrors(t *testing.T) {
	t.Parallel()

	editor := streamEditor{}
	processErr := editor.processLine("... # end", 12)
	if !errors.Is(processErr, errUnexpectedEnd) || !strings.Contains(processErr.Error(), "line 12") {
		t.Errorf("processLine() error = %v", processErr)
	}
}

func TestRequire(t *testing.T) {
	t.Parallel()

	if requireErr := require(true, errTestViolation); requireErr != nil {
		t.Errorf("require(true) error = %v", requireErr)
	}
	if requireErr := require(false, errTestViolation); !errors.Is(requireErr, errTestViolation) {
		t.Errorf("require(false) error = %v", requireErr)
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

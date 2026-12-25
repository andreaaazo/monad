// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package documentend

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

var errTestComparison = errors.New("comparison failure")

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
		{
			name:   "implicit multi document end",
			source: "---\na: one\n---\nb: two\n",
			want:   "---\na: one\n...\n---\nb: two\n...\n",
		},
		{
			name:   "directive between documents",
			source: "%YAML 1.2\n---\na: one\n%TAG ! tag:example.com,2026:\n---\nb: two\n",
			want:   "%YAML 1.2\n---\na: one\n...\n%TAG ! tag:example.com,2026:\n---\nb: two\n...\n",
		},
	}

	fixer := newFixer(t)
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
		{
			name:   "byte order mark",
			source: append([]byte{0xEF, 0xBB, 0xBF}, []byte("---\n")...),
			target: errByteOrderMark,
		},
		{
			name:   "content before start",
			source: []byte("key: value\n"),
			target: errContentOutsideDocument,
		},
		{name: "unexpected end", source: []byte("...\n"), target: errUnexpectedEnd},
		{
			name:   "directive without document",
			source: []byte("%YAML 1.2\n"),
			target: errDirectiveWithoutDocument,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			if testCase.canceled {
				ctx = canceledContext()
			}
			_, applyErr := newFixer(t).Apply(ctx, testCase.source)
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

func TestNewRejectsNilComparison(t *testing.T) {
	t.Parallel()

	if _, creationErr := New(nil); !errors.Is(creationErr, errNilComparison) {
		t.Errorf("New(nil) error = %v", creationErr)
	}
}

func TestApplyKeepsTheBlankLinesThatAreData(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "last document", source: "---\n|+\n  kept\n\n", want: "---\n|+\n  kept\n\n...\n"},
		{name: "end marker", source: "---\n|+\n  kept\n\n...\n", want: "---\n|+\n  kept\n\n...\n"},
		{
			name:   "next document",
			source: "---\n|+\n  kept\n\n---\nb\n\n",
			want:   "---\n|+\n  kept\n\n...\n---\nb\n...\n",
		},
		{
			name:   "directive",
			source: "---\n|+\n  kept\n\n%YAML 1.2\n---\nb\n",
			want:   "---\n|+\n  kept\n\n...\n%YAML 1.2\n---\nb\n...\n",
		},
	}
	for _, testCase := range testCases {
		result, applyErr := newFixer(t).Apply(t.Context(), []byte(testCase.source))
		if applyErr != nil {
			t.Fatalf("Apply() %s error = %v", testCase.name, applyErr)
		}
		if string(result) != testCase.want {
			t.Errorf("Apply() %s = %q, want %q", testCase.name, result, testCase.want)
		}
	}
}

func TestApplyReportsFailedComparisons(t *testing.T) {
	t.Parallel()

	fixer, creationErr := New(func(context.Context, []byte, []byte) (bool, error) {
		return false, errTestComparison
	})
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	testCases := []struct {
		source string
		want   string
	}{
		{source: "---\na\n\n", want: "close last document"},
		{source: "---\na\n\n...\n", want: "close document at its end marker"},
		{source: "---\na\n\n---\nb\n", want: "close document before the next"},
		{source: "---\na\n\n%YAML 1.2\n---\nb\n", want: "close document before directive"},
	}
	for _, testCase := range testCases {
		_, applyErr := fixer.Apply(t.Context(), []byte(testCase.source))
		if !errors.Is(applyErr, errTestComparison) ||
			!strings.Contains(applyErr.Error(), testCase.want) {
			t.Errorf("Apply(%q) error = %v, want %q", testCase.source, applyErr, testCase.want)
		}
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
	if got := joinLines([]string{"one", "two"}); string(got) != "one\ntwo\n" {
		t.Errorf("joinLines() = %q", got)
	}
	if got := splitLines([]byte("one\ntwo\n")); !reflect.DeepEqual(got, []string{"one", "two"}) {
		t.Errorf("splitLines() = %#v", got)
	}
}

func TestProcessLineWrapsStateErrors(t *testing.T) {
	t.Parallel()

	editor := streamEditor{}
	processErr := editor.processLine(t.Context(), "... # end", 12)
	if !errors.Is(processErr, errUnexpectedEnd) ||
		!strings.Contains(processErr.Error(), "line 12") {
		t.Errorf("processLine() error = %v", processErr)
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func newFixer(t *testing.T) Fixer {
	t.Helper()

	fixer, creationErr := New(func(_ context.Context, before, _ []byte) (bool, error) {
		return !bytes.HasSuffix(bytes.TrimRight(before, "\n"), []byte("  kept")), nil
	})
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}

	return fixer
}

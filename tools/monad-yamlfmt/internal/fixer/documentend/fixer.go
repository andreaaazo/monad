// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package documentend adds explicit end markers to YAML documents.
//
//nolint:maintidx // The stream state machine is explicit and cohesive.
package documentend

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	documentEndMarker   = "..."
	documentStartMarker = "---"
	lineErrorFormat     = "%w at line %d"
)

var (
	errByteOrderMark          = errors.New("document end: UTF-8 BOM is unsupported")
	errContentOutsideDocument = errors.New(
		"document end: content exists outside a document",
	)
	errDirectiveWithoutDocument = errors.New(
		"document end: directive has no document start",
	)
	errLineEndings   = errors.New("document end: expected LF line endings")
	errUnexpectedEnd = errors.New("document end: unexpected document-end marker")
)

// Fixer ensures that every explicit YAML document has an end marker.
type Fixer struct{}

type streamEditor struct {
	output        []string
	documentOpen  bool
	foundDocument bool
}

// New creates a document-end fixer.
func New() Fixer {
	return Fixer{}
}

// Apply inserts missing end markers without changing comment-only streams.
func (Fixer) Apply(ctx context.Context, source []byte) ([]byte, error) {
	if validationErr := validateSource(ctx, source); validationErr != nil {
		return nil, fmt.Errorf("validate document-end input: %w", validationErr)
	}
	if len(source) == 0 {
		return []byte{}, nil
	}

	lines := splitLines(source)
	editor := streamEditor{output: make([]string, 0, len(lines)+1)}
	if editErr := editor.process(ctx, lines); editErr != nil {
		return nil, fmt.Errorf("apply document-end markers: %w", editErr)
	}

	result, finishErr := editor.finish(source, lines)
	if finishErr != nil {
		return nil, fmt.Errorf("finish document-end stream: %w", finishErr)
	}

	return result, nil
}

// Name returns the stable pipeline-stage identifier.
func (Fixer) Name() string {
	return "document_end"
}

func appendDocumentEnd(lines []string) []string {
	return append(trimTrailingBlankLines(lines), documentEndMarker)
}

func hasContent(line string) bool {
	trimmed := strings.TrimSpace(line)

	return trimmed != "" && !strings.HasPrefix(trimmed, "#")
}

func hasIndicator(line, indicator string) bool {
	if line == indicator {
		return true
	}
	if !strings.HasPrefix(line, indicator) || len(line) == len(indicator) {
		return false
	}

	next := line[len(indicator)]

	return next == ' ' || next == '\t'
}

func isDirective(line string) bool {
	return strings.HasPrefix(line, "%")
}

func splitLines(source []byte) []string {
	text := strings.TrimSuffix(string(source), "\n")

	return strings.Split(text, "\n")
}

func (editor *streamEditor) finish(source []byte, lines []string) ([]byte, error) {
	if editor.documentOpen {
		editor.output = appendDocumentEnd(editor.output)
	}
	if !editor.foundDocument {
		if directiveErr := validateDirectives(lines); directiveErr != nil {
			return nil, fmt.Errorf("validate directive-only stream: %w", directiveErr)
		}

		return bytes.Clone(source), nil
	}

	return []byte(strings.Join(editor.output, "\n") + "\n"), nil
}

func (editor *streamEditor) onContent(line string, lineNumber int) error {
	if !editor.documentOpen && hasContent(line) {
		return fmt.Errorf(lineErrorFormat, errContentOutsideDocument, lineNumber)
	}
	editor.output = append(editor.output, line)

	return nil
}

func (editor *streamEditor) onDirective(line string) {
	if editor.documentOpen {
		editor.output = appendDocumentEnd(editor.output)
		editor.documentOpen = false
	}
	editor.output = append(editor.output, line)
}

func (editor *streamEditor) onDocumentEnd(line string, lineNumber int) error {
	if !editor.documentOpen {
		return fmt.Errorf(lineErrorFormat, errUnexpectedEnd, lineNumber)
	}
	editor.output = append(trimTrailingBlankLines(editor.output), line)
	editor.documentOpen = false

	return nil
}

func (editor *streamEditor) onDocumentStart(line string) {
	if editor.documentOpen {
		editor.output = appendDocumentEnd(editor.output)
	}
	editor.output = append(editor.output, line)
	editor.documentOpen = true
	editor.foundDocument = true
}

func (editor *streamEditor) process(ctx context.Context, lines []string) error {
	for index, line := range lines {
		if contextErr := ctx.Err(); contextErr != nil {
			return fmt.Errorf("document-end processing canceled: %w", contextErr)
		}
		if lineErr := editor.processLine(line, index+1); lineErr != nil {
			return fmt.Errorf("process line: %w", lineErr)
		}
	}

	return nil
}

func (editor *streamEditor) processLine(line string, lineNumber int) error {
	switch {
	case hasIndicator(line, documentStartMarker):
		editor.onDocumentStart(line)

		return nil
	case hasIndicator(line, documentEndMarker):
		if endErr := editor.onDocumentEnd(line, lineNumber); endErr != nil {
			return fmt.Errorf("process document-end marker: %w", endErr)
		}

		return nil
	case isDirective(line):
		editor.onDirective(line)

		return nil
	default:
		if contentErr := editor.onContent(line, lineNumber); contentErr != nil {
			return fmt.Errorf("process document content: %w", contentErr)
		}

		return nil
	}
}

func trimTrailingBlankLines(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	return lines
}

func validateDirectives(lines []string) error {
	for index, line := range lines {
		if isDirective(line) {
			return fmt.Errorf(lineErrorFormat, errDirectiveWithoutDocument, index+1)
		}
	}

	return nil
}

func validateSource(ctx context.Context, source []byte) error {
	if contextErr := ctx.Err(); contextErr != nil {
		return fmt.Errorf("document-end input canceled: %w", contextErr)
	}

	return errors.Join(
		require(!bytes.ContainsRune(source, '\r'), errLineEndings),
		require(!bytes.HasPrefix(source, []byte{0xEF, 0xBB, 0xBF}), errByteOrderMark),
	)
}

func require(condition bool, violation error) error {
	if !condition {
		return violation
	}

	return nil
}

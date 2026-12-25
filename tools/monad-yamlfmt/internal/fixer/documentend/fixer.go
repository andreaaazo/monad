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
	errNilComparison = errors.New("document end: data comparison is nil")
	errUnexpectedEnd = errors.New("document end: unexpected document-end marker")
)

// SameData reports whether two YAML streams hold the same data.
type SameData func(ctx context.Context, before, after []byte) (bool, error)

// Fixer ensures that every explicit YAML document has an end marker.
type Fixer struct {
	sameData SameData
}

type streamEditor struct {
	sameData      SameData
	output        []string
	documentOpen  bool
	foundDocument bool
}

// New creates a document-end fixer that asks sameData which blank lines are data.
func New(sameData SameData) (Fixer, error) {
	if sameData == nil {
		return Fixer{}, errNilComparison
	}

	return Fixer{sameData: sameData}, nil
}

// Apply inserts missing end markers without changing comment-only streams.
func (fixer Fixer) Apply(ctx context.Context, source []byte) ([]byte, error) {
	if validationErr := validateSource(ctx, source); validationErr != nil {
		return nil, fmt.Errorf("validate document-end input: %w", validationErr)
	}
	if len(source) == 0 {
		return make([]byte, 0), nil
	}

	lines := splitLines(source)
	editor := streamEditor{
		output:   make([]string, 0, len(lines)+1),
		sameData: fixer.sameData,
	}
	if editErr := editor.process(ctx, lines); editErr != nil {
		return nil, fmt.Errorf("apply document-end markers: %w", editErr)
	}

	result, finishErr := editor.finish(ctx, source, lines)
	if finishErr != nil {
		return nil, fmt.Errorf("finish document-end stream: %w", finishErr)
	}

	return result, nil
}

// Name returns the stable pipeline-stage identifier.
func (Fixer) Name() string {
	return "document_end"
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

func joinLines(lines []string) []byte {
	return []byte(strings.Join(lines, "\n") + "\n")
}

func splitLines(source []byte) []string {
	text := strings.TrimSuffix(string(source), "\n")

	return strings.Split(text, "\n")
}

func (editor *streamEditor) closeDocument(ctx context.Context, marker string) error {
	if !editor.documentOpen {
		return nil
	}

	if trimmed := trimTrailingBlankLines(editor.output); len(trimmed) < len(editor.output) {
		same, compareErr := editor.sameData(ctx, joinLines(editor.output), joinLines(trimmed))
		if compareErr != nil {
			return fmt.Errorf("compare trailing blank lines: %w", compareErr)
		}
		if same {
			editor.output = trimmed
		}
	}
	editor.output = append(editor.output, marker)
	editor.documentOpen = false

	return nil
}

func (editor *streamEditor) finish(
	ctx context.Context,
	source []byte,
	lines []string,
) ([]byte, error) {
	if closeErr := editor.closeDocument(ctx, documentEndMarker); closeErr != nil {
		return nil, fmt.Errorf("close last document: %w", closeErr)
	}
	if !editor.foundDocument {
		if directiveErr := validateDirectives(lines); directiveErr != nil {
			return nil, fmt.Errorf("validate directive-only stream: %w", directiveErr)
		}

		return bytes.Clone(source), nil
	}

	return joinLines(editor.output), nil
}

func (editor *streamEditor) onContent(line string, lineNumber int) error {
	if !editor.documentOpen && hasContent(line) {
		return fmt.Errorf(lineErrorFormat, errContentOutsideDocument, lineNumber)
	}
	editor.output = append(editor.output, line)

	return nil
}

func (editor *streamEditor) onDirective(ctx context.Context, line string) error {
	if closeErr := editor.closeDocument(ctx, documentEndMarker); closeErr != nil {
		return fmt.Errorf("close document before directive: %w", closeErr)
	}
	editor.output = append(editor.output, line)

	return nil
}

func (editor *streamEditor) onDocumentEnd(
	ctx context.Context,
	line string,
	lineNumber int,
) error {
	if !editor.documentOpen {
		return fmt.Errorf(lineErrorFormat, errUnexpectedEnd, lineNumber)
	}
	if closeErr := editor.closeDocument(ctx, line); closeErr != nil {
		return fmt.Errorf("close document at its end marker: %w", closeErr)
	}

	return nil
}

func (editor *streamEditor) onDocumentStart(ctx context.Context, line string) error {
	if closeErr := editor.closeDocument(ctx, documentEndMarker); closeErr != nil {
		return fmt.Errorf("close document before the next: %w", closeErr)
	}
	editor.output = append(editor.output, line)
	editor.documentOpen = true
	editor.foundDocument = true

	return nil
}

func (editor *streamEditor) process(ctx context.Context, lines []string) error {
	for index, line := range lines {
		if contextErr := ctx.Err(); contextErr != nil {
			return fmt.Errorf("document-end processing canceled: %w", contextErr)
		}
		if lineErr := editor.processLine(ctx, line, index+1); lineErr != nil {
			return fmt.Errorf("process line: %w", lineErr)
		}
	}

	return nil
}

func (editor *streamEditor) processLine(
	ctx context.Context,
	line string,
	lineNumber int,
) error {
	switch {
	case hasIndicator(line, documentStartMarker):
		if startErr := editor.onDocumentStart(ctx, line); startErr != nil {
			return fmt.Errorf("process document-start marker: %w", startErr)
		}

		return nil
	case hasIndicator(line, documentEndMarker):
		if endErr := editor.onDocumentEnd(ctx, line, lineNumber); endErr != nil {
			return fmt.Errorf("process document-end marker: %w", endErr)
		}

		return nil
	case isDirective(line):
		if directiveErr := editor.onDirective(ctx, line); directiveErr != nil {
			return fmt.Errorf("process directive: %w", directiveErr)
		}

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

	var violations []error
	if bytes.ContainsRune(source, '\r') {
		violations = append(violations, errLineEndings)
	}

	if bytes.HasPrefix(source, []byte{0xEF, 0xBB, 0xBF}) {
		violations = append(violations, errByteOrderMark)
	}

	return errors.Join(violations...)
}

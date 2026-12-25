// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Scalar layout parsing is a cohesive text-transformation algorithm.
package scalarlayout

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/google/yamlfmt/pkg/yaml"
)

var (
	errInvalidIndent = errors.New(
		"scalar layout: indent must be greater than zero",
	)
	errUnsupportedLineEnding = errors.New(
		"scalar layout: only LF line endings are supported",
	)
)

// RenderedFixer wraps folded-scalar content after YAML serialization.
type RenderedFixer struct {
	indent        int
	maxLineLength int
}

type foldedHeader struct {
	indent   int
	sequence bool
}

type renderedDocument struct {
	lines           []string
	trailingNewline bool
}

// NewRendered creates the rendered-text stage of scalar layout.
func NewRendered(maxLineLength, indent int) RenderedFixer {
	return RenderedFixer{indent: indent, maxLineLength: maxLineLength}
}

// Apply wraps eligible folded-scalar lines without changing their value.
func (fixer RenderedFixer) Apply(
	ctx context.Context,
	source []byte,
) ([]byte, error) {
	if validationErr := fixer.validateInput(ctx, source); validationErr != nil {
		return nil, fmt.Errorf("validate scalar-layout input: %w", validationErr)
	}
	if len(source) == 0 {
		return make([]byte, 0), nil
	}

	headers, headersErr := foldedHeaderLines(source)
	if headersErr != nil {
		return nil, fmt.Errorf("find folded scalars: %w", headersErr)
	}

	document := newRenderedDocument(source)
	lines, rewriteErr := fixer.rewriteLines(ctx, document.lines, headers)
	if rewriteErr != nil {
		return nil, fmt.Errorf("rewrite folded scalars: %w", rewriteErr)
	}

	return document.render(lines), nil
}

// Name returns the stable pipeline-stage identifier.
func (RenderedFixer) Name() string {
	return "scalar-layout"
}

func (fixer RenderedFixer) rewriteContent(
	content []string,
	header foldedHeader,
) ([]string, bool) {
	fragments, valid := foldedFragments(content, header.indent)
	if !valid {
		return nil, false
	}

	targetIndent := fixer.targetIndent(header)
	availableWidth := fixer.maxLineLength - targetIndent
	wrappedLines, wrapped := wrapSingleSpaced(strings.Join(fragments, " "), availableWidth)
	if !wrapped {
		return nil, false
	}

	return indentLines(wrappedLines, targetIndent), true
}

func (fixer RenderedFixer) rewriteLines(
	ctx context.Context,
	lines []string,
	headers map[int]bool,
) ([]string, error) {
	output := make([]string, 0, len(lines))
	for index := 0; index < len(lines); {
		if contextErr := ctx.Err(); contextErr != nil {
			return nil, fmt.Errorf("scalar-layout rendering canceled: %w", contextErr)
		}

		if !headers[index] {
			output = append(output, lines[index])
			index++

			continue
		}

		rewritten, next := fixer.rewriteSection(lines, index)
		output = append(output, rewritten...)
		index = next
	}

	return output, nil
}

func (fixer RenderedFixer) rewriteSection(
	lines []string,
	index int,
) (section []string, next int) {
	header, found := parseFoldedHeader(lines[index])
	if !found {
		return []string{lines[index]}, index + 1
	}

	end := foldedContentEnd(lines, index+1, header.indent)
	content := lines[index+1 : end]
	rewritten, changed := fixer.rewriteContent(content, header)
	if changed {
		content = rewritten
	}

	return renderSection(lines[index], content), end
}

func (fixer RenderedFixer) targetIndent(header foldedHeader) int {
	target := header.indent + fixer.indent
	if header.sequence {
		target += fixer.indent
	}

	return target
}

func (fixer RenderedFixer) validateInput(ctx context.Context, source []byte) error {
	if contextErr := ctx.Err(); contextErr != nil {
		return fmt.Errorf("scalar-layout input canceled: %w", contextErr)
	}

	var violations []error
	if fixer.indent <= 0 {
		violations = append(violations, errInvalidIndent)
	}

	if fixer.maxLineLength <= 0 {
		violations = append(violations, errInvalidMaximumWidth)
	}

	if bytes.ContainsRune(source, '\r') {
		violations = append(violations, errUnsupportedLineEnding)
	}

	return errors.Join(violations...)
}

func (document renderedDocument) render(lines []string) []byte {
	text := strings.Join(lines, "\n")
	if document.trailingNewline {
		text += "\n"
	}

	return []byte(text)
}

func collectFoldedHeaders(node *yaml.Node, headers map[int]bool) {
	if node.Style&yaml.FoldedStyle != 0 {
		headers[node.Line-1] = true
	}
	for _, child := range node.Content {
		collectFoldedHeaders(child, headers)
	}
}

func foldedContentEnd(lines []string, start, headerIndent int) int {
	end := start
	for end < len(lines) {
		line := lines[end]
		indent, _ := leadingIndent(line)
		if strings.TrimSpace(line) != "" && indent <= headerIndent {
			break
		}
		end++
	}

	return end
}

func foldedFragments(content []string, headerIndent int) ([]string, bool) {
	if len(content) == 0 {
		return nil, false
	}

	fragments := make([]string, 0, len(content))
	sourceIndent := -1
	for _, line := range content {
		fragment, indent, valid := parseFragment(line, headerIndent, sourceIndent)
		if !valid {
			return nil, false
		}
		sourceIndent = indent
		fragments = append(fragments, fragment)
	}

	return fragments, true
}

func foldedHeaderLines(source []byte) (map[int]bool, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	headers := make(map[int]bool)
	for {
		var document yaml.Node
		decodeErr := decoder.Decode(&document)
		if errors.Is(decodeErr, io.EOF) {
			return headers, nil
		}
		if decodeErr != nil {
			return nil, fmt.Errorf("decode rendered YAML: %w", decodeErr)
		}
		collectFoldedHeaders(&document, headers)
	}
}

func indentLines(lines []string, indent int) []string {
	prefix := strings.Repeat(" ", indent)
	result := make([]string, len(lines))
	for index, line := range lines {
		result[index] = prefix + line
	}

	return result
}

func isFoldedIndicator(value string) bool {
	if comment := strings.Index(value, " #"); comment >= 0 {
		value = strings.TrimSpace(value[:comment])
	}

	switch value {
	case ">", ">-", ">+":
		return true
	default:
		return false
	}
}

func leadingIndent(line string) (int, bool) {
	spaces := 0
	for _, character := range line {
		switch character {
		case ' ':
			spaces++
		case '\t':
			return spaces, true
		default:
			return spaces, false
		}
	}

	return spaces, false
}

func newRenderedDocument(source []byte) renderedDocument {
	trailingNewline := bytes.HasSuffix(source, []byte("\n"))
	text := strings.TrimSuffix(string(source), "\n")

	return renderedDocument{
		lines:           strings.Split(text, "\n"),
		trailingNewline: trailingNewline,
	}
}

func parseFoldedHeader(line string) (foldedHeader, bool) {
	indent, hasTab := leadingIndent(line)
	if hasTab {
		return foldedHeader{}, false
	}

	body := line[indent:]
	sequenceHeader, found := parseSequenceHeader(body, indent)
	if found {
		return sequenceHeader, true
	}

	return parseMappingHeader(body, indent, strings.HasPrefix(body, "- "))
}

func parseFragment(
	line string,
	headerIndent, expectedIndent int,
) (fragment string, indent int, valid bool) {
	indent, hasTab := leadingIndent(line)
	invalidIndent := hasTab || indent <= headerIndent
	inconsistentIndent := expectedIndent >= 0 && expectedIndent != indent
	if strings.TrimSpace(line) == "" || invalidIndent || inconsistentIndent {
		return "", 0, false
	}

	fragment = line[indent:]

	return fragment, indent, safeFoldedFragment(fragment)
}

func parseMappingHeader(body string, indent int, sequence bool) (foldedHeader, bool) {
	colon := strings.LastIndex(body, ":")
	if colon < 0 || !isFoldedIndicator(strings.TrimSpace(body[colon+1:])) {
		return foldedHeader{}, false
	}

	return foldedHeader{indent: indent, sequence: sequence}, true
}

func parseSequenceHeader(body string, indent int) (foldedHeader, bool) {
	if !strings.HasPrefix(body, "- ") {
		return foldedHeader{}, false
	}

	indicator := strings.TrimSpace(strings.TrimPrefix(body, "- "))
	if !isFoldedIndicator(indicator) {
		return foldedHeader{}, false
	}

	return foldedHeader{indent: indent, sequence: true}, true
}

func renderSection(header string, content []string) []string {
	return append([]string{header}, content...)
}

func safeFoldedFragment(value string) bool {
	return value != "" &&
		strings.TrimSpace(value) == value &&
		!strings.Contains(value, "  ") &&
		!strings.ContainsAny(value, invalidScalarCharacters)
}

func wrapSingleSpaced(value string, width int) ([]string, bool) {
	if width <= 0 || !safeFoldedFragment(value) {
		return nil, false
	}

	words := strings.Split(value, " ")
	lines := make([]string, 0, len(words))
	current := ""
	for _, word := range words {
		if word == "" {
			return nil, false
		}
		if current == "" {
			current = word

			continue
		}

		candidateWidth := utf8.RuneCountInString(current) +
			1 + utf8.RuneCountInString(word)
		if candidateWidth <= width {
			current += " " + word

			continue
		}

		lines = append(lines, current)
		current = word
	}

	return appendFinalLine(lines, current)
}

func appendFinalLine(lines []string, current string) ([]string, bool) {
	if current == "" {
		return lines, len(lines) > 0
	}

	lines = append(lines, current)

	return lines, true
}

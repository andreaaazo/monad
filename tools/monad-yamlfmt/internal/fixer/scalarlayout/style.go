// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package scalarlayout folds safe long scalars to the configured line width.
//
//nolint:maintidx // Visitor predicates remain explicit and auditable.
package scalarlayout

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/yamlwalk"
)

const invalidScalarCharacters = "\r\n\t"

var errInvalidMaximumWidth = errors.New(
	"scalar layout: maximum line length must be greater than zero",
)

// StyleFixer marks eligible long strings for folded-scalar rendering.
type StyleFixer struct {
	maxLineLength int
}

// NewStyle creates the AST stage of the scalar-layout transformation.
func NewStyle(maxLineLength int) StyleFixer {
	return StyleFixer{maxLineLength: maxLineLength}
}

// ApplyNode marks safe long values with YAML's folded style.
func (fixer StyleFixer) ApplyNode(ctx context.Context, document *yaml.Node) error {
	if fixer.maxLineLength <= 0 {
		return errInvalidMaximumWidth
	}
	if walkErr := yamlwalk.Walk(ctx, document, fixer); walkErr != nil {
		return fmt.Errorf("apply scalar-layout style: %w", walkErr)
	}

	return nil
}

// Enter applies folded style to eligible values before traversing children.
func (fixer StyleFixer) Enter(
	_ context.Context,
	node *yaml.Node,
	position yamlwalk.Position,
) error {
	if isScalarValue(position) && shouldFold(node, fixer.maxLineLength) {
		applyFoldedStyle(node)
	}

	return nil
}

// Leave completes a visitor callback without post-order work.
func (StyleFixer) Leave(
	_ context.Context,
	_ *yaml.Node,
	_ yamlwalk.Position,
) error {
	return nil
}

// Name returns the structural-stage identifier.
func (StyleFixer) Name() string {
	return "scalar-layout-style"
}

func applyFoldedStyle(node *yaml.Node) {
	node.Style &^= yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle
	node.Style |= yaml.FoldedStyle
}

func isScalarValue(position yamlwalk.Position) bool {
	return position != yamlwalk.Root && position != yamlwalk.MappingKey
}

func renderedWidth(node *yaml.Node) int {
	width := utf8.RuneCountInString(node.Value)
	if node.Column > 1 {
		width += node.Column - 1
	}

	return width
}

func safeFoldedValue(value string) bool {
	return value != "" &&
		strings.TrimSpace(value) == value &&
		strings.Contains(value, " ") &&
		!strings.Contains(value, "  ") &&
		!strings.ContainsAny(value, invalidScalarCharacters)
}

func shouldFold(node *yaml.Node, maximumWidth int) bool {
	blockStyle := node.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0

	return node.Kind == yaml.ScalarNode &&
		node.ShortTag() == "!!str" &&
		!blockStyle &&
		safeFoldedValue(node.Value) &&
		renderedWidth(node) > maximumWidth
}

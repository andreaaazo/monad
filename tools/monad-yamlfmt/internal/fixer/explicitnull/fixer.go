// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package explicitnull replaces implicit null values with explicit nulls.
//
//nolint:maintidx // Small visitor callbacks are clearer than metric-driven fragmentation.
package explicitnull

import (
	"context"
	"fmt"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/yamlwalk"
)

const nullTag = "!!null"

// Fixer converts implicit null values into explicit null scalars.
type Fixer struct{}

// New creates an explicit-null fixer.
func New() Fixer {
	return Fixer{}
}

// ApplyNode converts implicit null mapping values and sequence elements.
func (fixer Fixer) ApplyNode(
	ctx context.Context,
	document *yaml.Node,
) error {
	if walkErr := yamlwalk.Walk(ctx, document, fixer); walkErr != nil {
		return fmt.Errorf("apply explicit-null rule: %w", walkErr)
	}

	return nil
}

// Enter applies the rule before children are traversed.
func (Fixer) Enter(
	_ context.Context,
	node *yaml.Node,
	position yamlwalk.Position,
) error {
	if isImplicitNull(node, position) {
		makeNullExplicit(node)
	}

	return nil
}

// Leave completes a visitor callback without post-order work.
func (Fixer) Leave(
	_ context.Context,
	_ *yaml.Node,
	_ yamlwalk.Position,
) error {
	return nil
}

// Name returns the corresponding yamllint rule identifier.
func (Fixer) Name() string {
	return "empty-values"
}

func isImplicitNull(node *yaml.Node, position yamlwalk.Position) bool {
	return isValuePosition(position) &&
		node.Kind == yaml.ScalarNode &&
		node.ShortTag() == nullTag &&
		node.Value == ""
}

func isValuePosition(position yamlwalk.Position) bool {
	return position == yamlwalk.MappingValue || position == yamlwalk.SequenceElement
}

func makeNullExplicit(node *yaml.Node) {
	node.Tag = nullTag
	node.Value = "null"
	node.Style &^= yaml.DoubleQuotedStyle |
		yaml.SingleQuotedStyle |
		yaml.LiteralStyle |
		yaml.FoldedStyle
}

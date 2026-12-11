// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package keyordering sorts YAML mapping keys recursively.
//
//nolint:maintidx // Sorting and alias-safety checks remain explicit.
package keyordering

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/yamlwalk"
)

var (
	errAliasBeforeAnchor = errors.New(
		"key ordering: sorting would move an alias before its anchor",
	)
	errComplexKey = errors.New(
		"key ordering: complex mapping keys cannot be sorted safely",
	)
)

type aliasOrderVisitor struct {
	declaredAnchors map[string]struct{}
}

type mappingPair struct {
	key   *yaml.Node
	value *yaml.Node
}

type mappingSortVisitor struct{}

// Fixer sorts scalar mapping keys by Unicode code-point order.
type Fixer struct{}

// New creates a key-ordering fixer.
func New() Fixer {
	return Fixer{}
}

// ApplyNode recursively orders mappings and validates anchor dependencies.
func (Fixer) ApplyNode(ctx context.Context, document *yaml.Node) error {
	if sortErr := yamlwalk.Walk(ctx, document, mappingSortVisitor{}); sortErr != nil {
		return fmt.Errorf("sort YAML mappings: %w", sortErr)
	}

	visitor := &aliasOrderVisitor{declaredAnchors: make(map[string]struct{})}
	if aliasErr := yamlwalk.Walk(ctx, document, visitor); aliasErr != nil {
		return fmt.Errorf("validate sorted alias order: %w", aliasErr)
	}

	return nil
}

// Name returns the yamllint rule identifier.
func (Fixer) Name() string {
	return "key-ordering"
}

func (visitor *aliasOrderVisitor) Enter(
	_ context.Context,
	node *yaml.Node,
	_ yamlwalk.Position,
) error {
	if node.Kind == yaml.AliasNode {
		if aliasErr := visitor.validateAlias(node); aliasErr != nil {
			return fmt.Errorf("validate alias: %w", aliasErr)
		}

		return nil
	}
	if node.Anchor != "" {
		visitor.declaredAnchors[node.Anchor] = struct{}{}
	}

	return nil
}

func (*aliasOrderVisitor) Leave(
	_ context.Context,
	_ *yaml.Node,
	_ yamlwalk.Position,
) error {
	return nil
}

func (visitor *aliasOrderVisitor) validateAlias(node *yaml.Node) error {
	anchorName := aliasName(node)
	if _, exists := visitor.declaredAnchors[anchorName]; !exists {
		return fmt.Errorf(
			"%w at line %d: %q",
			errAliasBeforeAnchor,
			node.Line,
			anchorName,
		)
	}

	return nil
}

func (mappingSortVisitor) Enter(
	_ context.Context,
	_ *yaml.Node,
	_ yamlwalk.Position,
) error {
	return nil
}

func (mappingSortVisitor) Leave(
	_ context.Context,
	node *yaml.Node,
	_ yamlwalk.Position,
) error {
	if node.Kind != yaml.MappingNode {
		return nil
	}

	if sortErr := sortMapping(node); sortErr != nil {
		return fmt.Errorf("sort mapping: %w", sortErr)
	}

	return nil
}

func aliasName(node *yaml.Node) string {
	if node.Value != "" {
		return node.Value
	}
	if node.Alias != nil {
		return node.Alias.Anchor
	}

	return ""
}

func mappingPairs(node *yaml.Node) ([]mappingPair, error) {
	pairs := make([]mappingPair, 0, len(node.Content)/2)
	for index := 0; index < len(node.Content); index += 2 {
		key := node.Content[index]
		if key == nil || key.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%w at line %d", errComplexKey, node.Line)
		}
		pairs = append(pairs, mappingPair{key: key, value: node.Content[index+1]})
	}

	return pairs, nil
}

func sortMapping(node *yaml.Node) error {
	pairs, pairErr := mappingPairs(node)
	if pairErr != nil {
		return fmt.Errorf("read mapping pairs: %w", pairErr)
	}

	slices.SortStableFunc(pairs, func(left, right mappingPair) int {
		return cmp.Compare(left.key.Value, right.key.Value)
	})
	writePairs(node, pairs)

	return nil
}

func writePairs(node *yaml.Node, pairs []mappingPair) {
	for index, pair := range pairs {
		node.Content[index*2] = pair.key
		node.Content[index*2+1] = pair.value
	}
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and local fixtures are the executable specification; production metrics do not improve them.
package explicitnull

import (
	"context"
	"errors"
	"monad-yamlfmt/internal/yamlwalk"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"
)

func TestApplyNodeMakesOnlyImplicitValuesExplicit(t *testing.T) {
	t.Parallel()

	key := &yaml.Node{Kind: yaml.ScalarNode, Tag: nullTag}
	mappingValue := implicitNullNode()
	sequenceValue := implicitNullNode()
	document := &yaml.Node{
		Kind: yaml.DocumentNode,
		Content: []*yaml.Node{{
			Kind:    yaml.MappingNode,
			Content: []*yaml.Node{key, mappingValue},
		}, {
			Kind:    yaml.SequenceNode,
			Content: []*yaml.Node{sequenceValue},
		}},
	}

	fixer := New()
	if applyErr := fixer.ApplyNode(context.Background(), document); applyErr != nil {
		t.Fatalf("ApplyNode() error = %v", applyErr)
	}
	if mappingValue.Value != "null" || sequenceValue.Value != "null" {
		t.Errorf("mapping value = %q, sequence value = %q", mappingValue.Value, sequenceValue.Value)
	}
	if key.Value != "" {
		t.Errorf("mapping key changed to %q", key.Value)
	}
	if fixer.Name() != "empty-values" {
		t.Errorf("Name() = %q", fixer.Name())
	}
}

func TestApplyNodePropagatesCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	applyErr := New().ApplyNode(ctx, implicitNullNode())
	if !errors.Is(applyErr, context.Canceled) {
		t.Errorf("ApplyNode() error = %v", applyErr)
	}
}

func TestImplicitNullPredicates(t *testing.T) {
	t.Parallel()

	node := implicitNullNode()
	if !isImplicitNull(node, yamlwalk.MappingValue) {
		t.Error("mapping value was not recognized")
	}
	if !isImplicitNull(node, yamlwalk.SequenceElement) {
		t.Error("sequence element was not recognized")
	}
	if isImplicitNull(node, yamlwalk.MappingKey) {
		t.Error("mapping key was recognized as a value")
	}
	node.Value = "null"
	if isImplicitNull(node, yamlwalk.MappingValue) {
		t.Error("explicit null was recognized as implicit")
	}
}

func TestMakeNullExplicitClearsConflictingStyles(t *testing.T) {
	t.Parallel()

	node := implicitNullNode()
	makeNullExplicit(node)
	if node.Tag != nullTag || node.Value != "null" || node.Style != 0 {
		t.Errorf("node = %#v", node)
	}
}

func implicitNullNode() *yaml.Node {
	return &yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   nullTag,
		Style: yaml.DoubleQuotedStyle | yaml.LiteralStyle,
	}
}

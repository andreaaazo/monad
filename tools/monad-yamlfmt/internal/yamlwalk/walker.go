// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package yamlwalk traverses validated YAML syntax trees deterministically.
//
//nolint:maintidx // Recursive traversal branches mirror the explicit YAML node schema.
package yamlwalk

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/yamlfmt/pkg/yaml"
)

var (
	errMalformedMapping = errors.New("YAML walk: mapping contains an unpaired node")
	errNilNode          = errors.New("YAML walk: encountered a nil node")
	errNilVisitor       = errors.New("YAML walk: visitor is nil")
	errUnsupportedKind  = errors.New("YAML walk: unsupported node kind")
)

// Position describes a node's structural role in its parent.
type Position uint8

const (
	// Root identifies the root document node.
	Root Position = iota
	// DocumentContent identifies a document's content node.
	DocumentContent
	// MappingKey identifies a mapping key.
	MappingKey
	// MappingValue identifies a mapping value.
	MappingValue
	// SequenceElement identifies a sequence element.
	SequenceElement
)

// Visitor receives pre-order and post-order callbacks for every node.
type Visitor interface {
	Enter(ctx context.Context, node *yaml.Node, position Position) error
	Leave(ctx context.Context, node *yaml.Node, position Position) error
}

type child struct {
	node     *yaml.Node
	position Position
}

// Walk traverses document after validating the visitor contract.
func Walk(ctx context.Context, document *yaml.Node, visitor Visitor) error {
	if visitor == nil {
		return errNilVisitor
	}

	if walkErr := walkNode(ctx, document, Root, visitor); walkErr != nil {
		return fmt.Errorf("walk YAML document: %w", walkErr)
	}

	return nil
}

func childrenOf(node *yaml.Node) ([]child, error) {
	switch node.Kind {
	case yaml.DocumentNode:
		return positionalChildren(node.Content, DocumentContent), nil
	case yaml.MappingNode:
		children, mappingErr := mappingChildren(node)
		if mappingErr != nil {
			return nil, fmt.Errorf("resolve mapping children: %w", mappingErr)
		}

		return children, nil
	case yaml.SequenceNode:
		return positionalChildren(node.Content, SequenceElement), nil
	case yaml.ScalarNode, yaml.AliasNode:
		return make([]child, 0), nil
	default:
		return nil, fmt.Errorf("%w: %d", errUnsupportedKind, node.Kind)
	}
}

func mappingChildren(node *yaml.Node) ([]child, error) {
	if len(node.Content)%2 != 0 {
		return nil, fmt.Errorf("%w at line %d", errMalformedMapping, node.Line)
	}

	children := make([]child, 0, len(node.Content))
	for index := 0; index < len(node.Content); index += 2 {
		children = append(
			children,
			child{node: node.Content[index], position: MappingKey},
			child{node: node.Content[index+1], position: MappingValue},
		)
	}

	return children, nil
}

func positionalChildren(nodes []*yaml.Node, position Position) []child {
	children := make([]child, 0, len(nodes))
	for _, node := range nodes {
		children = append(children, child{node: node, position: position})
	}

	return children
}

func walkChildren(
	ctx context.Context,
	children []child,
	visitor Visitor,
) error {
	for _, current := range children {
		walkErr := walkNode(ctx, current.node, current.position, visitor)
		if walkErr != nil {
			return fmt.Errorf("walk child node: %w", walkErr)
		}
	}

	return nil
}

func walkNode(
	ctx context.Context,
	node *yaml.Node,
	position Position,
	visitor Visitor,
) error {
	if contextErr := ctx.Err(); contextErr != nil {
		return fmt.Errorf("YAML walk canceled: %w", contextErr)
	}
	if node == nil {
		return errNilNode
	}
	if enterErr := visitor.Enter(ctx, node, position); enterErr != nil {
		return fmt.Errorf("enter node at line %d: %w", node.Line, enterErr)
	}

	children, childrenErr := childrenOf(node)
	if childrenErr != nil {
		return fmt.Errorf("resolve children at line %d: %w", node.Line, childrenErr)
	}
	if walkErr := walkChildren(ctx, children, visitor); walkErr != nil {
		return fmt.Errorf("visit children at line %d: %w", node.Line, walkErr)
	}
	if leaveErr := visitor.Leave(ctx, node, position); leaveErr != nil {
		return fmt.Errorf("leave node at line %d: %w", node.Line, leaveErr)
	}

	return nil
}

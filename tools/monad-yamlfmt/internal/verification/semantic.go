// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package verification rejects formatting results that alter YAML semantics.
//
//nolint:maintidx // Canonicalization cases remain explicit to protect semantics.
package verification

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/google/yamlfmt/pkg/yaml"
)

const (
	canonicalizeErrorFormat = "canonicalize YAML node: %w"
	decodeStreamErrorFormat = "decode semantic stream: %w"
)

var (
	errMalformedMapping = errors.New("semantic verification: malformed mapping")
	errNilNode          = errors.New("semantic verification: nil YAML node")
	errSemanticChange   = errors.New("semantic verification: YAML data changed")
	errUnsupportedKind  = errors.New("semantic verification: unsupported YAML node kind")
)

// Semantic compares canonical YAML syntax trees.
type Semantic struct{}

type semanticNode struct {
	Alias    string          `json:"alias,omitempty"`
	Anchor   string          `json:"anchor,omitempty"`
	Tag      string          `json:"tag,omitempty"`
	Value    string          `json:"value,omitempty"`
	Children []*semanticNode `json:"children,omitempty"`
	Pairs    []semanticPair  `json:"pairs,omitempty"`
	Kind     uint32          `json:"kind"`
}

type semanticPair struct {
	Key   *semanticNode `json:"key"`
	Value *semanticNode `json:"value"`
}

type sortablePair struct {
	pair semanticPair
	key  string
}

type scalarDecoder func(node *yaml.Node) (string, error)

// NewSemantic creates the stateless semantic verifier.
func NewSemantic() Semantic {
	return Semantic{}
}

// Same reports whether two streams hold the same data, whatever their comments and presentation.
func (Semantic) Same(ctx context.Context, before, after []byte) (bool, error) {
	beforeDocuments, beforeErr := decodeDocuments(ctx, before)
	if beforeErr != nil {
		return false, fmt.Errorf("semantic verification: decode source: %w", beforeErr)
	}
	afterDocuments, afterErr := decodeDocuments(ctx, after)
	if afterErr != nil {
		return false, fmt.Errorf("semantic verification: decode result: %w", afterErr)
	}

	return reflect.DeepEqual(beforeDocuments, afterDocuments), nil
}

// Verify rejects a result that does not hold the data of its source.
func (semantic Semantic) Verify(ctx context.Context, before, after []byte) error {
	same, compareErr := semantic.Same(ctx, before, after)
	if compareErr != nil {
		return fmt.Errorf("compare YAML data: %w", compareErr)
	}
	if !same {
		return errSemanticChange
	}

	return nil
}

func canonicalScalar(node *yaml.Node) (string, error) {
	tag := node.ShortTag()
	if tag == "!!null" {
		return "null", nil
	}

	decoder, known := scalarDecoderFor(tag)
	if !known {
		return node.Value, nil
	}
	value, decodeErr := decoder(node)
	if decodeErr != nil {
		return "", fmt.Errorf("canonicalize scalar %s: %w", tag, decodeErr)
	}

	return value, nil
}

func canonicalize(ctx context.Context, node *yaml.Node) (*semanticNode, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf(canonicalizeErrorFormat, contextErr)
	}
	if node == nil {
		return nil, errNilNode
	}

	canonical := newSemanticNode(node)
	if populateErr := populateNode(ctx, node, canonical); populateErr != nil {
		return nil, fmt.Errorf(canonicalizeErrorFormat, populateErr)
	}

	return canonical, nil
}

func canonicalizeChildren(
	ctx context.Context,
	nodes []*yaml.Node,
) ([]*semanticNode, error) {
	children := make([]*semanticNode, 0, len(nodes))
	for _, node := range nodes {
		child, convertErr := canonicalize(ctx, node)
		if convertErr != nil {
			return nil, fmt.Errorf("canonicalize child: %w", convertErr)
		}
		children = append(children, child)
	}

	return children, nil
}

func canonicalizeMapping(
	ctx context.Context,
	node *yaml.Node,
) ([]semanticPair, error) {
	if len(node.Content)%2 != 0 {
		return nil, fmt.Errorf("%w at line %d", errMalformedMapping, node.Line)
	}

	pairs, pairErr := canonicalizePairs(ctx, node.Content)
	if pairErr != nil {
		return nil, fmt.Errorf("canonicalize mapping pairs: %w", pairErr)
	}

	sorted, sortErr := sortPairs(pairs)
	if sortErr != nil {
		return nil, fmt.Errorf("sort canonical mapping pairs: %w", sortErr)
	}

	return sorted, nil
}

func canonicalizePair(
	ctx context.Context,
	keyNode, valueNode *yaml.Node,
) (semanticPair, error) {
	key, keyErr := canonicalize(ctx, keyNode)
	if keyErr != nil {
		return semanticPair{}, fmt.Errorf("canonicalize mapping key: %w", keyErr)
	}
	value, valueErr := canonicalize(ctx, valueNode)
	if valueErr != nil {
		return semanticPair{}, fmt.Errorf("canonicalize mapping value: %w", valueErr)
	}

	return semanticPair{Key: key, Value: value}, nil
}

func canonicalizePairs(
	ctx context.Context,
	content []*yaml.Node,
) ([]semanticPair, error) {
	pairs := make([]semanticPair, 0, len(content)/2)
	var keyNode *yaml.Node
	for index, node := range content {
		if index%2 == 0 {
			keyNode = node

			continue
		}

		pair, pairErr := canonicalizePair(ctx, keyNode, node)
		if pairErr != nil {
			return nil, fmt.Errorf("canonicalize pair: %w", pairErr)
		}
		pairs = append(pairs, pair)
	}

	return pairs, nil
}

func decodeBoolean(node *yaml.Node) (string, error) {
	var value bool
	if decodeErr := node.Decode(&value); decodeErr != nil {
		return "", fmt.Errorf("decode Boolean scalar: %w", decodeErr)
	}

	return strconv.FormatBool(value), nil
}

func decodeDocuments(ctx context.Context, content []byte) ([]*semanticNode, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	documents := make([]*semanticNode, 0)

	for {
		document, finished, decodeErr := decodeNextDocument(ctx, decoder)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode semantic document: %w", decodeErr)
		}
		if finished {
			return documents, nil
		}

		canonical, canonicalErr := canonicalize(ctx, document)
		if canonicalErr != nil {
			return nil, fmt.Errorf("canonicalize document: %w", canonicalErr)
		}
		documents = append(documents, canonical)
	}
}

func decodeFloat(node *yaml.Node) (string, error) {
	var value float64
	if decodeErr := node.Decode(&value); decodeErr != nil {
		return "", fmt.Errorf("decode floating-point scalar: %w", decodeErr)
	}
	if math.IsNaN(value) {
		return "nan", nil
	}

	return strconv.FormatUint(math.Float64bits(value), 16), nil
}

func decodeInteger(node *yaml.Node) (string, error) {
	var value any
	if decodeErr := node.Decode(&value); decodeErr != nil {
		return "", fmt.Errorf("decode integer scalar: %w", decodeErr)
	}

	return fmt.Sprintf("%T:%v", value, value), nil
}

func decodeNextDocument(
	ctx context.Context,
	decoder *yaml.Decoder,
) (*yaml.Node, bool, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, false, fmt.Errorf(decodeStreamErrorFormat, contextErr)
	}

	document := new(yaml.Node)
	decodeErr := decoder.Decode(document)
	if errors.Is(decodeErr, io.EOF) {
		return document, true, nil
	}
	if decodeErr != nil {
		return nil, false, fmt.Errorf(decodeStreamErrorFormat, decodeErr)
	}

	return document, false, nil
}

func decodeTimestamp(node *yaml.Node) (string, error) {
	var value time.Time
	if decodeErr := node.Decode(&value); decodeErr != nil {
		return "", fmt.Errorf("decode timestamp scalar: %w", decodeErr)
	}

	return value.UTC().Format(time.RFC3339Nano), nil
}

func newSemanticNode(node *yaml.Node) *semanticNode {
	return &semanticNode{
		Anchor: node.Anchor,
		Kind:   uint32(node.Kind),
		Tag:    node.ShortTag(),
	}
}

func populateNode(
	ctx context.Context,
	node *yaml.Node,
	canonical *semanticNode,
) error {
	switch node.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		if childErr := populateChildren(ctx, node, canonical); childErr != nil {
			return fmt.Errorf("populate child nodes: %w", childErr)
		}

		return nil
	case yaml.MappingNode:
		if mappingErr := populateMapping(ctx, node, canonical); mappingErr != nil {
			return fmt.Errorf("populate mapping node: %w", mappingErr)
		}

		return nil
	case yaml.ScalarNode:
		if scalarErr := populateScalar(node, canonical); scalarErr != nil {
			return fmt.Errorf("populate scalar node: %w", scalarErr)
		}

		return nil
	case yaml.AliasNode:
		canonical.Alias = node.Value

		return nil
	default:
		return fmt.Errorf("%w: %d", errUnsupportedKind, node.Kind)
	}
}

func populateChildren(
	ctx context.Context,
	node *yaml.Node,
	canonical *semanticNode,
) error {
	children, childrenErr := canonicalizeChildren(ctx, node.Content)
	if childrenErr != nil {
		return fmt.Errorf("populate children: %w", childrenErr)
	}
	canonical.Children = children

	return nil
}

func populateMapping(
	ctx context.Context,
	node *yaml.Node,
	canonical *semanticNode,
) error {
	pairs, pairErr := canonicalizeMapping(ctx, node)
	if pairErr != nil {
		return fmt.Errorf("populate mapping: %w", pairErr)
	}
	canonical.Pairs = pairs

	return nil
}

func populateScalar(node *yaml.Node, canonical *semanticNode) error {
	value, valueErr := canonicalScalar(node)
	if valueErr != nil {
		return fmt.Errorf("populate scalar: %w", valueErr)
	}
	canonical.Value = value

	return nil
}

func scalarDecoderFor(tag string) (scalarDecoder, bool) {
	switch tag {
	case "!!bool":
		return decodeBoolean, true
	case "!!float":
		return decodeFloat, true
	case "!!int":
		return decodeInteger, true
	case "!!timestamp":
		return decodeTimestamp, true
	default:
		return nil, false
	}
}

func sortPairs(pairs []semanticPair) ([]semanticPair, error) {
	sortable, encodeErr := sortablePairs(pairs)
	if encodeErr != nil {
		return nil, fmt.Errorf("prepare canonical mapping order: %w", encodeErr)
	}

	slices.SortStableFunc(sortable, func(left, right sortablePair) int {
		return cmp.Compare(left.key, right.key)
	})
	for index := range sortable {
		pairs[index] = sortable[index].pair
	}

	return pairs, nil
}

func sortablePairs(pairs []semanticPair) ([]sortablePair, error) {
	sortable := make([]sortablePair, len(pairs))
	for index := range pairs {
		encoded, encodeErr := json.Marshal(pairs[index])
		if encodeErr != nil {
			return nil, fmt.Errorf("encode canonical mapping pair: %w", encodeErr)
		}
		sortable[index] = sortablePair{pair: pairs[index], key: string(encoded)}
	}

	return sortable, nil
}

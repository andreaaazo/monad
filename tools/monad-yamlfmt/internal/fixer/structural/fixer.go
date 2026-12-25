// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package structural applies ordered YAML AST transformations in one pass.
//
//nolint:maintidx // Decode-transform-encode stages remain explicit transaction boundaries.
package structural

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/blockscalar"
)

const (
	indexedErrorFormat = "%w at index %d"
	sequenceIndent     = 2
)

var (
	errDuplicateNodeFixer  = errors.New("structural fixer: duplicate node fixer")
	errEmptyNodeFixerName  = errors.New("structural fixer: node fixer has no name")
	errNilNodeFixer        = errors.New("structural fixer: node fixer is nil")
	errNilNormalizer       = errors.New("structural fixer: normalizer is nil")
	errNilNormalizerOutput = errors.New(
		"structural fixer: normalizer returned nil output",
	)
	errNoNodeFixers = errors.New("structural fixer: no node fixers configured")
)

// NodeFixer defines one transformation over a decoded YAML document.
type NodeFixer interface {
	ApplyNode(ctx context.Context, document *yaml.Node) error
	Name() string
}

// Normalizer reapplies the configured yamlfmt presentation rules.
type Normalizer func(ctx context.Context, source []byte) ([]byte, error)

// Fixer composes structural YAML transformations.
type Fixer struct {
	normalize Normalizer
	fixers    []NodeFixer
}

// New creates one structural stage containing validated AST fixers.
func New(normalize Normalizer, nodeFixers ...NodeFixer) (*Fixer, error) {
	if normalize == nil {
		return nil, errNilNormalizer
	}
	if len(nodeFixers) == 0 {
		return nil, errNoNodeFixers
	}
	if validationErr := validateNodeFixers(nodeFixers); validationErr != nil {
		return nil, fmt.Errorf("validate node fixers: %w", validationErr)
	}

	return &Fixer{
		fixers:    append([]NodeFixer(nil), nodeFixers...),
		normalize: normalize,
	}, nil
}

// Apply decodes, transforms, encodes, and normalizes a YAML stream.
func (fixer *Fixer) Apply(
	ctx context.Context,
	source []byte,
) ([]byte, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf("structural fixer: canceled: %w", contextErr)
	}
	if len(source) == 0 {
		return make([]byte, 0), nil
	}

	documents, decodeErr := fixer.decodeDocuments(ctx, source)
	if decodeErr != nil {
		return nil, fmt.Errorf("decode structural input: %w", decodeErr)
	}
	if len(documents) == 0 {
		return bytes.Clone(source), nil
	}

	encoded, encodeErr := encodeDocuments(documents)
	if encodeErr != nil {
		return nil, fmt.Errorf("encode structural result: %w", encodeErr)
	}

	normalized, normalizeErr := fixer.normalizeContent(ctx, encoded)
	if normalizeErr != nil {
		return nil, fmt.Errorf("normalize structural content: %w", normalizeErr)
	}

	return normalized, nil
}

// Name returns the stable pipeline-stage name.
func (*Fixer) Name() string {
	return "structural-yaml"
}

func (fixer *Fixer) applyNodeFixers(
	ctx context.Context,
	document *yaml.Node,
) error {
	for _, nodeFixer := range fixer.fixers {
		applyErr := nodeFixer.ApplyNode(ctx, document)
		if applyErr != nil {
			return fmt.Errorf("%s: %w", nodeFixer.Name(), applyErr)
		}
	}

	return nil
}

func closeEncoder(encoder *yaml.Encoder) error {
	if closeErr := encoder.Close(); closeErr != nil {
		return fmt.Errorf("close YAML encoder: %w", closeErr)
	}

	return nil
}

func (fixer *Fixer) decodeDocuments(
	ctx context.Context,
	source []byte,
) ([]*yaml.Node, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.SetScanBlockScalarAsLiteral(true)
	documents := make([]*yaml.Node, 0, 1)

	for {
		document, finished, decodeErr := decodeNextDocument(ctx, decoder)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode next document: %w", decodeErr)
		}
		if finished {
			return documents, nil
		}
		if applyErr := fixer.applyNodeFixers(ctx, document); applyErr != nil {
			return nil, fmt.Errorf("apply structural transformations: %w", applyErr)
		}
		documents = append(documents, document)
	}
}

func decodeNextDocument(
	ctx context.Context,
	decoder *yaml.Decoder,
) (*yaml.Node, bool, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, false, fmt.Errorf("decode YAML stream canceled: %w", contextErr)
	}

	document := new(yaml.Node)
	decodeErr := decoder.Decode(document)
	if errors.Is(decodeErr, io.EOF) {
		return document, true, nil
	}
	if decodeErr != nil {
		return nil, false, fmt.Errorf("decode YAML stream: %w", decodeErr)
	}

	return document, false, nil
}

func encodeDocuments(documents []*yaml.Node) ([]byte, error) {
	var encoded bytes.Buffer
	encoder := yaml.NewEncoder(&encoded)
	encoder.SetAssumeBlockAsLiteral(true)
	encoder.SetIndent(sequenceIndent)

	for index, document := range documents {
		blockscalar.DoubleFirstBreak(document)
		encodeErr := encoder.Encode(document)
		if encodeErr != nil {
			return nil, errors.Join(
				fmt.Errorf("encode YAML document %d: %w", index+1, encodeErr),
				closeEncoder(encoder),
			)
		}
	}
	if closeErr := closeEncoder(encoder); closeErr != nil {
		return nil, fmt.Errorf("finalize YAML stream: %w", closeErr)
	}

	return encoded.Bytes(), nil
}

func (fixer *Fixer) normalizeContent(
	ctx context.Context,
	encoded []byte,
) ([]byte, error) {
	normalized, normalizeErr := fixer.normalize(ctx, encoded)
	if normalizeErr != nil {
		return nil, fmt.Errorf("normalize structural result: %w", normalizeErr)
	}
	if normalized == nil {
		return nil, errNilNormalizerOutput
	}

	return normalized, nil
}

func validateNodeFixer(index int, nodeFixer NodeFixer) error {
	if nodeFixer == nil {
		return fmt.Errorf(indexedErrorFormat, errNilNodeFixer, index)
	}
	if nodeFixer.Name() == "" {
		return fmt.Errorf(indexedErrorFormat, errEmptyNodeFixerName, index)
	}

	return nil
}

func validateNodeFixers(nodeFixers []NodeFixer) error {
	seenNames := make(map[string]struct{}, len(nodeFixers))
	for index, nodeFixer := range nodeFixers {
		if validationErr := validateNodeFixer(index, nodeFixer); validationErr != nil {
			return fmt.Errorf("validate node fixer: %w", validationErr)
		}

		name := nodeFixer.Name()
		if _, exists := seenNames[name]; exists {
			return fmt.Errorf("%w: %s", errDuplicateNodeFixer, name)
		}
		seenNames[name] = struct{}{}
	}

	return nil
}

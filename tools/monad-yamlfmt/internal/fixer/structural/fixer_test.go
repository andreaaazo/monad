// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package structural

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"
)

var errTestStructuralFailure = errors.New("failure")

type nodeFixerStub struct {
	apply func(context.Context, *yaml.Node) error
	name  string
}

type transformationFailureCase struct {
	fixer      NodeFixer
	target     error
	name       string
	want       string
	normalizer Normalizer
	source     []byte
}

func (stub nodeFixerStub) ApplyNode(ctx context.Context, document *yaml.Node) error {
	if applyErr := stub.apply(ctx, document); applyErr != nil {
		return fmt.Errorf("apply node fixture: %w", applyErr)
	}

	return nil
}

func (stub nodeFixerStub) Name() string {
	return stub.name
}

func TestNewRejectsInvalidStructuralContracts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		target     error
		name       string
		normalizer Normalizer
		fixers     []NodeFixer
	}{
		{
			name:   "nil normalizer",
			fixers: []NodeFixer{passthroughNodeFixer("one")},
			target: errNilNormalizer,
		},
		{name: "no fixers", normalizer: passthroughNormalizer, target: errNoNodeFixers},
		{
			name:       "nil fixer",
			normalizer: passthroughNormalizer,
			fixers:     []NodeFixer{nil},
			target:     errNilNodeFixer,
		},
		{
			name:       "empty fixer name",
			normalizer: passthroughNormalizer,
			fixers:     []NodeFixer{passthroughNodeFixer("")},
			target:     errEmptyNodeFixerName,
		},
		{
			name:       "duplicate fixer",
			normalizer: passthroughNormalizer,
			fixers:     []NodeFixer{passthroughNodeFixer("same"), passthroughNodeFixer("same")},
			target:     errDuplicateNodeFixer,
		},
	}

	for _, testCase := range testCases {
		_, creationErr := New(testCase.normalizer, testCase.fixers...)
		if !errors.Is(creationErr, testCase.target) {
			t.Errorf("New() %s error = %v, want %v", testCase.name, creationErr, testCase.target)
		}
	}
}

func TestNewCopiesNodeFixers(t *testing.T) {
	t.Parallel()

	fixers := []NodeFixer{passthroughNodeFixer("original")}
	created, creationErr := New(passthroughNormalizer, fixers...)
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	fixers[0] = passthroughNodeFixer("replacement")
	if created.fixers[0].Name() != "original" {
		t.Errorf("fixer = %q", created.fixers[0].Name())
	}
}

func TestApplyProcessesEveryDocumentAndNormalizes(t *testing.T) {
	t.Parallel()

	values := make([]string, 0, 2)
	nodeFixer := nodeFixerStub{
		name: "record",
		apply: func(_ context.Context, document *yaml.Node) error {
			values = append(values, document.Content[0].Content[1].Value)

			return nil
		},
	}
	normalized := false
	normalizer := func(_ context.Context, source []byte) ([]byte, error) {
		normalized = true

		return append([]byte("normalized:\n"), source...), nil
	}
	created, creationErr := New(normalizer, nodeFixer)
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	result, applyErr := created.Apply(
		context.Background(),
		[]byte("---\nkey: one\n---\nkey: two\n"),
	)
	if applyErr != nil {
		t.Fatalf("Apply() error = %v", applyErr)
	}
	if !normalized || !reflect.DeepEqual(values, []string{"one", "two"}) {
		t.Errorf("normalized = %t, values = %#v", normalized, values)
	}
	if !bytes.HasPrefix(result, []byte("normalized:\n")) {
		t.Errorf("Apply() = %q", result)
	}
	if created.Name() != "structural-yaml" {
		t.Errorf("Name() = %q", created.Name())
	}
}

func TestApplyHandlesEmptyAndCommentOnlyStreams(t *testing.T) {
	t.Parallel()

	created, creationErr := New(passthroughNormalizer, passthroughNodeFixer("noop"))
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	for _, source := range [][]byte{nil, []byte(" \n")} {
		result, applyErr := created.Apply(context.Background(), source)
		if applyErr != nil {
			t.Fatalf("Apply(%q) error = %v", source, applyErr)
		}
		if !bytes.Equal(result, source) {
			t.Errorf("Apply(%q) = %q", source, result)
		}
	}
}

func TestApplyPropagatesTransformationFailures(t *testing.T) {
	t.Parallel()

	testCases := []transformationFailureCase{
		{
			name:       "malformed YAML",
			normalizer: passthroughNormalizer,
			fixer:      passthroughNodeFixer("noop"),
			source:     []byte("key: ["),
			want:       "decode structural input",
		},
		{
			name:       "node fixer",
			normalizer: passthroughNormalizer,
			fixer: nodeFixerStub{
				name:  "broken",
				apply: func(context.Context, *yaml.Node) error { return errTestStructuralFailure },
			},
			source: []byte("key: value\n"),
			target: errTestStructuralFailure,
			want:   "broken",
		},
		{
			name: "normalizer error",
			normalizer: func(context.Context, []byte) ([]byte, error) {
				return nil, errTestStructuralFailure
			},
			fixer:  passthroughNodeFixer("noop"),
			source: []byte("key: value\n"),
			target: errTestStructuralFailure,
			want:   "normalize structural content",
		},
		{
			name:       "nil normalized output",
			normalizer: func(context.Context, []byte) ([]byte, error) { return nil, nil },
			fixer:      passthroughNodeFixer("noop"),
			source:     []byte("key: value\n"),
			target:     errNilNormalizerOutput,
			want:       errNilNormalizerOutput.Error(),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertTransformationFailure(t, &testCase)
		})
	}
}

func TestApplyRejectsCanceledContext(t *testing.T) {
	t.Parallel()

	created, creationErr := New(passthroughNormalizer, passthroughNodeFixer("noop"))
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, applyErr := created.Apply(ctx, []byte("key: value\n"))
	if !errors.Is(applyErr, context.Canceled) {
		t.Errorf("Apply() error = %v", applyErr)
	}
}

func TestDecodeAndEncodeHelpersReportFailures(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	decoder := yaml.NewDecoder(strings.NewReader("key: value\n"))
	document, finished, decodeErr := decodeNextDocument(ctx, decoder)
	if !errors.Is(decodeErr, context.Canceled) || document != nil || finished {
		t.Errorf(
			"decodeNextDocument() = document %#v, finished %t, error %v",
			document,
			finished,
			decodeErr,
		)
	}

	invalid := &yaml.Node{Kind: 255}
	if _, encodeErr := encodeDocuments([]*yaml.Node{invalid}); encodeErr == nil {
		t.Error("encodeDocuments() error = nil")
	}
}

type failingWriter struct {
	err error
}

func (writer failingWriter) Write([]byte) (int, error) {
	return 0, writer.err
}

func TestCloseEncoderWrapsWriterFailure(t *testing.T) {
	t.Parallel()

	failure := io.ErrClosedPipe
	encoder := yaml.NewEncoder(failingWriter{err: failure})
	encodeErr := encoder.Encode(map[string]string{"key": "value"})
	if encodeErr == nil || !strings.Contains(encodeErr.Error(), failure.Error()) {
		t.Errorf("Encode() error = %v", encodeErr)
	}
	closeErr := closeEncoder(encoder)
	if closeErr == nil || !strings.Contains(closeErr.Error(), failure.Error()) {
		t.Errorf("closeEncoder() error = %v", closeErr)
	}
}

func assertTransformationFailure(t *testing.T, testCase *transformationFailureCase) {
	t.Helper()

	created, creationErr := New(testCase.normalizer, testCase.fixer)
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	_, applyErr := created.Apply(context.Background(), testCase.source)
	if applyErr == nil || !strings.Contains(applyErr.Error(), testCase.want) {
		t.Errorf("Apply() error = %v, want %q", applyErr, testCase.want)
	}
	if testCase.target != nil && !errors.Is(applyErr, testCase.target) {
		t.Errorf("Apply() error = %v, want target %v", applyErr, testCase.target)
	}
}

func passthroughNodeFixer(name string) nodeFixerStub {
	return nodeFixerStub{name: name, apply: func(context.Context, *yaml.Node) error { return nil }}
}

func passthroughNormalizer(_ context.Context, source []byte) ([]byte, error) {
	return append([]byte(nil), source...), nil
}

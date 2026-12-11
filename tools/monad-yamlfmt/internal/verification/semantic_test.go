// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package verification

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"
)

func TestVerifyAcceptsPresentationOnlyDifferences(t *testing.T) {
	t.Parallel()

	before := []byte(`---
integer: 1
boolean: true
float: 1.50
timestamp: 2026-01-02T03:04:05Z
nothing:
sequence: [one, two]
...
`)
	after := []byte(`---
# Mapping order and presentation intentionally differ.
sequence:
  - one
  - two
nothing: null
timestamp: 2026-01-02T04:04:05+01:00
float: 1.5
boolean: TRUE
integer: 0x1
...
`)
	if verifyErr := NewSemantic().Verify(context.Background(), before, after); verifyErr != nil {
		t.Errorf("Verify() error = %v", verifyErr)
	}
}

func TestVerifyRejectsSemanticChanges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		before string
		after  string
		name   string
	}{
		{name: "scalar", before: "value: one\n", after: "value: two\n"},
		{name: "document count", before: "---\na: one\n", after: "---\na: one\n---\nb: two\n"},
		{name: "sequence order", before: "values: [one, two]\n", after: "values: [two, one]\n"},
		{
			name:   "anchor name",
			before: "value: &one text\ncopy: *one\n",
			after:  "value: &two text\ncopy: *two\n",
		},
	}
	for _, testCase := range testCases {
		verifyErr := NewSemantic().Verify(
			context.Background(),
			[]byte(testCase.before),
			[]byte(testCase.after),
		)
		if !errors.Is(verifyErr, errSemanticChange) {
			t.Errorf("Verify() %s error = %v", testCase.name, verifyErr)
		}
	}
}

func TestVerifyWrapsSourceAndResultDecodeFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		want   string
		before []byte
		after  []byte
	}{
		{
			name:   "source",
			before: []byte("value: ["),
			after:  []byte("value: ok\n"),
			want:   "decode source",
		},
		{
			name:   "result",
			before: []byte("value: ok\n"),
			after:  []byte("value: ["),
			want:   "decode result",
		},
	}
	for _, testCase := range testCases {
		verifyErr := NewSemantic().Verify(context.Background(), testCase.before, testCase.after)
		if verifyErr == nil || !strings.Contains(verifyErr.Error(), testCase.want) {
			t.Errorf("Verify() %s error = %v", testCase.name, verifyErr)
		}
	}
}

func TestVerifyHonorsCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	verifyErr := NewSemantic().Verify(ctx, []byte("value: one\n"), []byte("value: one\n"))
	if !errors.Is(verifyErr, context.Canceled) {
		t.Errorf("Verify() error = %v", verifyErr)
	}
}

func TestCanonicalScalarNormalizesCoreYAMLTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		node *yaml.Node
		want string
		name string
	}{
		{name: "null", node: scalarNode("!!null", "~"), want: "null"},
		{name: "Boolean", node: scalarNode("!!bool", "TRUE"), want: "true"},
		{name: "floating point", node: scalarNode("!!float", "1.5"), want: "3ff8000000000000"},
		{name: "not a number", node: scalarNode("!!float", ".nan"), want: "nan"},
		{name: "integer", node: scalarNode("!!int", "0x10"), want: "int:16"},
		{
			name: "timestamp",
			node: scalarNode("!!timestamp", "2026-01-02T04:04:05+01:00"),
			want: "2026-01-02T03:04:05Z",
		},
		{name: "custom", node: scalarNode("!custom", "raw"), want: "raw"},
	}
	for _, testCase := range testCases {
		value, scalarErr := canonicalScalar(testCase.node)
		if scalarErr != nil || value != testCase.want {
			t.Errorf("canonicalScalar() %s = %q, %v", testCase.name, value, scalarErr)
		}
	}
}

func TestCanonicalScalarRejectsMalformedTypedValues(t *testing.T) {
	t.Parallel()

	for _, node := range []*yaml.Node{
		scalarNode("!!bool", "invalid"),
		scalarNode("!!float", "invalid"),
		scalarNode("!!int", "invalid"),
		scalarNode("!!timestamp", "invalid"),
	} {
		if _, scalarErr := canonicalScalar(node); scalarErr == nil {
			t.Errorf("canonicalScalar(%s) error = nil", node.Tag)
		}
	}
}

func TestCanonicalizeBuildsSortedSemanticTree(t *testing.T) {
	t.Parallel()

	node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		scalarNode("!!str", "z"), scalarNode("!!str", "last"),
		scalarNode("!!str", "a"), scalarNode("!!str", "first"),
	}}
	canonical, canonicalErr := canonicalize(context.Background(), node)
	if canonicalErr != nil {
		t.Fatalf("canonicalize() error = %v", canonicalErr)
	}
	if len(canonical.Pairs) != 2 || canonical.Pairs[0].Key.Value != "a" {
		t.Errorf("canonical = %#v", canonical)
	}

	pairs := append([]semanticPair(nil), canonical.Pairs...)
	sorted, sortErr := sortPairs(pairs)
	if sortErr != nil || !reflect.DeepEqual(sorted, canonical.Pairs) {
		t.Errorf("sortPairs() = %#v, %v", sorted, sortErr)
	}
}

func TestCanonicalizeRejectsInvalidNodes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		target   error
		node     *yaml.Node
		name     string
		canceled bool
	}{
		{
			name:     "canceled",
			node:     scalarNode("!!str", "value"),
			target:   context.Canceled,
			canceled: true,
		},
		{name: "nil", target: errNilNode},
		{name: "unsupported kind", node: &yaml.Node{Kind: 255}, target: errUnsupportedKind},
		{
			name: "malformed mapping",
			node: &yaml.Node{
				Kind:    yaml.MappingNode,
				Content: []*yaml.Node{scalarNode("!!str", "key")},
			},
			target: errMalformedMapping,
		},
		{
			name:   "nil sequence child",
			node:   &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{nil}},
			target: errNilNode,
		},
	}
	for _, testCase := range testCases {
		ctx := t.Context()
		if testCase.canceled {
			ctx = canceledContext()
		}
		_, canonicalErr := canonicalize(ctx, testCase.node)
		if !errors.Is(canonicalErr, testCase.target) {
			t.Errorf("canonicalize() %s error = %v", testCase.name, canonicalErr)
		}
	}
}

func TestCanonicalizePairReportsKeyAndValueFailures(t *testing.T) {
	t.Parallel()

	valid := scalarNode("!!str", "value")
	_, pairErr := canonicalizePair(context.Background(), nil, valid)
	if !errors.Is(pairErr, errNilNode) || !strings.Contains(pairErr.Error(), "mapping key") {
		t.Errorf("canonicalizePair(nil key) error = %v", pairErr)
	}
	_, pairErr = canonicalizePair(context.Background(), valid, nil)
	if !errors.Is(pairErr, errNilNode) || !strings.Contains(pairErr.Error(), "mapping value") {
		t.Errorf("canonicalizePair(nil value) error = %v", pairErr)
	}
	_, pairsErr := canonicalizePairs(context.Background(), []*yaml.Node{nil, valid})
	if !errors.Is(pairsErr, errNilNode) {
		t.Errorf("canonicalizePairs() error = %v", pairsErr)
	}
}

func TestPopulateNodeSupportsAliasAndDocumentChildren(t *testing.T) {
	t.Parallel()

	alias := &yaml.Node{Kind: yaml.AliasNode, Value: "reference", Anchor: "alias-anchor"}
	canonicalAlias := newSemanticNode(alias)
	populateErr := populateNode(context.Background(), alias, canonicalAlias)
	if populateErr != nil {
		t.Fatalf("populateNode(alias) error = %v", populateErr)
	}
	if canonicalAlias.Alias != "reference" || canonicalAlias.Anchor != "alias-anchor" {
		t.Errorf("alias = %#v", canonicalAlias)
	}

	document := &yaml.Node{
		Kind:    yaml.DocumentNode,
		Content: []*yaml.Node{scalarNode("!!str", "value")},
	}
	canonicalDocument := newSemanticNode(document)
	populateErr = populateNode(context.Background(), document, canonicalDocument)
	if populateErr != nil {
		t.Fatalf("populateNode(document) error = %v", populateErr)
	}
	if len(canonicalDocument.Children) != 1 {
		t.Errorf("document = %#v", canonicalDocument)
	}
}

func TestScalarDecoderLookup(t *testing.T) {
	t.Parallel()

	for _, tag := range []string{"!!bool", "!!float", "!!int", "!!timestamp"} {
		if decoder, known := scalarDecoderFor(tag); !known || decoder == nil {
			t.Errorf("scalarDecoderFor(%q) = %v, %t", tag, decoder, known)
		}
	}
	if decoder, known := scalarDecoderFor("!!str"); known || decoder != nil {
		t.Errorf("scalarDecoderFor(string) = %v, %t", decoder, known)
	}
}

func TestDecodeNextDocumentReportsEOFAndMalformedInput(t *testing.T) {
	t.Parallel()

	decoder := yaml.NewDecoder(strings.NewReader("value: true\n"))
	_, finished, decodeErr := decodeNextDocument(context.Background(), decoder)
	if decodeErr != nil || finished {
		t.Errorf("decodeNextDocument(first) = finished %t, error %v", finished, decodeErr)
	}
	_, finished, decodeErr = decodeNextDocument(context.Background(), decoder)
	if decodeErr != nil || !finished {
		t.Errorf("decodeNextDocument(EOF) = finished %t, error %v", finished, decodeErr)
	}
	malformed := yaml.NewDecoder(strings.NewReader("value: ["))
	if _, _, parseErr := decodeNextDocument(context.Background(), malformed); parseErr == nil {
		t.Error("decodeNextDocument(malformed) error = nil")
	}
}

func TestSortablePairsProducesStableJSONKeys(t *testing.T) {
	t.Parallel()

	pair := semanticPair{Key: &semanticNode{Kind: uint32(yaml.ScalarNode), Value: "key"}}
	sortable, encodeErr := sortablePairs([]semanticPair{pair})
	if encodeErr != nil {
		t.Fatalf("sortablePairs() error = %v", encodeErr)
	}
	if len(sortable) != 1 || sortable[0].key == "" || !reflect.DeepEqual(sortable[0].pair, pair) {
		t.Errorf("sortablePairs() = %#v", sortable)
	}
}

func scalarNode(tag, value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

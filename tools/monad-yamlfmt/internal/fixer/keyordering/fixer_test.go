// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and local fixtures are the executable specification; production metrics do not improve them.
package keyordering

import (
	"context"
	"errors"
	"monad-yamlfmt/internal/yamlwalk"
	"reflect"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"
)

func TestApplyNodeSortsNestedMappingsStably(t *testing.T) {
	t.Parallel()

	nested := mapping("z", "last", "a", "first")
	document := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		key("z"), nested,
		key("a"),
		{Kind: yaml.ScalarNode, Value: "first"},
		key("a"),
		{Kind: yaml.ScalarNode, Value: "second"},
	}}
	fixer := New()
	if applyErr := fixer.ApplyNode(context.Background(), document); applyErr != nil {
		t.Fatalf("ApplyNode() error = %v", applyErr)
	}
	if got := mappingKeys(document); !reflect.DeepEqual(got, []string{"a", "a", "z"}) {
		t.Errorf("root keys = %#v", got)
	}
	if got := mappingKeys(nested); !reflect.DeepEqual(got, []string{"a", "z"}) {
		t.Errorf("nested keys = %#v", got)
	}
	if document.Content[1].Value != "first" || document.Content[3].Value != "second" {
		t.Error("stable order for duplicate keys was not retained")
	}
	if fixer.Name() != "key-ordering" {
		t.Errorf("Name() = %q", fixer.Name())
	}
}

func TestApplyNodeRejectsComplexKeys(t *testing.T) {
	t.Parallel()

	document := &yaml.Node{Kind: yaml.MappingNode, Line: 4, Content: []*yaml.Node{
		{Kind: yaml.SequenceNode},
		{Kind: yaml.ScalarNode},
	}}
	applyErr := New().ApplyNode(context.Background(), document)
	if !errors.Is(applyErr, errComplexKey) {
		t.Errorf("ApplyNode() error = %v", applyErr)
	}
}

func TestApplyNodeProtectsAnchorDeclarationOrder(t *testing.T) {
	t.Parallel()

	anchor := &yaml.Node{Kind: yaml.MappingNode, Anchor: "defaults"}
	alias := &yaml.Node{Kind: yaml.AliasNode, Value: "defaults", Alias: anchor}
	unsafe := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		key("z-anchor"), anchor,
		key("a-alias"), alias,
	}}
	applyErr := New().ApplyNode(context.Background(), unsafe)
	if !errors.Is(applyErr, errAliasBeforeAnchor) {
		t.Errorf("ApplyNode() error = %v", applyErr)
	}

	safe := &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{anchor, alias}}
	if safeErr := New().ApplyNode(context.Background(), safe); safeErr != nil {
		t.Errorf("ApplyNode() safe error = %v", safeErr)
	}
}

func TestAliasNameSupportsDecoderRepresentations(t *testing.T) {
	t.Parallel()

	anchor := &yaml.Node{Anchor: "indirect"}
	testCases := []struct {
		node *yaml.Node
		want string
	}{
		{node: &yaml.Node{Value: "direct", Alias: anchor}, want: "direct"},
		{node: &yaml.Node{Alias: anchor}, want: "indirect"},
		{node: &yaml.Node{}, want: ""},
	}
	for _, testCase := range testCases {
		if got := aliasName(testCase.node); got != testCase.want {
			t.Errorf("aliasName() = %q, want %q", got, testCase.want)
		}
	}
}

func TestVisitorsHandleNonMappingAndRecordAnchors(t *testing.T) {
	t.Parallel()

	sortVisitor := mappingSortVisitor{}
	if leaveErr := sortVisitor.Leave(context.Background(), key("value"), yamlwalk.MappingValue); leaveErr != nil {
		t.Errorf("Leave() error = %v", leaveErr)
	}
	if enterErr := sortVisitor.Enter(context.Background(), key("value"), yamlwalk.MappingValue); enterErr != nil {
		t.Errorf("Enter() error = %v", enterErr)
	}

	visitor := &aliasOrderVisitor{declaredAnchors: make(map[string]struct{})}
	anchored := &yaml.Node{Kind: yaml.ScalarNode, Anchor: "anchor"}
	if enterErr := visitor.Enter(context.Background(), anchored, yamlwalk.SequenceElement); enterErr != nil {
		t.Fatalf("Enter() error = %v", enterErr)
	}
	if _, exists := visitor.declaredAnchors["anchor"]; !exists {
		t.Error("anchor was not recorded")
	}
	if leaveErr := visitor.Leave(context.Background(), anchored, yamlwalk.SequenceElement); leaveErr != nil {
		t.Errorf("Leave() error = %v", leaveErr)
	}
}

func key(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func mapping(entries ...string) *yaml.Node {
	content := make([]*yaml.Node, 0, len(entries))
	var keyValue string
	for index, entry := range entries {
		if index%2 == 0 {
			keyValue = entry

			continue
		}
		content = append(content, key(keyValue), &yaml.Node{
			Kind:  yaml.ScalarNode,
			Value: entry,
		})
	}

	return &yaml.Node{Kind: yaml.MappingNode, Content: content}
}

func mappingKeys(node *yaml.Node) []string {
	keys := make([]string, 0, len(node.Content)/2)
	for index := 0; index < len(node.Content); index += 2 {
		keys = append(keys, node.Content[index].Value)
	}

	return keys
}

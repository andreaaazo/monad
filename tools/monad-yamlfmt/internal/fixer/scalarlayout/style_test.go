// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package scalarlayout

import (
	"context"
	"errors"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/yamlwalk"
)

func TestStyleFixerFoldsOnlyEligibleScalarValues(t *testing.T) {
	t.Parallel()

	key := stringNode("long mapping key", yaml.DoubleQuotedStyle)
	value := stringNode("long scalar value", yaml.DoubleQuotedStyle)
	document := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{key, value}}
	fixer := NewStyle(8)
	if applyErr := fixer.ApplyNode(context.Background(), document); applyErr != nil {
		t.Fatalf("ApplyNode() error = %v", applyErr)
	}
	if value.Style&yaml.FoldedStyle == 0 || value.Style&yaml.DoubleQuotedStyle != 0 {
		t.Errorf("value style = %v", value.Style)
	}
	if key.Style&yaml.FoldedStyle != 0 {
		t.Errorf("key style = %v", key.Style)
	}
	if fixer.Name() != "scalar-layout-style" {
		t.Errorf("Name() = %q", fixer.Name())
	}
}

func TestStyleFixerRejectsInvalidWidthAndCancellation(t *testing.T) {
	t.Parallel()

	applyErr := NewStyle(0).ApplyNode(context.Background(), stringNode("long value", 0))
	if !errors.Is(applyErr, errInvalidMaximumWidth) {
		t.Errorf("ApplyNode() invalid width error = %v", applyErr)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	applyErr = NewStyle(1).ApplyNode(ctx, stringNode("long value", 0))
	if !errors.Is(applyErr, context.Canceled) {
		t.Errorf("ApplyNode() canceled error = %v", applyErr)
	}
}

func TestShouldFoldRequiresSafeLongPlainString(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		configure func(*yaml.Node)
		name      string
		want      bool
	}{
		{name: "eligible", want: true},
		{name: "short", configure: func(node *yaml.Node) { node.Value = "a b" }},
		{name: "non scalar", configure: func(node *yaml.Node) { node.Kind = yaml.SequenceNode }},
		{name: "non string", configure: func(node *yaml.Node) { node.Tag = "!!int" }},
		{name: "literal", configure: func(node *yaml.Node) { node.Style = yaml.LiteralStyle }},
		{
			name:      "already folded",
			configure: func(node *yaml.Node) { node.Style = yaml.FoldedStyle },
		},
		{name: "no spaces", configure: func(node *yaml.Node) { node.Value = "abcdefghijk" }},
		{name: "double spaces", configure: func(node *yaml.Node) { node.Value = "long  value" }},
		{name: "trimmed", configure: func(node *yaml.Node) { node.Value = " long value" }},
		{name: "line break", configure: func(node *yaml.Node) { node.Value = "long\nvalue" }},
	}

	for _, testCase := range testCases {
		node := stringNode("long scalar value", 0)
		if testCase.configure != nil {
			testCase.configure(node)
		}
		if got := shouldFold(node, 8); got != testCase.want {
			t.Errorf("%s: shouldFold() = %t, want %t", testCase.name, got, testCase.want)
		}
	}
}

func TestStyleHelpersUseRuneWidthAndStructuralPosition(t *testing.T) {
	t.Parallel()

	node := stringNode("è è", 0)
	node.Column = 3
	if got := renderedWidth(node); got != 5 {
		t.Errorf("renderedWidth() = %d, want 5", got)
	}
	if isScalarValue(yamlwalk.Root) || isScalarValue(yamlwalk.MappingKey) {
		t.Error("non-value position accepted")
	}
	if !isScalarValue(yamlwalk.DocumentContent) || !isScalarValue(yamlwalk.SequenceElement) {
		t.Error("value position rejected")
	}
	if safeFoldedValue("") || safeFoldedValue("word") || !safeFoldedValue("two words") {
		t.Error("safeFoldedValue() classification mismatch")
	}
}

func TestStyleVisitorNoOpCallbacks(t *testing.T) {
	t.Parallel()

	fixer := NewStyle(80)
	enterErr := fixer.Enter(
		context.Background(),
		stringNode("short value", 0),
		yamlwalk.MappingValue,
	)
	if enterErr != nil {
		t.Errorf("Enter() error = %v", enterErr)
	}
	if leaveErr := fixer.Leave(context.Background(), nil, yamlwalk.Root); leaveErr != nil {
		t.Errorf("Leave() error = %v", leaveErr)
	}
}

func stringNode(value string, style yaml.Style) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: style}
}

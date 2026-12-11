// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package quotedstrings

import (
	"context"
	"errors"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/yamlwalk"
)

func TestApplyNodeRemovesSafeValueQuotesAndPreservesKeys(t *testing.T) {
	t.Parallel()

	key := quotedString("key")
	value := quotedString("ordinary value")
	document := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{key, value}}
	fixer := New(false)
	if applyErr := fixer.ApplyNode(context.Background(), document); applyErr != nil {
		t.Fatalf("ApplyNode() error = %v", applyErr)
	}
	if key.Style&yaml.DoubleQuotedStyle == 0 {
		t.Error("mapping key quote style was removed")
	}
	if value.Style&yaml.DoubleQuotedStyle != 0 {
		t.Error("mapping value quote style was retained")
	}
	if fixer.Name() != "quoted-strings" {
		t.Errorf("Name() = %q", fixer.Name())
	}
}

func TestFixerCanCheckMappingKeys(t *testing.T) {
	t.Parallel()

	key := quotedString("key")
	enterErr := New(true).Enter(context.Background(), key, yamlwalk.MappingKey)
	if enterErr != nil {
		t.Fatalf("Enter() error = %v", enterErr)
	}
	if key.Style&yaml.DoubleQuotedStyle != 0 {
		t.Errorf("key style = %v", key.Style)
	}
}

func TestRemoveRedundantQuoteStyleEnforcesSafetyRules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		configure  func(*yaml.Node)
		name       string
		wantQuoted bool
	}{
		{name: "ordinary string"},
		{
			name:      "single quote",
			configure: func(node *yaml.Node) { node.Style = yaml.SingleQuotedStyle },
		},
		{
			name:       "truthy token",
			wantQuoted: true,
			configure:  func(node *yaml.Node) { node.Value = "YeS" },
		},
		{
			name:      "explicitly tagged truthy token",
			configure: func(node *yaml.Node) { node.Value = "on"; node.Style |= yaml.TaggedStyle },
		},
		{
			name:       "non scalar",
			wantQuoted: true,
			configure:  func(node *yaml.Node) { node.Kind = yaml.SequenceNode },
		},
		{
			name:       "non string",
			wantQuoted: true,
			configure:  func(node *yaml.Node) { node.Tag = "!!int" },
		},
		{name: "plain string", configure: func(node *yaml.Node) { node.Style = 0 }},
	}

	for _, testCase := range testCases {
		node := quotedString("value")
		if testCase.configure != nil {
			testCase.configure(node)
		}
		removeRedundantQuoteStyle(node)
		quoted := node.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0
		if quoted != testCase.wantQuoted {
			t.Errorf("%s: style = %v, quoted = %t", testCase.name, node.Style, quoted)
		}
	}
}

func TestApplyNodePropagatesWalkFailure(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	applyErr := New(false).ApplyNode(ctx, quotedString("value"))
	if !errors.Is(applyErr, context.Canceled) {
		t.Errorf("ApplyNode() error = %v", applyErr)
	}
}

func TestTruthyTokenAndPositionPredicates(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"true", "FALSE", "yes", "No", "ON", "off"} {
		if !isTruthyToken(value) {
			t.Errorf("isTruthyToken(%q) = false", value)
		}
	}
	if isTruthyToken("truth") {
		t.Error("ordinary string recognized as truthy")
	}
	if New(false).shouldCheck(yamlwalk.MappingKey) {
		t.Error("mapping key unexpectedly enabled")
	}
	if !New(false).shouldCheck(yamlwalk.MappingValue) {
		t.Error("mapping value unexpectedly disabled")
	}
}

func quotedString(value string) *yaml.Node {
	return &yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   "!!str",
		Value: value,
		Style: yaml.DoubleQuotedStyle,
	}
}

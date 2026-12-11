// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package yamlwalk

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"
)

var errTestVisitorFailure = errors.New("visitor failure")

type recordingVisitor struct {
	enterErr error
	leaveErr error
	events   []string
}

func (visitor *recordingVisitor) Enter(
	_ context.Context,
	node *yaml.Node,
	position Position,
) error {
	visitor.events = append(visitor.events, fmt.Sprintf("enter:%d:%s", position, node.Value))

	return visitor.enterErr
}

func (visitor *recordingVisitor) Leave(
	_ context.Context,
	node *yaml.Node,
	position Position,
) error {
	visitor.events = append(visitor.events, fmt.Sprintf("leave:%d:%s", position, node.Value))

	return visitor.leaveErr
}

func TestWalkTraversesEveryStructuralPositionInOrder(t *testing.T) {
	t.Parallel()

	sequence := &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{scalar("item")}}
	mapping := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("key"), sequence}}
	document := &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{mapping}}
	visitor := &recordingVisitor{}

	if walkErr := Walk(context.Background(), document, visitor); walkErr != nil {
		t.Fatalf("Walk() error = %v", walkErr)
	}

	want := []string{
		"enter:0:", "enter:1:", "enter:2:key", "leave:2:key",
		"enter:3:", "enter:4:item", "leave:4:item", "leave:3:",
		"leave:1:", "leave:0:",
	}
	if !reflect.DeepEqual(visitor.events, want) {
		t.Errorf("events = %#v, want %#v", visitor.events, want)
	}
}

func TestWalkAcceptsAliasLeaf(t *testing.T) {
	t.Parallel()

	alias := &yaml.Node{Kind: yaml.AliasNode, Value: "anchor"}
	visitor := &recordingVisitor{}
	if walkErr := Walk(context.Background(), alias, visitor); walkErr != nil {
		t.Fatalf("Walk() error = %v", walkErr)
	}
	if len(visitor.events) != 2 {
		t.Errorf("events = %#v", visitor.events)
	}
}

func TestWalkRejectsInvalidContractsAndTrees(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		target   error
		node     *yaml.Node
		name     string
		visitor  bool
		canceled bool
	}{
		{name: "nil visitor", node: scalar("value"), target: errNilVisitor},
		{name: "nil node", visitor: true, target: errNilNode},
		{
			name:     "canceled",
			node:     scalar("value"),
			visitor:  true,
			target:   context.Canceled,
			canceled: true,
		},
		{
			name:    "unsupported kind",
			node:    &yaml.Node{Kind: 255},
			visitor: true,
			target:  errUnsupportedKind,
		},
		{
			name: "malformed mapping",
			node: &yaml.Node{
				Kind:    yaml.MappingNode,
				Line:    7,
				Content: []*yaml.Node{scalar("key")},
			},
			visitor: true,
			target:  errMalformedMapping,
		},
		{
			name:    "nil child",
			node:    &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{nil}},
			visitor: true,
			target:  errNilNode,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var visitor Visitor
			if testCase.visitor {
				visitor = &recordingVisitor{}
			}
			ctx := t.Context()
			if testCase.canceled {
				ctx = canceledContext()
			}
			walkErr := Walk(ctx, testCase.node, visitor)
			if !errors.Is(walkErr, testCase.target) {
				t.Errorf("Walk() error = %v, want target %v", walkErr, testCase.target)
			}
		})
	}
}

func TestWalkWrapsVisitorFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		visitor *recordingVisitor
		want    string
		name    string
	}{
		{
			name:    "enter",
			visitor: &recordingVisitor{enterErr: errTestVisitorFailure},
			want:    "enter node",
		},
		{
			name:    "leave",
			visitor: &recordingVisitor{leaveErr: errTestVisitorFailure},
			want:    "leave node",
		},
	}

	for _, testCase := range testCases {
		walkErr := Walk(
			context.Background(),
			&yaml.Node{Kind: yaml.ScalarNode, Line: 9},
			testCase.visitor,
		)
		if !errors.Is(walkErr, errTestVisitorFailure) ||
			!strings.Contains(walkErr.Error(), testCase.want) {
			t.Errorf("Walk() %s error = %v", testCase.name, walkErr)
		}
	}
}

func TestChildrenHelpersExposeDeterministicPositions(t *testing.T) {
	t.Parallel()

	key, value := scalar("key"), scalar("value")
	children, mappingErr := mappingChildren(
		&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{key, value}},
	)
	if mappingErr != nil {
		t.Fatalf("mappingChildren() error = %v", mappingErr)
	}
	if len(children) != 2 || children[0].position != MappingKey ||
		children[1].position != MappingValue {
		t.Errorf("children = %#v", children)
	}

	positioned := positionalChildren([]*yaml.Node{key, value}, SequenceElement)
	if len(positioned) != 2 || positioned[0].position != SequenceElement {
		t.Errorf("positionalChildren() = %#v", positioned)
	}
}

func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

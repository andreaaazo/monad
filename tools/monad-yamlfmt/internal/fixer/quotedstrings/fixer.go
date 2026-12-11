// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package quotedstrings removes redundant quotes from string values.
//
//nolint:maintidx // Small visitor callbacks are clearer than metric-driven fragmentation.
package quotedstrings

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/yamlwalk"
)

// Fixer removes quotes when the YAML encoder can safely emit a plain scalar.
type Fixer struct {
	checkKeys bool
}

// New creates a quoted-strings fixer.
//
// The checkKeys value must match yamllint's quoted-strings.check-keys option.
func New(checkKeys bool) Fixer {
	return Fixer{checkKeys: checkKeys}
}

// ApplyNode removes presentation-only quote styles from eligible strings.
func (fixer Fixer) ApplyNode(
	ctx context.Context,
	document *yaml.Node,
) error {
	if walkErr := yamlwalk.Walk(ctx, document, fixer); walkErr != nil {
		return fmt.Errorf("apply quoted-strings rule: %w", walkErr)
	}

	return nil
}

// Enter removes redundant quote styles before visiting children.
func (fixer Fixer) Enter(
	_ context.Context,
	node *yaml.Node,
	position yamlwalk.Position,
) error {
	if fixer.shouldCheck(position) {
		removeRedundantQuoteStyle(node)
	}

	return nil
}

// Leave completes a visitor callback without post-order work.
func (Fixer) Leave(
	_ context.Context,
	_ *yaml.Node,
	_ yamlwalk.Position,
) error {
	return nil
}

// Name returns the yamllint rule identifier.
func (Fixer) Name() string {
	return "quoted-strings"
}

func (fixer Fixer) shouldCheck(position yamlwalk.Position) bool {
	return position != yamlwalk.MappingKey || fixer.checkKeys
}

func isQuotedString(node *yaml.Node) bool {
	quotedStyles := yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle

	return node.Kind == yaml.ScalarNode &&
		node.ShortTag() == "!!str" &&
		node.Style&quotedStyles != 0
}

func isTruthyToken(value string) bool {
	switch strings.ToLower(value) {
	case "true", "false", "yes", "no", "on", "off":
		return true
	default:
		return false
	}
}

func removeRedundantQuoteStyle(node *yaml.Node) {
	if !isQuotedString(node) {
		return
	}
	if node.Style&yaml.TaggedStyle == 0 && isTruthyToken(node.Value) {
		return
	}

	node.Style &^= yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle
}

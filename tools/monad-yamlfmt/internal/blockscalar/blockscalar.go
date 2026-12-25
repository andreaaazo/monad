// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package blockscalar keeps block scalars whole through the yamlfmt encoder.
//
//nolint:maintidx // Each rule of the encoder stays readable in one function.
package blockscalar

import (
	"strings"

	"github.com/google/yamlfmt/pkg/yaml"
)

const (
	lineBreak    = "\n"
	quotedStyles = yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle
)

// DoubleFirstBreak doubles the line break that opens a block, since the encoder drops one.
// Under a comment on the header the encoder drops none.
func DoubleFirstBreak(node *yaml.Node) {
	if node.Style&quotedStyles == 0 &&
		node.LineComment == "" &&
		strings.HasPrefix(node.Value, lineBreak) {
		node.Value = lineBreak + node.Value
	}
	for _, child := range node.Content {
		DoubleFirstBreak(child)
	}
}

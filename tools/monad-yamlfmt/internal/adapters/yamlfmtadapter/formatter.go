// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package yamlfmtadapter adapts Google yamlfmt to the application contract.
//
//nolint:maintidx // Adapter boundary checks are intentionally explicit.
package yamlfmtadapter

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/yamlfmt"
	"github.com/google/yamlfmt/formatters/basic"
	"github.com/google/yamlfmt/pkg/yaml"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/blockscalar"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"
)

const canceledFormat = "yamlfmt adapter: formatting canceled: %w"

var (
	errNilOutput       = errors.New("yamlfmt adapter: formatter returned nil output")
	errNilRules        = errors.New("yamlfmt adapter: rules are nil")
	errUnknownDelegate = errors.New("yamlfmt adapter: formatter is not the basic one")
)

// Formatter delegates YAML presentation formatting to Google yamlfmt.
type Formatter struct {
	delegate yamlfmt.Formatter
}

// New creates a basic yamlfmt adapter from validated rules.
func New(rules *config.YAMLFmtRulesConfig) (*Formatter, error) {
	if rules == nil {
		return nil, errNilRules
	}

	factory := &basic.BasicFormatterFactory{}
	created, createErr := factory.NewFormatter(settingsFromRules(rules))
	if createErr != nil {
		return nil, fmt.Errorf("create yamlfmt basic formatter: %w", createErr)
	}
	delegate, isBasic := created.(*basic.BasicFormatter)
	if !isBasic {
		return nil, errUnknownDelegate
	}
	delegate.YAMLFeatures = append(delegate.YAMLFeatures, func(document yaml.Node) error {
		blockscalar.DoubleFirstBreak(&document)

		return nil
	})

	return &Formatter{delegate: delegate}, nil
}

// Format applies yamlfmt while honoring cancellation boundaries.
func (formatter *Formatter) Format(
	ctx context.Context,
	source []byte,
) ([]byte, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf(canceledFormat, contextErr)
	}

	formatted, formatErr := formatter.delegate.Format(trimTrailingSpaces(source))
	if formatErr != nil {
		return nil, fmt.Errorf("yamlfmt adapter: format content: %w", formatErr)
	}
	if formatted == nil {
		return nil, errNilOutput
	}
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf(canceledFormat, contextErr)
	}

	return formatted, nil
}

func trimTrailingSpaces(source []byte) []byte {
	lines := strings.Split(string(source), "\n")
	for index, line := range lines {
		lines[index] = strings.TrimRight(strings.TrimSuffix(line, "\r"), " ")
	}

	return []byte(strings.Join(lines, "\n"))
}

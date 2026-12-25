// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package composition explicitly assembles monad-yamlfmt runtime dependencies.
//
//nolint:maintidx // Composition-root wiring favors visibility over metric fragmentation.
package composition

import (
	"errors"
	"fmt"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/adapters/filesystem"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/adapters/yamlfmtadapter"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/application"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/fixer/documentend"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/fixer/explicitnull"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/fixer/keyordering"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/fixer/quotedstrings"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/fixer/scalarlayout"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/fixer/structural"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/pipeline"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/verification"
)

const (
	maximumNodeFixers = 4
	maximumStages     = 3
)

var errNilConfiguration = errors.New("composition: configuration is nil")

// Build creates the application service from a validated configuration.
func Build(configuration *config.Config) (*application.Service, error) {
	if configuration == nil {
		return nil, errNilConfiguration
	}

	formatter, formatterErr := buildPipeline(configuration)
	if formatterErr != nil {
		return nil, fmt.Errorf("compose formatter: %w", formatterErr)
	}

	service, serviceErr := application.NewService(
		filesystem.NewCollector(),
		formatter,
		filesystem.NewStore(),
		verification.NewSemantic(),
	)
	if serviceErr != nil {
		return nil, fmt.Errorf("compose application service: %w", serviceErr)
	}

	return service, nil
}

func buildNodeFixers(configuration *config.Config) []structural.NodeFixer {
	rules := &configuration.Rules
	fixers := make([]structural.NodeFixer, 0, maximumNodeFixers)
	if rules.Custom.EmptyValues {
		fixers = append(fixers, explicitnull.New())
	}

	if rules.Custom.QuotedStrings {
		fixers = append(fixers, quotedstrings.New(false))
	}

	if rules.Custom.ScalarLayout {
		fixers = append(fixers, scalarlayout.NewStyle(rules.YAMLFmt.MaxLineLength))
	}

	if rules.Custom.KeyOrdering {
		fixers = append(fixers, keyordering.New())
	}

	return fixers
}

func buildPipeline(configuration *config.Config) (*pipeline.Pipeline, error) {
	base, baseErr := yamlfmtadapter.New(&configuration.Rules.YAMLFmt)
	if baseErr != nil {
		return nil, fmt.Errorf("create base formatter: %w", baseErr)
	}

	stages, stageErr := buildStages(configuration, base)
	if stageErr != nil {
		return nil, fmt.Errorf("create custom stages: %w", stageErr)
	}

	formatter, pipelineErr := pipeline.New(base, stages...)
	if pipelineErr != nil {
		return nil, fmt.Errorf("create formatting pipeline: %w", pipelineErr)
	}

	return formatter, nil
}

func buildStages(
	configuration *config.Config,
	base *yamlfmtadapter.Formatter,
) ([]pipeline.Stage, error) {
	stages := make([]pipeline.Stage, 0, maximumStages)
	nodeFixers := buildNodeFixers(configuration)
	if len(nodeFixers) > 0 {
		structuralStage, structuralErr := structural.New(base.Format, nodeFixers...)
		if structuralErr != nil {
			return nil, fmt.Errorf("create structural stage: %w", structuralErr)
		}
		stages = append(stages, structuralStage)
	}

	rules := &configuration.Rules
	if rules.Custom.ScalarLayout {
		rendered := scalarlayout.NewRendered(rules.YAMLFmt.MaxLineLength, rules.YAMLFmt.Indent)
		stages = append(stages, rendered)
	}

	if rules.Custom.DocumentEnd {
		documentEnd, documentEndErr := documentend.New(verification.NewSemantic().Same)
		if documentEndErr != nil {
			return nil, fmt.Errorf("create document-end stage: %w", documentEndErr)
		}
		stages = append(stages, documentEnd)
	}

	return stages, nil
}

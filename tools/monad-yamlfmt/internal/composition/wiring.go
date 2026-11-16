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
	"monad-yamlfmt/internal/adapters/filesystem"
	"monad-yamlfmt/internal/application"
	"monad-yamlfmt/internal/config"
	"monad-yamlfmt/internal/fixer/documentend"
	"monad-yamlfmt/internal/fixer/explicitnull"
	"monad-yamlfmt/internal/fixer/keyordering"
	"monad-yamlfmt/internal/fixer/quotedstrings"
	"monad-yamlfmt/internal/fixer/scalarlayout"
	"monad-yamlfmt/internal/fixer/structural"
	"monad-yamlfmt/internal/pipeline"
	"monad-yamlfmt/internal/verification"

	yamlfmtadapter "monad-yamlfmt/internal/adapters/yamlfmt"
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

func appendNodeFixer(
	fixers []structural.NodeFixer,
	enabled bool,
	current structural.NodeFixer,
) []structural.NodeFixer {
	if enabled {
		return append(fixers, current)
	}

	return fixers
}

func appendStage(
	stages []pipeline.Stage,
	enabled bool,
	current pipeline.Stage,
) []pipeline.Stage {
	if enabled {
		return append(stages, current)
	}

	return stages
}

func buildNodeFixers(configuration *config.Config) []structural.NodeFixer {
	fixers := make([]structural.NodeFixer, 0, maximumNodeFixers)
	fixers = appendNodeFixer(
		fixers,
		configuration.Rules.Custom.EmptyValues,
		explicitnull.New(),
	)
	fixers = appendNodeFixer(
		fixers,
		configuration.Rules.Custom.QuotedStrings,
		quotedstrings.New(false),
	)
	fixers = appendNodeFixer(
		fixers,
		configuration.Rules.Custom.ScalarLayout,
		scalarlayout.NewStyle(configuration.Rules.YAMLFmt.MaxLineLength),
	)
	fixers = appendNodeFixer(
		fixers,
		configuration.Rules.Custom.KeyOrdering,
		keyordering.New(),
	)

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

	stages = appendStage(
		stages,
		configuration.Rules.Custom.ScalarLayout,
		scalarlayout.NewRendered(
			configuration.Rules.YAMLFmt.MaxLineLength,
			configuration.Rules.YAMLFmt.Indent,
		),
	)

	// This stage must follow structural normalization, which removes end markers.
	stages = appendStage(
		stages,
		configuration.Rules.Custom.DocumentEnd,
		documentend.New(),
	)

	return stages, nil
}

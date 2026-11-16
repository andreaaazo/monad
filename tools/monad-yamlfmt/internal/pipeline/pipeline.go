// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package pipeline composes deterministic content-formatting stages.
//
//nolint:maintidx // Pipeline validation and execution remain explicit.
package pipeline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
)

const (
	indexedErrorFormat = "%w at index %d"
	stageErrorFormat   = "%w: stage %s"
)

var (
	errDuplicateStage = errors.New("pipeline: duplicate stage")
	errEmptyStageName = errors.New("pipeline: stage has no name")
	errNilFormatter   = errors.New("pipeline: base formatter is nil")
	errNilOutput      = errors.New("pipeline: formatter returned nil output")
	errNilStage       = errors.New("pipeline: stage is nil")
)

// Formatter defines the base YAML presentation formatter contract.
type Formatter interface {
	Format(ctx context.Context, source []byte) ([]byte, error)
}

// Stage defines one ordered transformation in the formatting pipeline.
type Stage interface {
	Apply(ctx context.Context, source []byte) ([]byte, error)
	Name() string
}

// Pipeline applies a base formatter followed by ordered custom stages.
type Pipeline struct {
	formatter Formatter
	stages    []Stage
}

// New creates a pipeline after validating every stage contract.
func New(formatter Formatter, stages ...Stage) (*Pipeline, error) {
	if formatter == nil {
		return nil, errNilFormatter
	}

	if validationErr := validateStages(stages); validationErr != nil {
		return nil, fmt.Errorf("validate pipeline stages: %w", validationErr)
	}

	return &Pipeline{
		formatter: formatter,
		stages:    append([]Stage(nil), stages...),
	}, nil
}

// Format applies the configured pipeline without mutating source.
func (pipeline *Pipeline) Format(
	ctx context.Context,
	source []byte,
) ([]byte, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf("pipeline: formatting canceled: %w", contextErr)
	}

	formatted, formatErr := pipeline.formatter.Format(ctx, bytes.Clone(source))
	if formatErr != nil {
		return nil, fmt.Errorf("pipeline: base formatter: %w", formatErr)
	}
	if formatted == nil {
		return nil, errNilOutput
	}

	result, stageErr := pipeline.applyStages(ctx, formatted)
	if stageErr != nil {
		return nil, fmt.Errorf("apply pipeline stages: %w", stageErr)
	}

	return result, nil
}

func (pipeline *Pipeline) applyStages(
	ctx context.Context,
	source []byte,
) ([]byte, error) {
	result := source
	for _, stage := range pipeline.stages {
		next, applyErr := stage.Apply(ctx, result)
		if applyErr != nil {
			return nil, fmt.Errorf("pipeline: %s: %w", stage.Name(), applyErr)
		}
		if next == nil {
			return nil, fmt.Errorf(stageErrorFormat, errNilOutput, stage.Name())
		}
		result = next
	}

	return result, nil
}

func validateStage(index int, stage Stage) error {
	if stage == nil {
		return fmt.Errorf(indexedErrorFormat, errNilStage, index)
	}
	if stage.Name() == "" {
		return fmt.Errorf(indexedErrorFormat, errEmptyStageName, index)
	}

	return nil
}

func validateStages(stages []Stage) error {
	seenNames := make(map[string]struct{}, len(stages))
	for index, stage := range stages {
		if validationErr := validateStage(index, stage); validationErr != nil {
			return fmt.Errorf("validate stage: %w", validationErr)
		}

		name := stage.Name()
		if _, exists := seenNames[name]; exists {
			return fmt.Errorf(stageErrorFormat, errDuplicateStage, name)
		}
		seenNames[name] = struct{}{}
	}

	return nil
}

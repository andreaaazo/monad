// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package application orchestrates repository-wide YAML formatting use cases.
//
//nolint:maintidx // Use-case steps remain explicit transaction boundaries.
package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
)

var (
	errNilCollector = errors.New("application: path collector is nil")
	errNilFormatter = errors.New("application: content formatter is nil")
	errNilStore     = errors.New("application: file store is nil")
	errNilVerifier  = errors.New("application: semantic verifier is nil")
	errNoInputs     = errors.New("application: no input paths")
)

// ContentFormatter transforms YAML content without persisting it.
type ContentFormatter interface {
	Format(ctx context.Context, source []byte) ([]byte, error)
}

// FileStore reads and atomically replaces repository files.
type FileStore interface {
	Read(ctx context.Context, path string) ([]byte, error)
	WriteAtomic(ctx context.Context, path string, content []byte) error
}

// PathCollector resolves deterministic file paths from user inputs.
type PathCollector interface {
	Collect(ctx context.Context, inputs []string) ([]string, error)
}

// SemanticVerifier rejects presentation changes that alter YAML data.
type SemanticVerifier interface {
	Verify(ctx context.Context, before, after []byte) error
}

// Request defines the inputs accepted by the formatting use case. Check
// reports the files that need formatting without persisting any of them.
type Request struct {
	Inputs []string
	Check  bool
}

// Result reports files whose content differs from its formatted form. Unless
// the request was a check, that content was atomically replaced.
type Result struct {
	ChangedPaths []string
}

// Service coordinates collection, formatting, verification, and persistence.
type Service struct {
	collector PathCollector
	formatter ContentFormatter
	store     FileStore
	verifier  SemanticVerifier
}

type pendingChange struct {
	path    string
	content []byte
}

type serviceDependencies struct {
	collector PathCollector
	formatter ContentFormatter
	store     FileStore
	verifier  SemanticVerifier
}

// NewService creates a formatting service with validated dependencies.
func NewService(
	collector PathCollector,
	formatter ContentFormatter,
	store FileStore,
	verifier SemanticVerifier,
) (*Service, error) {
	dependencies := serviceDependencies{
		collector: collector,
		formatter: formatter,
		store:     store,
		verifier:  verifier,
	}
	if validationErr := validateDependencies(dependencies); validationErr != nil {
		return nil, fmt.Errorf("create formatting service: %w", validationErr)
	}

	return &Service{
		collector: dependencies.collector,
		formatter: dependencies.formatter,
		store:     dependencies.store,
		verifier:  dependencies.verifier,
	}, nil
}

// Execute formats every file selected by request and persists the changes,
// or only reports them when the request is a check.
func (service *Service) Execute(
	ctx context.Context,
	request Request,
) (Result, error) {
	if requestErr := validateRequest(request); requestErr != nil {
		return Result{}, fmt.Errorf("execute formatting request: %w", requestErr)
	}

	paths, collectErr := service.collector.Collect(ctx, request.Inputs)
	if collectErr != nil {
		return Result{}, fmt.Errorf("application: collect files: %w", collectErr)
	}

	changes, formatErr := service.collectChanges(ctx, paths)
	if formatErr != nil {
		return Result{}, fmt.Errorf("format collected files: %w", formatErr)
	}

	if request.Check {
		return Result{ChangedPaths: pendingPaths(changes)}, nil
	}

	changedPaths, persistErr := service.persistChanges(ctx, changes)
	if persistErr != nil {
		return Result{}, fmt.Errorf("persist formatted files: %w", persistErr)
	}

	return Result{ChangedPaths: changedPaths}, nil
}

func (service *Service) collectChanges(
	ctx context.Context,
	paths []string,
) ([]pendingChange, error) {
	changes := make([]pendingChange, 0)
	for _, path := range paths {
		if contextErr := ctx.Err(); contextErr != nil {
			return nil, fmt.Errorf("application: format files: %w", contextErr)
		}

		change, changed, formatErr := service.formatPath(ctx, path)
		if formatErr != nil {
			return nil, fmt.Errorf("prepare change for %q: %w", path, formatErr)
		}
		if changed {
			changes = append(changes, change)
		}
	}

	return changes, nil
}

func (service *Service) formatPath(
	ctx context.Context,
	path string,
) (pendingChange, bool, error) {
	source, readErr := service.store.Read(ctx, path)
	if readErr != nil {
		return pendingChange{}, false, fmt.Errorf(
			"read formatting input: %w",
			fileError(path, "read", readErr),
		)
	}

	formatted, formatErr := service.formatter.Format(ctx, source)
	if formatErr != nil {
		return pendingChange{}, false, fmt.Errorf(
			"transform formatting input: %w",
			fileError(path, "format", formatErr),
		)
	}

	verifyErr := service.verifier.Verify(ctx, source, formatted)
	if verifyErr != nil {
		return pendingChange{}, false, fmt.Errorf(
			"verify formatting result: %w",
			fileError(path, "verify", verifyErr),
		)
	}

	change := pendingChange{path: path, content: formatted}

	return change, !bytes.Equal(source, formatted), nil
}

func (service *Service) persistChanges(
	ctx context.Context,
	changes []pendingChange,
) ([]string, error) {
	changedPaths := make([]string, 0, len(changes))
	for _, change := range changes {
		writeErr := service.store.WriteAtomic(ctx, change.path, change.content)
		if writeErr != nil {
			return nil, fmt.Errorf(
				"persist change: %w",
				fileError(change.path, "write", writeErr),
			)
		}
		changedPaths = append(changedPaths, change.path)
	}

	return changedPaths, nil
}

func fileError(path, operation string, cause error) error {
	return fmt.Errorf("application: %s: %s: %w", path, operation, cause)
}

func pendingPaths(changes []pendingChange) []string {
	paths := make([]string, 0, len(changes))
	for _, change := range changes {
		paths = append(paths, change.path)
	}

	return paths
}

func requireDependency(dependency any, missingError error) error {
	if dependency == nil {
		return missingError
	}

	return nil
}

func validateDependencies(dependencies serviceDependencies) error {
	return errors.Join(
		requireDependency(dependencies.collector, errNilCollector),
		requireDependency(dependencies.formatter, errNilFormatter),
		requireDependency(dependencies.store, errNilStore),
		requireDependency(dependencies.verifier, errNilVerifier),
	)
}

func validateRequest(request Request) error {
	if len(request.Inputs) == 0 {
		return errNoInputs
	}

	return nil
}

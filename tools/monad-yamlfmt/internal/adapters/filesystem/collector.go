// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package filesystem provides explicit file selection and atomic storage.
//
//nolint:maintidx // Explicit security branches are preferable to metric-driven indirection.
package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

const pathErrorFormat = "%w: %q"

var (
	errDirectory = errors.New(
		"filesystem: path is a directory, pass the files to format instead",
	)
	errIrregularFile = errors.New("filesystem: path is not a regular file")
	errSymbolicLink  = errors.New("filesystem: symbolic link is refused")
)

// Collector deterministically resolves the explicit files given as inputs.
type Collector struct{}

type pathSet map[string]struct{}

// NewCollector creates the stateless collector of explicit file inputs.
func NewCollector() Collector {
	return Collector{}
}

// Collect validates every input as a regular file and returns the inputs
// deduplicated and sorted. It never traverses directories: which files to
// format is the caller's decision.
func (Collector) Collect(
	ctx context.Context,
	inputs []string,
) ([]string, error) {
	paths := make(pathSet)
	for _, input := range inputs {
		collectErr := collectInput(ctx, input, paths)
		if collectErr != nil {
			return nil, fmt.Errorf("collect input %q: %w", input, collectErr)
		}
	}

	return paths.sorted(), nil
}

func collectInput(ctx context.Context, input string, paths pathSet) error {
	if contextErr := ctx.Err(); contextErr != nil {
		return fmt.Errorf("inspect input canceled: %w", contextErr)
	}

	info, inspectErr := inspectPath(input)
	if inspectErr != nil {
		return fmt.Errorf("inspect input: %w", inspectErr)
	}
	if info.IsDir() {
		return fmt.Errorf(pathErrorFormat, errDirectory, input)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf(pathErrorFormat, errIrregularFile, input)
	}

	paths.add(input)

	return nil
}

func inspectPath(path string) (fs.FileInfo, error) {
	info, inspectErr := os.Lstat(path)
	if inspectErr != nil {
		return nil, fmt.Errorf("inspect %q: %w", path, inspectErr)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf(pathErrorFormat, errSymbolicLink, path)
	}

	return info, nil
}

func (paths pathSet) add(path string) {
	paths[filepath.Clean(path)] = struct{}{}
}

func (paths pathSet) sorted() []string {
	result := make([]string, 0, len(paths))
	for path := range paths {
		result = append(result, path)
	}
	slices.Sort(result)

	return result
}

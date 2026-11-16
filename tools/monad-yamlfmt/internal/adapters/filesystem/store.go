// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Atomic-write failure paths remain explicit for auditability.
package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	abortReplacementFormat = "abort target replacement: %w"
	prepareAtomicFormat    = "prepare atomic write: %w"
)

// Store persists content on the local filesystem.
type Store struct{}

type temporaryFile struct {
	handle *os.File
	path   string
}

// NewStore creates the stateless filesystem store.
func NewStore() Store {
	return Store{}
}

// Read returns the content of a regular, non-symlink file.
func (Store) Read(ctx context.Context, path string) ([]byte, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf("read file canceled: %w", contextErr)
	}
	if _, inspectErr := inspectRegularFile(path); inspectErr != nil {
		return nil, fmt.Errorf("validate readable file: %w", inspectErr)
	}

	//nolint:gosec // The explicit repository path is validated immediately above.
	content, readErr := os.ReadFile(path)
	if readErr != nil {
		return nil, fmt.Errorf("read file %q: %w", path, readErr)
	}

	return content, nil
}

// WriteAtomic replaces path without exposing partially written content.
func (Store) WriteAtomic(
	ctx context.Context,
	path string,
	content []byte,
) error {
	info, inspectErr := inspectWritableFile(ctx, path)
	if inspectErr != nil {
		return fmt.Errorf(prepareAtomicFormat, inspectErr)
	}

	temporary, createErr := createTemporaryFile(path)
	if createErr != nil {
		return fmt.Errorf(prepareAtomicFormat, createErr)
	}

	prepareErr := temporary.prepare(content, info.Mode().Perm())
	if prepareErr != nil {
		return fmt.Errorf(prepareAtomicFormat, temporary.fail(prepareErr))
	}

	if commitErr := temporary.commit(ctx, path); commitErr != nil {
		return fmt.Errorf("commit atomic write: %w", commitErr)
	}

	return nil
}

func createTemporaryFile(targetPath string) (*temporaryFile, error) {
	directoryPath := filepath.Dir(targetPath)
	pattern := "." + filepath.Base(targetPath) + ".tmp-*"
	handle, createErr := os.CreateTemp(directoryPath, pattern)
	if createErr != nil {
		return nil, fmt.Errorf("create temporary file: %w", createErr)
	}

	return &temporaryFile{handle: handle, path: handle.Name()}, nil
}

func inspectRegularFile(path string) (fs.FileInfo, error) {
	info, inspectErr := inspectPath(path)
	if inspectErr != nil {
		return nil, fmt.Errorf("inspect regular file: %w", inspectErr)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf(pathErrorFormat, errIrregularFile, path)
	}

	return info, nil
}

func inspectWritableFile(
	ctx context.Context,
	path string,
) (fs.FileInfo, error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return nil, fmt.Errorf("write file canceled: %w", contextErr)
	}

	info, inspectErr := inspectRegularFile(path)
	if inspectErr != nil {
		return nil, fmt.Errorf("validate writable file: %w", inspectErr)
	}

	return info, nil
}

func syncDirectory(directoryPath string) error {
	//nolint:gosec // The path is the parent of an explicitly validated target.
	directory, openErr := os.Open(directoryPath)
	if openErr != nil {
		return fmt.Errorf("open parent directory: %w", openErr)
	}

	syncErr := directory.Sync()
	closeErr := directory.Close()

	return errors.Join(
		wrapOperationError("sync parent directory", syncErr),
		wrapOperationError("close parent directory", closeErr),
	)
}

func (temporary *temporaryFile) close() error {
	if temporary.handle == nil {
		return nil
	}

	closeErr := temporary.handle.Close()
	temporary.handle = nil

	if closeErr != nil {
		return fmt.Errorf("close temporary file: %w", closeErr)
	}

	return nil
}

func (temporary *temporaryFile) commit(
	ctx context.Context,
	targetPath string,
) error {
	if contextErr := ctx.Err(); contextErr != nil {
		failureErr := temporary.fail(fmt.Errorf("replace target canceled: %w", contextErr))

		return fmt.Errorf(abortReplacementFormat, failureErr)
	}
	if renameErr := os.Rename(temporary.path, targetPath); renameErr != nil {
		failureErr := temporary.fail(fmt.Errorf("replace target: %w", renameErr))

		return fmt.Errorf(abortReplacementFormat, failureErr)
	}
	temporary.path = ""

	if syncErr := syncDirectory(filepath.Dir(targetPath)); syncErr != nil {
		return fmt.Errorf("durably replace target: %w", syncErr)
	}

	return nil
}

func (temporary *temporaryFile) discard() error {
	closeErr := temporary.close()
	if temporary.path == "" {
		if closeErr != nil {
			return fmt.Errorf("discard temporary file: %w", closeErr)
		}

		return nil
	}

	removeErr := os.Remove(temporary.path)
	temporary.path = ""

	return errors.Join(
		closeErr,
		wrapOperationError("remove temporary file", removeErr),
	)
}

func (temporary *temporaryFile) fail(cause error) error {
	return errors.Join(cause, temporary.discard())
}

func (temporary *temporaryFile) prepare(content []byte, mode fs.FileMode) error {
	if chmodErr := temporary.handle.Chmod(mode); chmodErr != nil {
		return fmt.Errorf("preserve permissions: %w", chmodErr)
	}
	if _, writeErr := temporary.handle.Write(content); writeErr != nil {
		return fmt.Errorf("write temporary file: %w", writeErr)
	}
	if syncErr := temporary.handle.Sync(); syncErr != nil {
		return fmt.Errorf("sync temporary file: %w", syncErr)
	}

	if closeErr := temporary.close(); closeErr != nil {
		return fmt.Errorf("finalize temporary file: %w", closeErr)
	}

	return nil
}

func wrapOperationError(operation string, cause error) error {
	if cause == nil {
		return nil
	}

	return fmt.Errorf("%s: %w", operation, cause)
}

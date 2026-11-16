// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and local fixtures are the executable specification; production metrics do not improve them.
package filesystem

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var errTestOperationCause = errors.New("cause")

func TestStoreReadAcceptsRegularFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "file.yml")
	writeFile(t, path, "key: value\n")
	content, readErr := NewStore().Read(context.Background(), path)
	if readErr != nil {
		t.Fatalf("Read() error = %v", readErr)
	}
	if string(content) != "key: value\n" {
		t.Errorf("Read() = %q", content)
	}
}

func TestStoreReadRejectsUnsafeInputs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	regular := filepath.Join(root, "regular.yml")
	writeFile(t, regular, "value\n")
	symlink := filepath.Join(root, "link.yml")
	if symlinkErr := os.Symlink(regular, symlink); symlinkErr != nil {
		t.Fatalf("Symlink() error = %v", symlinkErr)
	}
	testCases := []struct {
		target   error
		name     string
		path     string
		canceled bool
	}{
		{name: "canceled", path: regular, target: context.Canceled, canceled: true},
		{name: "missing", path: filepath.Join(root, "missing.yml"), target: fs.ErrNotExist},
		{name: "directory", path: root, target: errIrregularFile},
		{name: "symlink", path: symlink, target: errSymbolicLink},
	}
	for _, testCase := range testCases {
		ctx := testContext(testCase.canceled)
		_, readErr := NewStore().Read(ctx, testCase.path)
		if !errors.Is(readErr, testCase.target) {
			t.Errorf("Read() %s error = %v", testCase.name, readErr)
		}
	}
}

func TestStoreWriteAtomicReplacesContentAndPreservesMode(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	path := filepath.Join(root, "file.yml")
	//nolint:gosec // Group-readable permissions are the preservation contract under test.
	if writeErr := os.WriteFile(path, []byte("before\n"), 0o640); writeErr != nil {
		t.Fatalf("WriteFile() error = %v", writeErr)
	}
	if writeErr := NewStore().WriteAtomic(context.Background(), path, []byte("after\n")); writeErr != nil {
		t.Fatalf("WriteAtomic() error = %v", writeErr)
	}
	//nolint:gosec // path belongs to the test-owned temporary directory.
	content, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("ReadFile() error = %v", readErr)
	}
	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("Stat() error = %v", statErr)
	}
	if string(content) != "after\n" || info.Mode().Perm() != 0o640 {
		t.Errorf("content = %q, mode = %o", content, info.Mode().Perm())
	}
	entries, directoryErr := os.ReadDir(root)
	if directoryErr != nil || len(entries) != 1 {
		t.Errorf("directory entries = %#v, error = %v", entries, directoryErr)
	}
}

func TestStoreWriteAtomicRejectsInvalidTargets(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	regular := filepath.Join(root, "regular.yml")
	writeFile(t, regular, "value\n")
	symlink := filepath.Join(root, "link.yml")
	if symlinkErr := os.Symlink(regular, symlink); symlinkErr != nil {
		t.Fatalf("Symlink() error = %v", symlinkErr)
	}
	testCases := []struct {
		target   error
		name     string
		path     string
		canceled bool
	}{
		{name: "canceled", path: regular, target: context.Canceled, canceled: true},
		{name: "missing", path: filepath.Join(root, "missing.yml"), target: fs.ErrNotExist},
		{name: "directory", path: root, target: errIrregularFile},
		{name: "symlink", path: symlink, target: errSymbolicLink},
	}
	for _, testCase := range testCases {
		ctx := testContext(testCase.canceled)
		writeErr := NewStore().WriteAtomic(ctx, testCase.path, []byte("new"))
		if !errors.Is(writeErr, testCase.target) {
			t.Errorf("WriteAtomic() %s error = %v", testCase.name, writeErr)
		}
	}
}

func TestTemporaryFileLifecycle(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(root, "target.yml")
	writeFile(t, target, "before")
	temporary, createErr := createTemporaryFile(target)
	if createErr != nil {
		t.Fatalf("createTemporaryFile() error = %v", createErr)
	}
	if prepareErr := temporary.prepare([]byte("after"), 0o600); prepareErr != nil {
		t.Fatalf("prepare() error = %v", prepareErr)
	}
	if commitErr := temporary.commit(context.Background(), target); commitErr != nil {
		t.Fatalf("commit() error = %v", commitErr)
	}
	if temporary.path != "" || temporary.handle != nil {
		t.Errorf("temporary = %#v", temporary)
	}
	if discardErr := temporary.discard(); discardErr != nil {
		t.Errorf("discard() after commit error = %v", discardErr)
	}
}

func TestTemporaryCommitCancellationDiscardsFile(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "target.yml")
	writeFile(t, target, "before")
	temporary, createErr := createTemporaryFile(target)
	if createErr != nil {
		t.Fatalf("createTemporaryFile() error = %v", createErr)
	}
	temporaryPath := temporary.path
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	commitErr := temporary.commit(ctx, target)
	if !errors.Is(commitErr, context.Canceled) {
		t.Errorf("commit() error = %v", commitErr)
	}
	if _, statErr := os.Stat(temporaryPath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("temporary stat error = %v", statErr)
	}
}

func TestTemporaryCommitRenameFailureDiscardsFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(root, "target.yml")
	writeFile(t, target, "before")
	temporary, createErr := createTemporaryFile(target)
	if createErr != nil {
		t.Fatalf("createTemporaryFile() error = %v", createErr)
	}
	temporaryPath := temporary.path
	invalidTarget := filepath.Join(root, "missing", "target.yml")
	commitErr := temporary.commit(context.Background(), invalidTarget)
	if commitErr == nil || !strings.Contains(commitErr.Error(), "replace target") {
		t.Errorf("commit() error = %v", commitErr)
	}
	if _, statErr := os.Stat(temporaryPath); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("temporary stat error = %v", statErr)
	}
}

func TestTemporaryCloseAndDiscardHandleEdgeStates(t *testing.T) {
	t.Parallel()

	empty := &temporaryFile{}
	if closeErr := empty.close(); closeErr != nil {
		t.Errorf("close(nil) error = %v", closeErr)
	}
	if discardErr := empty.discard(); discardErr != nil {
		t.Errorf("discard(empty) error = %v", discardErr)
	}

	path := filepath.Join(t.TempDir(), "missing.tmp")
	missing := &temporaryFile{path: path}
	if discardErr := missing.discard(); !errors.Is(discardErr, fs.ErrNotExist) {
		t.Errorf("discard(missing) error = %v", discardErr)
	}
}

func TestTemporaryPrepareReportsClosedHandle(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "temporary")
	//nolint:gosec // path belongs to the test-owned temporary directory.
	handle, createErr := os.Create(path)
	if createErr != nil {
		t.Fatalf("Create() error = %v", createErr)
	}
	if closeErr := handle.Close(); closeErr != nil {
		t.Fatalf("Close() error = %v", closeErr)
	}
	temporary := &temporaryFile{handle: handle, path: path}
	prepareErr := temporary.prepare([]byte("content"), 0o600)
	if prepareErr == nil || !strings.Contains(prepareErr.Error(), "preserve permissions") {
		t.Errorf("prepare() error = %v", prepareErr)
	}
}

func TestTemporaryCloseReportsAlreadyClosedHandle(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "temporary")
	//nolint:gosec // path belongs to the test-owned temporary directory.
	handle, createErr := os.Create(path)
	if createErr != nil {
		t.Fatalf("Create() error = %v", createErr)
	}
	if closeErr := handle.Close(); closeErr != nil {
		t.Fatalf("Close() error = %v", closeErr)
	}
	temporary := &temporaryFile{handle: handle, path: path}
	if closeErr := temporary.close(); closeErr == nil {
		t.Error("close() error = nil")
	}
}

func TestFilesystemOperationHelpers(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if syncErr := syncDirectory(root); syncErr != nil {
		t.Errorf("syncDirectory() error = %v", syncErr)
	}
	if syncErr := syncDirectory(filepath.Join(root, "missing")); !errors.Is(syncErr, fs.ErrNotExist) {
		t.Errorf("syncDirectory(missing) error = %v", syncErr)
	}
	if wrapped := wrapOperationError("operation", nil); wrapped != nil {
		t.Errorf("wrapOperationError(nil) = %v", wrapped)
	}
	if wrapped := wrapOperationError("operation", errTestOperationCause); !errors.Is(wrapped, errTestOperationCause) {
		t.Errorf("wrapOperationError() = %v", wrapped)
	}
	_, createErr := createTemporaryFile(filepath.Join(root, "missing", "target.yml"))
	if !errors.Is(createErr, fs.ErrNotExist) {
		t.Errorf("createTemporaryFile() error = %v", createErr)
	}
}

func testContext(canceled bool) context.Context {
	if !canceled {
		return context.Background()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

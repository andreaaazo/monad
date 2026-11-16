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
	"reflect"
	"testing"
)

func TestCollectReturnsExplicitFilesDeduplicatedAndSorted(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	paths := []string{
		filepath.Join(root, "z.yml"),
		filepath.Join(root, "A.YAML"),
		filepath.Join(root, "nested", "b.yaml"),
		filepath.Join(root, "no-extension"),
	}
	for _, path := range paths {
		writeFile(t, path, "value: true\n")
	}

	collected, collectErr := NewCollector().Collect(
		context.Background(),
		[]string{paths[0], paths[2], paths[1], paths[3], paths[0]},
	)
	if collectErr != nil {
		t.Fatalf("Collect() error = %v", collectErr)
	}
	want := []string{paths[1], paths[2], paths[3], paths[0]}
	if !reflect.DeepEqual(collected, want) {
		t.Errorf("Collect() = %#v, want %#v", collected, want)
	}
}

func TestCollectNeverTraversesDirectories(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "inside.yml"), "value: true\n")

	collected, collectErr := NewCollector().Collect(context.Background(), []string{root})
	if !errors.Is(collectErr, errDirectory) {
		t.Errorf("Collect() error = %v, want %v", collectErr, errDirectory)
	}
	if len(collected) != 0 {
		t.Errorf("Collect() = %#v, want no paths", collected)
	}
}

func TestCollectRejectsInvalidExplicitInputs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(root, "target.yml")
	writeFile(t, target, "value: true\n")
	symlink := filepath.Join(root, "link.yml")
	if symlinkErr := os.Symlink(target, symlink); symlinkErr != nil {
		t.Fatalf("Symlink() error = %v", symlinkErr)
	}

	testCases := []struct {
		target error
		path   string
		name   string
	}{
		{name: "directory", path: root, target: errDirectory},
		{name: "symbolic link", path: symlink, target: errSymbolicLink},
		{name: "missing", path: filepath.Join(root, "missing.yml"), target: fs.ErrNotExist},
		{name: "irregular file", path: os.DevNull, target: errIrregularFile},
	}
	for _, testCase := range testCases {
		_, collectErr := NewCollector().Collect(context.Background(), []string{testCase.path})
		if !errors.Is(collectErr, testCase.target) {
			t.Errorf("Collect() %s error = %v", testCase.name, collectErr)
		}
	}
}

func TestCollectHonorsCancellation(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "file.yml")
	writeFile(t, path, "value: true\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, collectErr := NewCollector().Collect(ctx, []string{path})
	if !errors.Is(collectErr, context.Canceled) {
		t.Errorf("Collect() error = %v", collectErr)
	}
}

func TestPathSetNormalizesAndSortsValues(t *testing.T) {
	t.Parallel()

	paths := make(pathSet)
	paths.add(filepath.Join("root", "nested", "..", "file.yml"))
	paths.add(filepath.Join("root", "file.yml"))
	paths.add(filepath.Join("root", "a.yml"))
	want := []string{filepath.Join("root", "a.yml"), filepath.Join("root", "file.yml")}
	if got := paths.sorted(); !reflect.DeepEqual(got, want) {
		t.Errorf("sorted() = %#v, want %#v", got, want)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if mkdirErr := os.MkdirAll(filepath.Dir(path), 0o700); mkdirErr != nil {
		t.Fatalf("MkdirAll() error = %v", mkdirErr)
	}
	if writeErr := os.WriteFile(path, []byte(content), 0o600); writeErr != nil {
		t.Fatalf("WriteFile() error = %v", writeErr)
	}
}

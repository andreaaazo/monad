// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

func TestReadsEachKeyOfTheLayoutThatNixWrites(t *testing.T) {
	t.Parallel()

	folder := os.Getenv("LAYOUTS")
	if folder == "" && os.Getenv("NIX_BUILD_TOP") == "" {
		t.Skip("LAYOUTS names no folder with the layouts of Nix: the build test-monad-disks does")
	}

	btrfs, readOnBtrfs := keysOfStack(t, filepath.Join(folder, "btrfs"))
	onMD, readOnMD := keysOfStack(t, filepath.Join(folder, "md"))
	written, read := slices.Concat(btrfs, onMD), slices.Concat(readOnBtrfs, readOnMD)
	never := []string{
		".resume.key", ".sets.*.check.key", ".sets.*.scrub.key", ".sets.*.spares.unlock",
		".try.key",
	}
	read = slices.DeleteFunc(read, func(key string) bool { return slices.Contains(never, key) })
	reportBeyond(t, "Nix writes what the program does not read", written, read)
	reportBeyond(t, "the program reads as empty what no layout of Nix writes", read, written)
	reportBeyond(t, "another version reads what Nix no longer writes", keysOf(t, []byte(recorded)),
		written)
}

func keysOfStack(t *testing.T, folder string) (written, read []string) {
	t.Helper()

	text, readErr := fs.ReadFile(os.DirFS(folder), layout)
	if readErr != nil {
		t.Fatal(readErr)
	}
	declared, declareErr := sets.Declared(os.DirFS(folder))
	if declareErr != nil {
		t.Fatal(declareErr)
	}
	for name := range declared.Mounts {
		if _, held := declared.Sets[name]; !held {
			t.Errorf("%s: %s is mounted, and is no set", folder, name)
		}
	}
	again, encodeErr := json.Marshal(declared)
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}

	return keysOf(t, text), keysOf(t, again)
}

func reportBeyond(t *testing.T, fault string, keys, others []string) {
	t.Helper()

	for _, key := range slices.Compact(slices.Sorted(slices.Values(keys))) {
		if !slices.Contains(others, key) {
			t.Errorf("%s: %s", fault, key)
		}
	}
}

func keysOf(t *testing.T, text []byte) []string {
	t.Helper()

	var value any
	if decodeErr := json.Unmarshal(text, &value); decodeErr != nil {
		t.Fatal(decodeErr)
	}

	return keysUnder("", value)
}

func keysUnder(path string, value any) []string {
	var found []string
	switch held := value.(type) {
	case []any:
		for _, one := range held {
			found = append(found, keysUnder(path, one)...)
		}
	case map[string]any:
		for name, one := range held {
			if path == ".sets" {
				name = "*"
			}
			found = append(append(found, path+"."+name), keysUnder(path+"."+name, one)...)
		}
	default:
	}

	return found
}

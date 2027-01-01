// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

func TestReadsEachKeyOfTheLayoutThatNixWrites(t *testing.T) {
	t.Parallel()

	layouts := layoutsOfNix(t)
	read := make([][]byte, 0, len(layouts))
	for _, text := range layouts {
		decoder, layout := json.NewDecoder(bytes.NewReader(text)), sets.Layout{}
		decoder.DisallowUnknownFields()
		if decodeErr := decoder.Decode(&layout); decodeErr != nil {
			t.Errorf("Nix writes what the program does not read: %v in %s", decodeErr, text)
		}
		again, encodeErr := json.Marshal(layout)
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
		read = append(read, again)
	}

	key := regexp.MustCompile(`"\w+":`)
	written := key.FindAllString(string(bytes.Join(layouts, nil)), -1)
	for _, name := range key.FindAllString(string(bytes.Join(read, nil)), -1) {
		if !slices.Contains(written, name) {
			t.Errorf("no layout of Nix writes %s, which the program reads as empty", name)
		}
	}
}

func layoutsOfNix(t *testing.T) [][]byte {
	t.Helper()

	folder := os.Getenv("LAYOUTS")
	if folder == "" {
		t.Skip("LAYOUTS names no folder with the layouts of Nix: the build test-monad-disks does")
	}
	files, listErr := fs.Glob(os.DirFS(folder), "*.json")
	if listErr != nil || len(files) == 0 {
		t.Fatalf("no layout in %s: %v", folder, listErr)
	}

	layouts := make([][]byte, 0, len(files))
	for _, file := range files {
		text, readErr := fs.ReadFile(os.DirFS(folder), file)
		if readErr != nil {
			t.Fatal(readErr)
		}
		layouts = append(layouts, text)
	}

	return layouts
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

// written is each key that the layouts of Nix hold, after the name of the type that reads it.
type written map[string]bool

func TestReadsEachKeyOfTheLayoutThatNixWrites(t *testing.T) {
	t.Parallel()

	folder := os.Getenv("LAYOUTS")
	if folder == "" {
		t.Skip("LAYOUTS names no folder with the layouts of Nix: the build test-monad-disks does")
	}
	files, listErr := filepath.Glob(filepath.Join(folder, "*.json"))
	if listErr != nil || len(files) == 0 {
		t.Fatalf("no layout in %s: %v", folder, listErr)
	}

	found := written{}
	for _, file := range files {
		content, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}
		var layout any
		if decodeErr := json.Unmarshal(content, &layout); decodeErr != nil {
			t.Fatalf("%s: %v", file, decodeErr)
		}
		found.read(reflect.TypeFor[sets.Layout](), layout)
	}

	known := written{}
	known.declare(reflect.TypeFor[sets.Layout]())
	if unread := found.beyond(known); len(unread) > 0 {
		t.Errorf("Nix writes what the program does not read: %q", unread)
	}
	if missing := known.beyond(found); len(missing) > 0 {
		t.Errorf("no layout of Nix writes what the program reads, as empty then: %q", missing)
	}
}

func (found written) beyond(others written) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(found)), func(key string) bool {
		return others[key]
	})
}

func (found written) declare(read reflect.Type) {
	switch read.Kind() {
	case reflect.Map, reflect.Slice:
		found.declare(read.Elem())
	case reflect.Struct:
		for index := range read.NumField() {
			field := read.Field(index)
			if key := field.Tag.Get("json"); key != "" {
				found[read.Name()+"."+key] = true
				found.declare(field.Type)
			}
		}
	default:
	}
}

func (found written) read(into reflect.Type, value any) {
	switch held := value.(type) {
	case []any:
		for _, one := range held {
			found.read(into.Elem(), one)
		}
	case map[string]any:
		if into.Kind() == reflect.Map {
			for _, one := range held {
				found.read(into.Elem(), one)
			}

			return
		}
		for key, one := range held {
			found[into.Name()+"."+key] = true
			for index := range into.NumField() {
				if field := into.Field(index); strings.EqualFold(field.Tag.Get("json"), key) {
					found.read(field.Type, one)
				}
			}
		}
	default:
	}
}

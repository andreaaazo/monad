// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package dtcg

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

// FuzzTokenFile holds three rules on any content of a token file: the reader never panics, each
// refusal is an *Error that names a file, and what it takes the official schema takes too.
func FuzzTokenFile(f *testing.F) {
	content, err := os.ReadFile("../../tokens/testdata/dtcg-2025.10/format.json")
	if err != nil {
		f.Fatal(err)
	}

	schema := new(jsonschema.Schema)
	if err := json.Unmarshal(content, schema); err != nil {
		f.Fatal(err)
	}

	official, err := schema.Resolve(nil)
	if err != nil {
		f.Fatal(err)
	}

	for _, folder := range []string{"testdata/dtcg-2025.10/format", "../../tokens"} {
		_ = fs.WalkDir(os.DirFS(folder), ".", func(name string, entry fs.DirEntry, _ error) error {
			if strings.HasSuffix(name, ".json") && !strings.Contains(name, "manifest") &&
				(folder != "../../tokens" || strings.HasSuffix(name, ".tokens.json")) {
				seed, _ := os.ReadFile(path.Join(folder, name))
				f.Add(string(seed))
			}

			return nil
		})
	}

	f.Fuzz(func(t *testing.T, content string) {
		document, err := loadFrom(oneFile(content).open(), documentName)
		if err != nil {
			if refusal, found := errors.AsType[*Error](err); !found || refusal.File == "" {
				t.Fatalf("a refusal of another kind: %v", err)
			}

			return
		}

		var whole any
		if err := json.Unmarshal([]byte(content), &whole); err != nil {
			t.Fatalf("taken, and no JSON: %v", err)
		}

		if err := official.Validate(whole); err != nil {
			t.Fatalf("taken, and the official schema refuses it: %v", err)
		}

		first, err := document.Resolve(nil)
		second, again := document.Resolve(nil)

		if !reflect.DeepEqual(first, second) || (err == nil) != (again == nil) {
			t.Fatalf("two answers: %v and %v", first, second)
		}
	})
}

// FuzzResolverDocument holds the same rules on any content of a resolver document.
func FuzzResolverDocument(f *testing.F) {
	content, err := os.ReadFile("../../tokens/testdata/dtcg-2025.10/resolver.json")
	if err != nil {
		f.Fatal(err)
	}

	schema := new(jsonschema.Schema)
	if err := json.Unmarshal(content, schema); err != nil {
		f.Fatal(err)
	}

	official, err := schema.Resolve(nil)
	if err != nil {
		f.Fatal(err)
	}

	_ = fs.WalkDir(os.DirFS("testdata/dtcg-2025.10/resolver"), ".", func(name string, _ fs.DirEntry, _ error) error {
		if strings.HasSuffix(name, ".json") && !strings.Contains(name, "manifest") {
			seed, _ := os.ReadFile(path.Join("testdata/dtcg-2025.10/resolver", name))
			f.Add(string(seed))
		}

		return nil
	})
	f.Add(setWith(`{"$ref":"base.json"},{"$ref":"nested/deep.json"}`))
	f.Add(contextWith(`{"$ref":"other.json"}`))
	f.Add(orderWith(`{"$ref":"#/sets/base"}`))

	f.Fuzz(func(t *testing.T, content string) {
		document, err := loadFrom(documentFiles(content).open(), documentName)
		if err != nil {
			if refusal, found := errors.AsType[*Error](err); !found || refusal.File == "" {
				t.Fatalf("a refusal of another kind: %v", err)
			}

			return
		}

		var whole any
		if err := json.Unmarshal([]byte(content), &whole); err != nil {
			t.Fatalf("taken, and no JSON: %v", err)
		}

		if err := official.Validate(whole); err != nil {
			t.Fatalf("taken, and the official schema refuses it: %v", err)
		}

		permutations, err := document.Permutations()
		if err == nil && len(permutations) == 0 {
			t.Fatal("no permutation and no refusal")
		}
	})
}

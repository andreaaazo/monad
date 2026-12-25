// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and digests are the executable specification.
package tokens

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

const schemasFolder = "testdata/dtcg-2025.10"

func TestOfficialSchemasAreTheOnesPublished(t *testing.T) {
	t.Parallel()

	folder := os.DirFS(schemasFolder)

	entries, err := fs.ReadDir(folder, ".")
	if err != nil {
		t.Fatal(err)
	}

	got := make(map[string]string)

	for _, entry := range entries {
		content, readErr := fs.ReadFile(folder, entry.Name())
		if readErr != nil {
			t.Fatal(readErr)
		}

		digest := sha256.Sum256(content)
		got[entry.Name()] = hex.EncodeToString(digest[:])
	}

	want := map[string]string{
		"format.json":   "32e93b780e4e4bca778d0780cb797a560deedc470c608af16576223f7e42915f",
		"resolver.json": "a5acd14318f3c347ea2d12b4ab0f873d1340e74e957c454d112672e58b1da977",
	}
	if !maps.Equal(got, want) {
		t.Errorf("the official schemas are %q, want %q", got, want)
	}
}

func TestOfficialSchemasTakeTheEdgeAndRefuseEachFault(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		value        any
		file, member string
		isTaken      bool
	}{
		{file: primitiveName, member: "components", value: []any{1, 0, 359.99}, isTaken: true},
		{file: primitiveName, member: "colorSpace", value: "hsv"},
		{file: primitiveName, member: "components", value: []any{1.01, 0, 0}},
		{file: primitiveName, member: "components", value: []any{1, -0.01, 0}},
		{file: primitiveName, member: "components", value: []any{1, 0, 360}},
		{file: primitiveName, member: "components", value: []any{1, 0}},
		{file: primitiveName, member: "components", value: []any{1, 0, 0, 1}},
		{file: primitiveName, member: "$value", value: "black"},
		{file: documentName, member: "contexts", value: members{"light": make([]any, 0)}},
		{file: documentName, member: "sources", value: []any{members{"$ref": "#/modifiers/theme"}}},
	} {
		file := readFile(t, example.file)
		holders := slices.DeleteFunc(objectsOf(file), func(object members) bool {
			return object[example.member] == nil
		})
		holders[0][example.member] = example.value

		isTaken := officialSchemaOf(t, file).Validate(file) == nil
		if isTaken != example.isTaken {
			t.Errorf("%v as %s is taken: %t, want %t",
				example.value, example.member, isTaken, example.isTaken)
		}
	}
}

func TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference(t *testing.T) {
	t.Parallel()

	for _, name := range append(namedFiles(t), documentName) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := readFile(t, name)
			schema := officialSchemaOf(t, file)

			for _, object := range objectsOf(withoutExtensions(file)) {
				_, isReference := object["$ref"]
				if isTaken := takesUnknownFlag(schema, file, object); isTaken != isReference {
					t.Errorf("an unknown flag is taken: %t, want %t, in %v",
						isTaken, isReference, object)
				}
			}
		})
	}
}

func TestOfficialSchemasTakeEachFile(t *testing.T) {
	t.Parallel()

	for _, name := range append(namedFiles(t), documentName) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := readFile(t, name)

			err := officialSchemaOf(t, file).Validate(file)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func officialSchemaOf(t *testing.T, file members) *jsonschema.Resolved {
	t.Helper()

	for _, name := range []string{"format.json", "resolver.json"} {
		schema := new(jsonschema.Schema)
		decodeFile(t, schemasFolder+"/"+name, schema)

		if schema.ID != file["$schema"] {
			continue
		}

		resolved, err := schema.Resolve(nil)
		if err != nil {
			t.Fatal(err)
		}

		return resolved
	}

	t.Fatalf("%v is no official schema", file["$schema"])

	return nil
}

func takesUnknownFlag(schema *jsonschema.Resolved, file, object members) bool {
	object["$unknown"] = true
	defer delete(object, "$unknown")

	return schema.Validate(file) == nil
}

func withoutExtensions(file members) members {
	for _, object := range objectsOf(file) {
		delete(object, "$extensions")
	}

	return file
}

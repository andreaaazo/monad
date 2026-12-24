// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The checks of every schema stay in one place.
package tokens

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

type (
	decision struct {
		parts  func(whole members) (first, second any)
		file   string
		schema string
	}
	edit       = func(whole, first, second members)
	members    = map[string]any
	schemaCase struct {
		edit edit
		name string
	}
)

func (held decision) describes(t *testing.T, want []string) {
	t.Helper()

	paths := make([]string, 0)
	pending := map[string]*jsonschema.Schema{"": held.readSchema(t)}

	for len(pending) > 0 {
		inner := make(map[string]*jsonschema.Schema)

		for path, member := range pending {
			if member.Description == "" {
				t.Errorf("%q has no description", path)
			}

			paths = append(paths, path)
			maps.Copy(inner, membersOf(path, member))
		}

		pending = inner
	}

	slices.Sort(paths)

	if !slices.Equal(paths, want) {
		t.Errorf("the members are %q, want %q", paths, want)
	}
}

func (held decision) edited(t *testing.T, change edit) members {
	t.Helper()

	before, whole := make(members), make(members)
	decodeFile(t, held.file, &before)
	decodeFile(t, held.file, &whole)

	one, two := held.parts(whole)
	first, isFirst := one.(members)
	second, isSecond := two.(members)

	if !isFirst || !isSecond {
		t.Fatalf("%s lacks a part to edit: %v, %v", held.file, one, two)
	}

	change(whole, first, second)

	if reflect.DeepEqual(whole, before) {
		t.Fatal("the edit changes nothing")
	}

	return whole
}

func (held decision) read(t *testing.T) []byte {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS("."), held.file)
	if err != nil {
		t.Fatal(err)
	}

	return content
}

func (held decision) readSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()

	schema := new(jsonschema.Schema)
	decodeFile(t, held.schema, schema)

	if schema.Schema != "http://json-schema.org/draft-07/schema#" {
		t.Errorf("%s is written in %q, not in draft-07", held.schema, schema.Schema)
	}

	return schema
}

func (held decision) refuses(t *testing.T, cases []schemaCase) {
	t.Helper()

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if held.validate(t, held.edited(t, testCase.edit)) == nil {
				t.Error("the schema takes it")
			}
		})
	}

	if held.validate(t, held.file) == nil {
		t.Error("the schema takes a text for the whole file")
	}
}

func (held decision) takes(t *testing.T, cases []schemaCase) {
	t.Helper()

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := held.validate(t, held.edited(t, testCase.edit))
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func (held decision) takesItself(t *testing.T) {
	t.Helper()

	whole := make(members)
	decodeFile(t, held.file, &whole)

	err := held.validate(t, whole)
	if err != nil {
		t.Error(err)
	}
}

func (held decision) validate(t *testing.T, value any) error {
	t.Helper()

	resolved, err := held.readSchema(t).Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}

	err = resolved.Validate(value)
	if err != nil {
		return fmt.Errorf("%s: %w", held.schema, err)
	}

	return nil
}

func membersOf(path string, schema *jsonschema.Schema) map[string]*jsonschema.Schema {
	inner := make(map[string]*jsonschema.Schema)

	maps.Copy(inner, namedUnder(path, schema.Properties))
	maps.Copy(inner, namedUnder(path+"/definitions", schema.Definitions))

	for index, item := range schema.ItemsArray {
		inner[path+"/"+strconv.Itoa(index)] = item
	}

	if schema.Items != nil {
		inner[path+"/*"] = schema.Items
	}

	if schema.PropertyNames != nil {
		inner[path+"/propertyNames"] = schema.PropertyNames
	}

	return inner
}

func namedUnder(path string, schemas map[string]*jsonschema.Schema) map[string]*jsonschema.Schema {
	named := make(map[string]*jsonschema.Schema)

	for name, schema := range schemas {
		if schema.Ref == "" {
			named[path+"/"+name] = schema
		}
	}

	return named
}

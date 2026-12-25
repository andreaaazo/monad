// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

const (
	contract = "result.schema.json"
	dialect  = "http://json-schema.org/draft-07/schema#"
)

var endsInPlace = regexp.MustCompile(`/\d+$`)

type (
	contractSchema struct {
		held *jsonschema.Resolved
	}
	members = map[string]any
	places  = map[string]jsontext.Value
	edit    struct {
		With  places         `json:"with"`
		At    string         `json:"at"`
		Field string         `json:"field"`
		Name  string         `json:"name"`
		Of    string         `json:"of"`
		Says  string         `json:"says"`
		Want  string         `json:"want"`
		To    jsontext.Value `json:"to"`
		Alone bool           `json:"alone"`
	}
)

func (schema contractSchema) refuses(content []byte) error {
	var whole any

	err := json.Unmarshal(content, &whole)
	if err != nil {
		return fmt.Errorf("no number of the schema: %w", err)
	}

	err = schema.held.Validate(whole)
	if err != nil {
		return fmt.Errorf("%s: %w", contract, err)
	}

	return nil
}

func (one *edit) content(t *testing.T) []byte {
	t.Helper()

	whole := example(t, one.Of)
	before := encoded(t, whole)

	var value any
	if one.To != nil {
		value = one.To
	}

	for place, with := range one.With {
		edited(t, whole, strings.Split(place, "/")[1:], with)
	}

	after := encoded(t, edited(t, whole, strings.Split(one.At, "/")[1:], value))
	if bytes.Equal(before, after) {
		t.Fatalf("%s: the edit changes nothing", one.Name)
	}

	return after
}

func TestEveryPartOfTheContractIsDescribed(t *testing.T) {
	t.Parallel()

	pending := map[string]*jsonschema.Schema{"": readSchema(t, contract)}

	for len(pending) > 0 {
		inner := make(map[string]*jsonschema.Schema)

		for path, member := range pending {
			if member.Description == "" {
				t.Errorf("%q has no description", path)
			}

			maps.Copy(inner, partsOf(path, member))
		}

		pending = inner
	}
}

func TestSchemaAsksEachMemberThatIsNotFree(t *testing.T) {
	t.Parallel()

	free := regexp.MustCompile(
		`/(basis|code|digits|holds|least|mark|said|source|title|unclear|when)$|` +
			`/rule/percent$|/(thing|things/\d)/short$|^[^/]+/(better|phrase|words)$`,
	)
	asked := regexp.MustCompile(`^ice/phrase$`)
	schema := readContract(t)

	for name, whole := range examples(t) {
		for _, place := range placesOf("", whole) {
			if endsInPlace.MatchString(place) {
				continue
			}

			isFree := free.MatchString(name+place) && !asked.MatchString(name+place)

			err := schema.refuses(encoded(t,
				edited(t, example(t, name), strings.Split(place, "/")[1:], nil)))
			if (err == nil) != isFree {
				t.Errorf("%s%s left out: %v, and it is free: %t", name, place, err, isFree)
			}
		}
	}
}

func TestSchemaRefusesWhatLeavesTheContract(t *testing.T) {
	t.Parallel()

	schema := readContract(t)

	for _, one := range edits(t, "refused") {
		t.Run(one.Name, func(t *testing.T) {
			t.Parallel()

			err := schema.refuses(one.content(t))
			if (err == nil) != one.Alone {
				t.Errorf("%v, and only the reader refuses it: %t", err, one.Alone)
			}
		})
	}
}

func TestSchemaTakesWhatOnlyLooksLikeARefusal(t *testing.T) {
	t.Parallel()

	schema := readContract(t)

	for _, one := range edits(t, "taken") {
		err := schema.refuses(one.content(t))
		if err != nil {
			t.Errorf("%s: %v", one.Name, err)
		}
	}
}

func TestSchemaTakesAnExampleOfEachKindAndNothingMore(t *testing.T) {
	t.Parallel()

	schema, kinds := readContract(t), make(map[any]bool)

	for name, whole := range examples(t) {
		kinds[whole["kind"]] = true

		err := schema.refuses(encoded(t, whole))
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}

		for place, more := range withMore(t, name) {
			if schema.refuses(more) == nil {
				t.Errorf("%s%s is taken with a member more", name, place)
			}
		}
	}

	if want := 5; len(kinds) != want {
		t.Errorf("examples of %d kinds, want %d", len(kinds), want)
	}
}

func decodeFile(t *testing.T, name string, into any) {
	t.Helper()

	err := json.Unmarshal(readFile(t, name), into, json.RejectUnknownMembers(true))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func edited(t *testing.T, node any, path []string, value any) any {
	t.Helper()

	if len(path) == 0 {
		return value
	}

	switch inner := node.(type) {
	case members:
		next := edited(t, inner[path[0]], path[1:], value)
		if next == nil {
			delete(inner, path[0])
		} else {
			inner[path[0]] = next
		}

		return inner
	case []any:
		index, err := strconv.Atoi(path[0])
		if err != nil || index >= len(inner) {
			t.Fatalf("no place %q in a list of %d", path[0], len(inner))
		}

		inner[index] = edited(t, inner[index], path[1:], value)

		return inner
	default:
		t.Fatalf("no place %q in %v", path[0], node)

		return nil
	}
}

func edits(t *testing.T, list string) []edit {
	t.Helper()

	all, names := make([]edit, 0), make([]string, 0)

	for line := range bytes.Lines(readFile(t, "testdata/"+list+".jsonl")) {
		var one edit

		err := json.Unmarshal(line, &one, json.RejectUnknownMembers(true))
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}

		if slices.Contains(names, one.Name) {
			t.Fatalf("%q stands twice", one.Name)
		}

		all, names = append(all, one), append(names, one.Name)
	}

	if len(all) == 0 {
		t.Fatalf("nothing in %s", list)
	}

	return all
}

func encoded(t *testing.T, value any) []byte {
	t.Helper()

	content, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}

	return content
}

func example(t *testing.T, name string) members {
	t.Helper()

	whole, there := examples(t)[name]
	if !there {
		t.Fatalf("no example %q", name)
	}

	return whole
}

func examples(t *testing.T) map[string]members {
	t.Helper()

	all := make(map[string]members)
	decodeFile(t, "testdata/examples.json", &all)

	return all
}

func partsOf(path string, schema *jsonschema.Schema) map[string]*jsonschema.Schema {
	parts := make(map[string]*jsonschema.Schema)

	for name, part := range schema.Definitions {
		parts["#/definitions/"+name] = part
	}

	for name, part := range schema.Properties {
		if part.Ref == "" {
			parts[path+"/"+name] = part
		}
	}

	if schema.Items != nil && schema.Items.Ref == "" && schema.Items.Properties != nil {
		maps.Copy(parts, partsOf(path+"/*", schema.Items))
	}

	return parts
}

func readContract(tb testing.TB) contractSchema {
	tb.Helper()

	return contractSchema{held: resolved(tb, contract)}
}

func readFile(tb testing.TB, name string) []byte {
	tb.Helper()

	content, err := os.ReadFile(name) //nolint:gosec // The names are of these tests.
	if err != nil {
		tb.Fatal(err)
	}

	return content
}

func readSchema(tb testing.TB, name string) *jsonschema.Schema {
	tb.Helper()

	schema := new(jsonschema.Schema)

	err := json.Unmarshal(readFile(tb, name), schema)
	if err != nil {
		tb.Fatalf("%s: %v", name, err)
	}

	if schema.Schema != dialect {
		tb.Errorf("%s is written in %q, not in draft-07", name, schema.Schema)
	}

	return schema
}

func resolved(tb testing.TB, name string) *jsonschema.Resolved {
	tb.Helper()

	held, err := readSchema(tb, name).Resolve(&jsonschema.ResolveOptions{
		BaseURI: "file:///" + name,
		Loader: func(uri *url.URL) (*jsonschema.Schema, error) {
			return readSchema(tb, strings.TrimPrefix(uri.Path, "/")), nil
		},
	})
	if err != nil {
		tb.Fatal(err)
	}

	return held
}

func placesOf(path string, node any) []string {
	places := make([]string, 0)

	switch inner := node.(type) {
	case members:
		for _, name := range slices.Sorted(maps.Keys(inner)) {
			places = append(places, path+"/"+name)
			places = append(places, placesOf(path+"/"+name, inner[name])...)
		}
	case []any:
		for index := range inner[:triedOf(path, inner)] {
			place := path + "/" + strconv.Itoa(index)
			places = append(places, place)
			places = append(places, placesOf(place, inner[index])...)
		}
	default:
	}

	return places
}

func recordsOf(path string, node any) []string {
	records := make([]string, 0)

	switch inner := node.(type) {
	case members:
		records = append(records, path)
		for name := range inner {
			records = append(records, recordsOf(path+"/"+name, inner[name])...)
		}
	case []any:
		for index := range inner {
			records = append(records, recordsOf(path+"/"+strconv.Itoa(index), inner[index])...)
		}
	default:
	}

	return records
}

// TriedOf leaves out what repeats: the runs after the first, and the marks after the second.
func triedOf(path string, list []any) int {
	if slices.ContainsFunc(list, func(one any) bool {
		_, number := one.(float64)

		return number
	}) {
		return 1
	}

	if strings.HasSuffix(path, "/marks") {
		return min(len(list), 2)
	}

	return len(list)
}

// WithMore gives an example with a member more in each of its records, one at a time.
func withMore(t *testing.T, name string) map[string][]byte {
	t.Helper()

	all := make(map[string][]byte)

	for _, place := range recordsOf("", example(t, name)) {
		path := strings.Split(place+"/zz", "/")[1:]
		all[place] = encoded(t, edited(t, example(t, name), path, true))
	}

	return all
}

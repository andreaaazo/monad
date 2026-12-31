// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package schema

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestRoleIsTheOneThatTheHostFileNames(t *testing.T) {
	t.Parallel()

	settings := make(map[string]any)
	for name, trial := range map[string]struct {
		role any
		want string
	}{
		"none":        {},
		"no group":    {role: "server"},
		"one":         {role: map[string]any{"server": settings}, want: "server"},
		"no settings": {role: map[string]any{"server": nil}},
		"more than one": {
			role: map[string]any{"server": settings, "cloud": settings}, want: "cloud",
		},
	} {
		if role := Role(map[string]any{"role": trial.role}); role != trial.want {
			t.Errorf("%s: Role() = %q, want %q", name, role, trial.want)
		}
	}
}

func TestInstallsTheRolesThatItAsksAlone(t *testing.T) {
	t.Parallel()

	roles := map[string]*Field{"server": {Kind: Group}}
	whole := &Field{Fields: map[string]*Field{"role": {Fields: roles, NotYet: []string{"cloud"}}}}
	empty := &Field{Fields: map[string]*Field{"role": nil}}
	for name, tried := range map[string]struct {
		asked *Field
		role  string
		want  bool
	}{
		"asked":             {asked: whole, role: "server", want: true},
		"not yet":           {asked: whole, role: "cloud"},
		"unknown":           {asked: whole, role: "phone"},
		"no role":           {asked: &Field{}, role: "server"},
		"a role of nothing": {asked: empty, role: "server"},
		"no questions":      {role: "server"},
	} {
		if found := tried.asked.Installs(tried.role); found != tried.want {
			t.Errorf("%s: Installs(%q) = %t", name, tried.role, found)
		}
	}
}

func TestFieldReadsEveryKindThatTheISOWrites(t *testing.T) {
	t.Parallel()

	written, openErr := os.Open("testdata/questions.json")
	if openErr != nil {
		t.Fatal(openErr)
	}
	defer func() {
		if closeErr := written.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()

	decoder := json.NewDecoder(written)
	decoder.DisallowUnknownFields()
	read := &Field{}
	if decodeErr := decoder.Decode(read); decodeErr != nil {
		t.Fatal(decodeErr)
	}

	numbers := []string{"one", "two"}
	want := map[string]*Field{
		"choice": {Description: "The choice.", Kind: Choice, Values: numbers},
		"group": {
			Description: "The group.",
			Fields:      map[string]*Field{"inside": {Kind: Text}},
			Kind:        Group,
		},
		"list":     {Description: "The list.", Kind: List, Values: numbers},
		"optional": {Description: "The optional.", Kind: Text, Optional: true},
		"required": {Description: "The required.", Kind: List, Required: true, Values: numbers},
		"switch":   {Description: "The switch.", Kind: Switch},
		"table":    {Description: "The table.", Kind: Table},
		"text":     {Description: "The text.", Kind: Text, Pattern: "[a-z]+"},
		"variant": {
			Description: "The variant.",
			Fields:      map[string]*Field{"one": {Fields: make(map[string]*Field), Kind: Group}},
			Kind:        Variant,
			NotYet:      []string{"server"},
		},
		"worked": {Description: "The worked.", Kind: Worked},
	}
	if read.Kind != Group || len(read.Fields) != len(want) {
		t.Errorf("read a %s of %d fields, want %d", read.Kind, len(read.Fields), len(want))
	}
	for name, field := range want {
		if !reflect.DeepEqual(read.Fields[name], field) {
			t.Errorf("%s was read as %+v, want %+v", name, read.Fields[name], field)
		}
	}
}

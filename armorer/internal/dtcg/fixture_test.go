// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the executable specification.
package dtcg

import (
	"errors"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"
)

const documentName = "colors.resolver.json"

type folder map[string]string

func (files folder) open() fs.FS {
	opened := make(fstest.MapFS, len(files))
	for name, content := range files {
		opened[name] = &fstest.MapFile{Data: []byte(content)}
	}

	return opened
}

type refusalCase struct {
	name    string
	content string
	want    Error
}

func checkRefusal(t *testing.T, err error, want *Error) {
	t.Helper()

	refusal, found := errors.AsType[*Error](err)
	if !found {
		t.Fatalf("got error %v, want %s", err, want.Error())
	}

	got := *refusal
	got.Err = nil

	if got != *want {
		t.Errorf("got %+v, want %+v", got, *want)
	}
}

func gray(lightness string) string {
	return `{"$type":"color","$value":` + oklch(lightness+`,0,0`) + `}`
}

func oklch(components string) string {
	return `{"colorSpace":"oklch","components":[` + components + `]}`
}

func oneFile(content string) folder {
	return folder{
		documentName: `{
			"version": "2025.10",
			"sets": {"base": {"sources": [{"$ref": "base.json"}]}},
			"resolutionOrder": [{"$ref": "#/sets/base"}]
		}`,
		"base.json": content,
	}
}

func themed(base, dark string) folder {
	return folder{
		documentName: `{
			"version": "2025.10",
			"sets": {"base": {"sources": [{"$ref": "base.json"}]}},
			"modifiers": {"theme": {"contexts": {"light": [], "dark": [{"$ref": "dark.json"}]}}},
			"resolutionOrder": [{"$ref": "#/sets/base"}, {"$ref": "#/modifiers/theme"}]
		}`,
		"base.json": base,
		"dark.json": dark,
	}
}

func checkTokens(t *testing.T, files folder, input Input, want []Token) {
	t.Helper()

	document, err := loadFrom(files.open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	got, err := document.Resolve(input)
	if err != nil {
		t.Fatalf("resolve %v: %v", input, err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("for %v got %+v, want %+v", input, got, want)
	}
}

func checkResolveRefusal(t *testing.T, files folder, input Input, want *Error) {
	t.Helper()

	document, err := loadFrom(files.open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	tokens, err := document.Resolve(input)
	checkRefusal(t, err, want)

	if tokens != nil {
		t.Errorf("got %+v beside the refusal", tokens)
	}
}

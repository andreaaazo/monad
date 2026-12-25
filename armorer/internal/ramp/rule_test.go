// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package ramp

import (
	"encoding/json/v2"
	"errors"
	"testing"
)

func TestReadGivesEveryMember(t *testing.T) {
	t.Parallel()

	got, err := Read([]byte(`{
		"$schema": "./any.schema.json",
		"from": "a.dark",
		"group": "a.steps",
		"peak": {"chroma": 0.04, "lightness": 0.5},
		"round": {"chroma": 0.001, "hue": 0.1},
		"to": "a.light"
	}`))
	if err != nil {
		t.Fatal(err)
	}

	want := Rule{
		Schema: "./any.schema.json",
		From:   "a.dark",
		Group:  "a.steps",
		To:     "a.light",
		Peak:   Peak{Chroma: 0.04, Lightness: 0.5},
		Round:  Round{Chroma: 0.001, Hue: 0.1},
	}
	if *got != want {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

func TestReadRefusesRuleWithoutPaths(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		content string
	}{
		{name: "group absent", content: `{"from":"a","to":"b"}`},
		{name: "group null", content: `{"from":"a","group":null,"to":"b"}`},
		{name: "group empty", content: `{"from":"a","group":"","to":"b"}`},
		{name: "from absent", content: `{"group":"g","to":"b"}`},
		{name: "from null", content: `{"from":null,"group":"g","to":"b"}`},
		{name: "from empty", content: `{"from":"","group":"g","to":"b"}`},
		{name: "to absent", content: `{"from":"a","group":"g"}`},
		{name: "to null", content: `{"from":"a","group":"g","to":null}`},
		{name: "to empty", content: `{"from":"a","group":"g","to":""}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := Read([]byte(testCase.content))
			if !errors.Is(err, ErrPath) {
				t.Errorf("got %v, want %v", err, ErrPath)
			}
		})
	}
}

func TestReadRefusesWhatIsNotRule(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		content string
	}{
		{name: "not JSON", content: `{`},
		{name: "unknown member", content: `{"from":"a","to":"b","hue":"linear"}`},
		{name: "name in another case", content: `{"from":"a","to":"b","Peak":{}}`},
		{name: "repeated member", content: `{"from":"a","from":"c","to":"b"}`},
		{name: "number as text", content: `{"from":"a","to":"b","peak":{"chroma":"0.1"}}`},
		{name: "round as a list", content: `{"from":"a","to":"b","round":[0.1]}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := Read([]byte(testCase.content))
			if err == nil || errors.Is(err, ErrPath) {
				t.Errorf("got %v, want an error of the decoder", err)
			}
		})
	}

	_, err := Read([]byte(`{"from":"a","to":"b","hue":"linear"}`))
	if !errors.Is(err, json.ErrUnknownName) {
		t.Errorf("got %v, want %v", err, json.ErrUnknownName)
	}
}

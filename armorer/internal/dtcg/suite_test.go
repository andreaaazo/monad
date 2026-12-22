// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package dtcg

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
)

const (
	accepted     = "Accepted"
	expectations = "testdata/dtcg-2025.10.expected.json"
	suiteDigest  = "a54c774aedba3a4a94b82d7578918a2f40036d27399a56eebadd617e1f03b53b"
	suiteFolder  = "testdata/dtcg-2025.10"
)

type suiteManifest struct {
	Tests []suiteFixture `json:"tests"`
}

type suiteFixture struct {
	Input string `json:"input"`
	Type  string `json:"type"`
}

type expectation struct {
	Feature string `json:"feature"`
	Kind    string `json:"kind"`
}

func TestSuiteFixturesEndAsExpected(t *testing.T) {
	t.Parallel()

	suite := os.DirFS(suiteFolder)
	rows := readExpectations(t)

	for name := range readFixtures(t, suite) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := readSuiteFixture(t, suite, name); got != rows[name] {
				t.Errorf("got %+v, want %+v", got, rows[name])
			}
		})
	}
}

func TestSuiteHasOneRowPerFixture(t *testing.T) {
	t.Parallel()

	rows := readExpectations(t)
	fixtures := readFixtures(t, os.DirFS(suiteFolder))

	names := slices.Sorted(maps.Keys(rows))
	if want := slices.Sorted(maps.Keys(fixtures)); !slices.Equal(names, want) {
		t.Errorf("got rows for %v, want one for each of %v", names, want)
	}

	for name, row := range rows {
		isAccepted := row.Kind == accepted
		if fixtures[name] && !isAccepted && row.Kind != string(Unsupported) {
			t.Errorf("the row of the valid fixture %s refuses it as %s", name, row.Kind)
		}

		if !fixtures[name] && isAccepted {
			t.Errorf("the row of the invalid fixture %s accepts it", name)
		}
	}
}

func TestSuiteIsTheOnePublished(t *testing.T) {
	t.Parallel()

	suite := os.DirFS(suiteFolder)
	names := make([]string, 0)

	err := fs.WalkDir(suite, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			names = append(names, "./"+name)
		}

		return err
	})
	if err != nil {
		t.Fatalf("list the suite: %v", err)
	}

	slices.Sort(names)

	list := sha256.New()

	for _, name := range names {
		content, readErr := fs.ReadFile(suite, path.Clean(name))
		if readErr != nil {
			t.Fatalf("read the suite: %v", readErr)
		}

		digest := sha256.Sum256(content)

		_, err = list.Write([]byte(hex.EncodeToString(digest[:]) + "  " + name + "\n"))
		if err != nil {
			t.Fatalf("add %s to the digest: %v", name, err)
		}
	}

	if got := hex.EncodeToString(list.Sum(nil)); got != suiteDigest {
		t.Errorf("got the digest %s, want %s", got, suiteDigest)
	}
}

func readExpectations(t *testing.T) map[string]expectation {
	t.Helper()

	content, err := os.ReadFile(expectations)
	if err != nil {
		t.Fatalf("read the expectations: %v", err)
	}

	rows := make(map[string]expectation)

	err = json.Unmarshal(content, &rows, json.RejectUnknownMembers(true))
	if err != nil {
		t.Fatalf("decode the expectations: %v", err)
	}

	return rows
}

func readFixtures(t *testing.T, suite fs.FS) map[string]bool {
	t.Helper()

	valid := make(map[string]bool)

	for _, part := range []string{"format", "resolver"} {
		content, err := fs.ReadFile(suite, part+"/manifest.json")
		if err != nil {
			t.Fatalf("read the manifest: %v", err)
		}

		var manifest suiteManifest

		err = json.Unmarshal(content, &manifest)
		if err != nil {
			t.Fatalf("decode the manifest of %s: %v", part, err)
		}

		for _, fixture := range manifest.Tests {
			switch fixture.Type {
			case "NegativeEvaluationTest":
				valid[path.Join(part, fixture.Input)] = false
			case "PositiveEvaluationTest":
				valid[path.Join(part, fixture.Input)] = true
			default:
				t.Fatalf("got the unknown type %q for %s", fixture.Type, fixture.Input)
			}
		}
	}

	return valid
}

func readSuiteFixture(t *testing.T, suite fs.FS, name string) expectation {
	t.Helper()

	content, err := fs.ReadFile(suite, name)
	if err != nil {
		t.Fatalf("read the fixture: %v", err)
	}

	files := folder{documentName: string(content)}
	if strings.HasPrefix(name, "format/") {
		files = oneFile(string(content))
	}

	document, err := loadFrom(files.open(), documentName)
	if err == nil {
		_, err = document.Resolve(nil)
	}

	if err == nil {
		return expectation{Kind: accepted}
	}

	refusal, found := errors.AsType[*Error](err)
	if !found {
		t.Fatalf("got an error of another type: %v", err)
	}

	if refusal.Kind == Unsupported {
		return expectation{Feature: refusal.Detail, Kind: string(refusal.Kind)}
	}

	return expectation{Kind: string(refusal.Kind)}
}

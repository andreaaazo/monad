// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package dtcg

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDeclaredGivesEachFileAsItIs(t *testing.T) {
	t.Parallel()

	got, err := Declared(writeFolder(t, withMadeFile()), documentName, "made.json")
	if err != nil {
		t.Fatal(err)
	}

	want := []Token{
		{Path: "r.a", Description: "Own.", Value: Color{Lightness: 0.1}},
		{Path: "r.c", Alias: "r.absent"},
		{Path: "r.a", Alias: "r.b"},
		{Path: "r.c", Alias: "r.absent"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeclaredReadsFilesFromTheFolderOfTheDocument(t *testing.T) {
	t.Parallel()

	files := make(fstest.MapFS)
	for name, content := range withMadeFile() {
		files["colors/"+name] = &fstest.MapFile{Data: []byte(content)}
	}

	got, err := declaredIn(files, "colors/"+documentName, []string{"colors/made.json"})
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 4 {
		t.Errorf("got %+v, want 4 tokens", got)
	}
}

func TestDeclaredReadsFileNamedTwiceOnce(t *testing.T) {
	t.Parallel()

	files := withMadeFile()
	files[documentName] = strings.Replace(
		files[documentName], `"light": []`,
		`"light": [{"$ref": "dark.json"}, {"$ref": "./dark.json"}, {"$ref": "./made.json"}]`, 1,
	)

	got, err := Declared(writeFolder(t, files), documentName, "made.json")
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 4 {
		t.Errorf("got %+v, want 4 tokens", got)
	}
}

func TestDeclaredOpensNoneOfTheFilesLeftOut(t *testing.T) {
	t.Parallel()

	files := withMadeFile()
	files["dark.json"] = `{`
	dir := writeFolder(t, files)

	got, err := Declared(dir, documentName, "made.json", "dark.json")
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Errorf("got %+v, want 2 tokens", got)
	}

	for _, except := range [][]string{{"made.json", "other.json"}, {"other.json", "made.json"}} {
		_, err = Declared(dir, documentName, except...)
		checkRefusal(t, err, &Error{
			Kind: InvalidReference, File: documentName, Detail: "other.json",
		})
	}
}

func TestDeclaredRefusesFaults(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		edit   func(files folder)
		name   string
		except string
		want   Error
	}{
		{
			name:   "file the document does not name",
			except: "other.json",
			want:   Error{Kind: InvalidReference, File: documentName, Detail: "other.json"},
		},
		{
			name:   "no document",
			edit:   func(files folder) { delete(files, documentName) },
			except: "made.json",
			want:   Error{Kind: Read, File: documentName},
		},
		{
			name:   "document not readable",
			edit:   func(files folder) { files[documentName] = `{` },
			except: "made.json",
			want:   Error{Kind: Syntax, File: documentName},
		},
		{
			name:   "no token file",
			edit:   func(files folder) { delete(files, "dark.json") },
			except: "made.json",
			want:   Error{Kind: Read, File: "dark.json"},
		},
		{
			name:   "token file not readable",
			except: "dark.json",
			want:   Error{Kind: Syntax, File: "made.json"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := withMadeFile()
			if testCase.edit != nil {
				testCase.edit(files)
			}

			_, err := Declared(writeFolder(t, files), documentName, testCase.except)
			checkRefusal(t, err, &testCase.want)
		})
	}

	_, err := Declared(filepath.Join(t.TempDir(), "absent"), documentName, "made.json")
	checkRefusal(t, err, &Error{Kind: Read, File: documentName})
}

func withMadeFile() folder {
	files := themed(
		`{"r":{"$type":"color","a":{"$description":"Own.","$value":`+oklch("0.1,0,0")+`},
			"c":{"$value":"{r.absent}"}}}`,
		`{"r":{"a":{"$value":"{r.b}"},"c":{"$value":"{r.absent}"}}}`,
	)
	files["made.json"] = `{`
	files[documentName] = strings.Replace(
		files[documentName], `{"$ref": "base.json"}`,
		`{"$ref": "made.json"}, {"$ref": "base.json"}`, 1,
	)

	return files
}

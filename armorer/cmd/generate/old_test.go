// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/css"
)

const (
	aged   = "zz"
	signed = "../../tokens"
)

type (
	resolvedFile struct {
		Deprecated map[string]string `json:"deprecated"`
		Views      []resolvedView    `json:"views"`
	}
	resolvedView struct {
		Tokens map[string]any `json:"tokens"`
	}
)

func TestEachNameOfTodayCanBecomeOld(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	err := os.CopyFS(dir, os.DirFS(signed))
	if err != nil {
		t.Fatal(err)
	}

	files, err := fs.Glob(os.DirFS(signed), "*.tokens.json")
	if err != nil {
		t.Fatal(err)
	}

	inside, err := fs.Glob(os.DirFS(signed), "*/*.tokens.json")
	if err != nil {
		t.Fatal(err)
	}

	files = append(files, inside...)

	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, ageFile(t, filepath.Join(dir, file))...)
	}

	checkAgedSheet(t, dir, names)
	checkAgedViews(t, dir, names)

	if want := generate(t, signed, rolesFile); !bytes.Equal(generate(t, dir, rolesFile), want) {
		t.Error("the list of the roles names an old one")
	}
}

func TestTheReadmeNamesTheRolesThatCannotChangeTheirName(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}

	said := regexp.MustCompile(
		`two names, and [^:]* cannot either: these change only with a break`,
	).Find(content)
	named := regexp.MustCompile("`([a-z.]+)`").FindAllSubmatch(said, -1)

	names := make([]string, 0, len(named))
	for _, name := range named {
		names = append(names, string(name[1]))
	}

	slices.Sort(names)

	want := slices.DeleteFunc(ageless(), func(name string) bool { return name == "primitive" })
	if !slices.Equal(names, want) {
		t.Errorf("README.md says that %q cannot change, want %q", names, want)
	}

	for _, name := range want {
		checkRefusedName(t, name)
	}
}

func age(group map[string]any, above string) []string {
	names := make([]string, 0)

	for _, name := range slices.Collect(maps.Keys(group)) {
		token, isGroup := group[name].(map[string]any)
		path := above + name

		if !isGroup || name[0] == '$' || slices.Contains(ageless(), path) {
			continue
		}

		target, holds := path, isInUse(token)
		if _, isToken := token["$value"]; !isToken {
			target, holds = path+".$root", isInUse(token["$root"])
			names = append(names, age(token, path+".")...)
		}

		if holds {
			names = append(names, path)
			group[name+aged] = map[string]string{
				"$deprecated": "Use {" + path + "}.", "$value": "{" + target + "}",
			}
		}
	}

	return names
}

func ageFile(t *testing.T, name string) []string {
	t.Helper()

	content, err := os.ReadFile(filepath.Clean(name))
	if err != nil {
		t.Fatal(err)
	}

	file := make(map[string]any)

	err = json.Unmarshal(content, &file)
	if err != nil {
		t.Fatal(err)
	}

	names := age(file, "")

	content, err = json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(name, content, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return names
}

func ageless() []string {
	return []string{"color.surface.page", "color.text.display", "color.text.primary", "primitive"}
}

func checkAgedSheet(t *testing.T, dir string, names []string) {
	t.Helper()

	sheet, today := generate(t, dir, sheetFile), generate(t, signed, sheetFile)

	for _, name := range names {
		written := strings.ReplaceAll(name, ".", "-")
		for now, old := range map[string]string{
			` --` + written + `: `:        `--` + written + aged + `: var\(--` + written + `\);`,
			`\.` + written + `[^a-z0-9-]`: `\.` + written + aged + `[,)]`,
		} {
			want := len(regexp.MustCompile(now).FindAll(today, -1))
			if got := len(regexp.MustCompile(old).FindAll(sheet, -1)); got != want {
				t.Errorf("the sheet holds %s %d times, want %d", old, got, want)
			}
		}
	}

	for _, edit := range [][2]string{
		{`\n +--[a-z0-9-]+` + aged + `: var\(--[a-z0-9-]+\);`, ""},
		{`, \.[a-z0-9-]+` + aged, ""},
		{`:is\((\.[a-z0-9-]+)\)`, "$1"},
	} {
		sheet = regexp.MustCompile(edit[0]).ReplaceAll(sheet, []byte(edit[1]))
	}

	if !bytes.Equal(sheet, today) {
		t.Errorf("the sheet without its old names is not the one of today: %s", sheet)
	}
}

func checkAgedViews(t *testing.T, dir string, names []string) {
	t.Helper()

	got, today := generatedViews(t, dir), generatedViews(t, signed)
	words := make(map[string]string)
	maps.Copy(words, today.Deprecated)

	for index, shown := range today.Views {
		want := maps.Clone(shown.Tokens)

		for _, name := range names {
			if form, stands := shown.Tokens[name]; stands {
				want[name+aged], words[name+aged] = form, "Use {"+name+"}."
			}
		}

		if !reflect.DeepEqual(got.Views[index].Tokens, want) {
			t.Errorf("view %d holds %v, want %v", index, got.Views[index].Tokens, want)
		}
	}

	if len(words) == len(today.Deprecated) || !maps.Equal(got.Deprecated, words) {
		t.Errorf("got the old names %v, want %v", got.Deprecated, words)
	}
}

func checkRefusedName(t *testing.T, name string) {
	t.Helper()

	dir := t.TempDir()

	err := os.CopyFS(dir, os.DirFS(signed))
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(name, ".")
	giveOldName(t, dir, `{"color":{"`+parts[1]+`":{"`+parts[2]+
		aged+`":{"$deprecated":"Use {`+name+`}.","$type":"color","$value":"{`+name+`}"}}},`)

	err = run([]string{dir, sheetFile}, new(bytes.Buffer))
	if !errors.Is(err, css.ErrOld) {
		t.Errorf("an old name for %s gives %v, want %v", name, err, css.ErrOld)
	}
}

func giveOldName(t *testing.T, dir, group string) {
	t.Helper()

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}

	content, err := root.ReadFile("mark.tokens.json")
	if err != nil {
		t.Fatal(err)
	}

	err = root.WriteFile("mark.tokens.json", append([]byte(group), content[1:]...), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	err = root.Close()
	if err != nil {
		t.Fatal(err)
	}
}

func generate(t *testing.T, dir, file string) []byte {
	t.Helper()

	output := new(bytes.Buffer)

	err := run([]string{dir, file}, output)
	if err != nil {
		t.Fatal(err)
	}

	return output.Bytes()
}

func generatedViews(t *testing.T, dir string) resolvedFile {
	t.Helper()

	var file resolvedFile

	err := json.Unmarshal(generate(t, dir, viewsFile), &file)
	if err != nil {
		t.Fatal(err)
	}

	return file
}

func isInUse(token any) bool {
	members, isGroup := token.(map[string]any)
	_, isToken := members["$value"]
	_, isOld := members["$deprecated"]

	return isGroup && isToken && !isOld
}

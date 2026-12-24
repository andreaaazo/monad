// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// REUSE-IgnoreStart // The tests below quote the copyright lines of others.

//nolint:funlen,goconst,godoclint,maintidx // Tables of faults are the specification.
package fonts

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

type (
	edit    = func(list, families, barlow members)
	members = map[string]any
)

type family struct {
	Files      map[string]string `json:"files"`
	License    map[string]string `json:"license"`
	Repository string            `json:"repository"`
}

type schemaCase struct {
	edit edit
	name string
}

func TestEachFileIsTheOneRecorded(t *testing.T) {
	t.Parallel()

	for _, name := range findChanged(".", placeDigests(readFamilies(t))) {
		t.Errorf("armorer/fonts/%s is not the one file that armorer/fonts/fonts.json records: "+
			"take it from its origin again", name)
	}
}

func TestEachChangedFileIsFound(t *testing.T) {
	t.Parallel()

	const (
		nothing = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		text    = "982d9e3eb996f559e633f4d194def3761d909f5a3b647d1a851fead67c32c9d1"
	)

	root := t.TempDir()
	write(t, root, "family/changed.txt", "text\n")
	write(t, root, "family/same.txt", "text")
	write(t, root, "family/twice.txt", "text")
	write(t, root, "family/two.txt", "text")

	err := os.Symlink("same.txt", filepath.Join(root, "family", "link.txt"))
	if err != nil {
		t.Fatal(err)
	}

	got := findChanged(root, map[string][]string{
		"family/changed.txt": {text},
		"family/link.txt":    {text},
		"family/missing.txt": {nothing},
		"family/same.txt":    {text},
		"family/twice.txt":   {text, text},
		"family/two.txt":     {text, nothing},
	})

	want := []string{
		"family/changed.txt", "family/link.txt", "family/missing.txt", "family/twice.txt",
		"family/two.txt",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEachFamilyHasItsLicense(t *testing.T) {
	t.Parallel()

	records := string(readFile(t, "../../REUSE.toml"))

	for name, family := range readFamilies(t) {
		for origin := range family.License {
			license := string(readFile(t, name+"/"+path.Base(origin)))
			if !isLicensed(name, family.Repository, license, records) {
				t.Errorf("the license text of %s, its repository in armorer/fonts/fonts.json and "+
					"its block in REUSE.toml do not agree", name)
			}
		}
	}
}

func TestEachLicenseFaultIsFound(t *testing.T) {
	t.Parallel()

	const (
		repository = "https://github.com/jpt/barlow"
		holder     = "2017 The Barlow Project Authors (" + repository + ")"
		license    = "Copyright " + holder + "\n\n" +
			"This Font Software is licensed under the SIL Open Font License, Version 1.1.\n"
		record = `
[[annotations]]
path = "armorer/fonts/barlow/**"
precedence = "override"
SPDX-FileCopyrightText = "` + holder + `"
SPDX-License-Identifier = "OFL-1.1-no-RFN"
`
	)

	signed := strings.Replace(license, "Copyright 2017", "Copyright (c) 2017", 1)
	for _, text := range []string{license, signed} {
		if !isLicensed("barlow", repository, text, "version = 1\n"+record+"\n") {
			t.Errorf("%q is refused", text)
		}
	}

	for name, change := range map[string][2]string{
		"a fork":            {"jpt/barlow)", "fork/barlow)"},
		"a like host":       {"github.com/jpt/barlow)", "github-com/jpt/barlow)"},
		"a line before":     {"Copyright 2017", "Authors\nCopyright 2017"},
		"a longer address":  {"barlow)", "barlow-2)"},
		"a long holder":     {"The Barlow", "The\nBarlow"},
		"a reserved name":   {"barlow)", "barlow) with Reserved Font Name Barlow"},
		"a name before it":  {"Authors (", "Authors, with Reserved Font Name Barlow ("},
		"a name on a line":  {")\n\n", ")\nwith Reserved Font Name Barlow\n\n"},
		"a name after it":   {")\n\n", ")\n\nwith Reserved Font Name Barlow\n\n"},
		"another version":   {"Version 1.1.", "Version 1.0."},
		"a later version":   {"Version 1.1.", "Version 1.1.1."},
		"a folder too wide": {"fonts/barlow/**", "fonts/**"},
		"another family":    {"fonts/barlow/**", "fonts/inter/**"},
		"another holder":    {"Text = \"2017", "Text = \"2018"},
		"another license":   {"OFL-1.1-no-RFN", "AGPL-3.0-or-later"},
		"a like license":    {"OFL-1.1-no-RFN", "OFL-1.1-RFN"},
		"no precedence":     {"precedence = \"override\"\n", ""},
	} {
		both := strings.ReplaceAll(license+"\x00"+record, change[0], change[1])

		text, records, _ := strings.Cut(both, "\x00")
		if isLicensed("barlow", repository, text, records) {
			t.Errorf("%s is taken", name)
		}
	}
}

func TestFilesOfOneNameStayApart(t *testing.T) {
	t.Parallel()

	got := placeDigests(map[string]family{
		"one": {
			Files:      map[string]string{"a/font.ttf": "1", "b/font.ttf": "2", "font.woff2": "3"},
			License:    map[string]string{"OFL.txt": "4"},
			Repository: "",
		},
		"two": {Files: nil, License: map[string]string{"OFL.txt": "5"}, Repository: ""},
	})
	slices.Sort(got["one/font.ttf"])

	want := map[string][]string{
		"one/OFL.txt":    {"4"},
		"one/font.ttf":   {"1", "2"},
		"one/font.woff2": {"3"},
		"two/OFL.txt":    {"5"},
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheRepositoryHoldsNoOtherFont(t *testing.T) {
	t.Parallel()

	for _, name := range findStrays(t, ".", placeDigests(readFamilies(t))) {
		t.Errorf("%s is not in armorer/fonts/fonts.json: take it out before you push, "+
			"since what is public cannot be called back", name)
	}
}

func TestEachStrayIsFound(t *testing.T) {
	t.Parallel()

	const font, text = "wOF2\x00\x01\x00\x00\x00\x00\x00\x00", "text"

	page := strings.Repeat(" ", 512) + base64.StdEncoding.EncodeToString([]byte(font))
	root := t.TempDir()
	runGit(t, root, "init", "--quiet")

	write(t, root, ".gitignore", "ignored.woff2")
	write(t, root, "barlow/listed.woff2", font)
	write(t, root, "slice/fonts/barlow/listed.woff2", font)
	write(t, root, "slice/fonts/barlow/stray.md", text)
	write(t, root, "slice/fonts/fonts.json", text)
	write(t, root, "slice/fonts/tracked.woff2", font)
	write(t, root, "removed.woff2", font)
	write(t, root, "replaced/font.woff2", font)
	write(t, root, "tracked.txt", text)
	runGit(t, root, "add", ".")

	err := errors.Join(
		os.Remove(filepath.Join(root, "removed.woff2")),
		os.RemoveAll(filepath.Join(root, "replaced")),
		os.Symlink("ignored.woff2", filepath.Join(root, "link.woff2")),
	)
	if err != nil {
		t.Fatal(err)
	}

	write(t, root, "ignored.woff2", font)
	write(t, root, "long page.css", page)
	write(t, root, "new folder/font.bin", font)
	write(t, root, "new folder/slice/fonts/barlow/notes.md", text)
	write(t, root, "replaced", text)
	runGit(t, root, "init", "--quiet", "nested")

	got := findStrays(t, filepath.Join(root, "slice", "fonts"), map[string][]string{
		"barlow/listed.woff2": {"1"},
	})
	slices.Sort(got)

	want := []string{
		"barlow/listed.woff2", "long page.css", "new folder/font.bin", "removed.woff2",
		"replaced/font.woff2", "slice/fonts/barlow/stray.md", "slice/fonts/tracked.woff2",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGitSeesNothingOfTheMachine(t *testing.T) {
	decoy, home, root := t.TempDir(), t.TempDir(), t.TempDir()

	runGit(t, decoy, "init", "--quiet")
	write(t, home, ".config/git/ignore", "*")
	write(t, home, "config", "[core]\n\texcludesFile = "+home+"/.config/git/ignore")

	index := filepath.Join(decoy, ".git", "index")

	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "config"))
	t.Setenv("GIT_DIR", filepath.Join(decoy, ".git"))
	t.Setenv("GIT_INDEX_FILE", index)
	t.Setenv("HOME", home)

	runGit(t, root, "init", "--quiet")
	write(t, root, "new.woff2", "wOF2\x00")

	if got := findStrays(t, root, nil); !slices.Equal(got, []string{"new.woff2"}) {
		t.Errorf("got %q, want the new font alone", got)
	}

	runGit(t, root, "add", ".")

	_, err := os.Stat(index)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("another repository got the files of this one: %v", err)
	}
}

func TestFontsAreKnownByTheirContent(t *testing.T) {
	t.Parallel()

	encode := func(start string) string {
		header := start + strings.Repeat("\x00", 12-len(start))

		return base64.StdEncoding.EncodeToString([]byte(header))
	}

	image, woff2 := encode("\x89PNG\r\n\x1a\n"), encode("wOF2\x00\x01")

	for content, want := range map[string]bool{
		"\x00" + strings.Repeat("a", 33) + "LP":    true,
		"\x01" + strings.Repeat("\x00", 33) + "LP": true,
		"OTTO\x00":         true,
		"\x00\x01\x00\x00": true,
		"wOFF\x00":         true,
		"wOF2\x00":         true,
		"ttcf\x00":         true,

		"":                             false,
		"OTTO is eight in Italian":     false,
		"\x1f\x8b\x08\x00":             false,
		"\x89PNG\r\n\x1a\n\x00":        false,
		strings.Repeat("a", 34) + "LP": false,

		encode("OTTO\x00\x3f"):             true,
		encode("\x00\x01\x00\x00\x00\x3e"): true,
		encode("wOFF\x00\x01"):             true,
		encode("wOFFOTTO"):                 true,
		encode("wOF2OTTO"):                 true,
		encode("ttcf\x00\x01"):             true,
		woff2:                              true,
		image:                              false,
		"0" + woff2 + "\n" + "A" + woff2 + "\n" + "a" + woff2: false,
		"+" + woff2 + "\n" + "/" + woff2:                      false,
		woff2[:15]:                                            false,

		`{"font":"` + woff2 + `"}`:                            true,
		`{"text":"font:\n` + woff2 + `"}`:                     true,
		"FONT=" + woff2:                                       true,
		image + "\n" + woff2:                                  true,
		`url("data:font/woff2;base64,` + woff2 + `")`:         true,
		`url("data:font/woff2;base64, ` + woff2 + `")`:        true,
		`url("data:image/svg+xml,...base64%2C` + woff2 + `")`: true,
		`url("data:image/svg+xml,...base64%2c` + woff2 + `")`: true,
		`url("data:image/png;base64,` + image + `")`:          false,
	} {
		if got := holdsFont([]byte(content)); got != want {
			t.Errorf("%q: got %t, want %t", content, got, want)
		}
	}
}

func TestSchemaTakesTheList(t *testing.T) {
	t.Parallel()

	err := resolveSchema(t).Validate(decodeList(t))
	if err != nil {
		t.Error(err)
	}
}

func TestSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	commit := strings.Repeat("0123456789", 3) + "0abcdef012"
	digest := strings.Repeat("0123456789abcdef", 4)

	for _, testCase := range []schemaCase{
		{name: "every digit of a commit", edit: setBarlow("commit", commit)},
		{name: "every digit of a digest", edit: setBarlow("files", members{"a.ttf": digest})},
		{name: "a font in no folder", edit: setBarlow("files", members{"a.woff2": digest})},
		{name: "a dot in each part", edit: setBarlow("files", members{"a/b.c/d.e.ttf": digest})},
		{name: "a short license name", edit: setBarlow("license", members{"a.txt": digest})},
		{name: "a short repository", edit: setBarlow("repository", "https://github.com/a/b")},
		{name: "every digit of a version", edit: setBarlow("version", "0123456789.0123456789")},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := resolveSchema(t).Validate(editList(t, testCase.edit))
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSchemaRefusesEachFault(t *testing.T) {
	t.Parallel()

	const (
		commit = "b4726ddf91525818e85e5fce111c285b9273d764"
		digest = "186d750eb496a4c17a76385f82be6aea2ac1cf2de074a811d63786cf374ea73f"
		file   = "fonts/woff2/Barlow-Bold.woff2"
	)

	drop := func(name string) edit {
		return func(_, _, barlow members) { delete(barlow, name) }
	}
	dropFamily := func(name string) edit {
		return func(_, families, _ members) { delete(families, name) }
	}
	setFile := func(name string, digest any) edit {
		return setBarlow("files", members{name: digest})
	}
	setLicense := func(name string) edit {
		return setBarlow("license", members{name: digest})
	}

	for _, testCase := range []schemaCase{
		{name: "another schema", edit: func(list, _, _ members) {
			list["$schema"] = "./other.schema.json"
		}},
		{name: "no schema", edit: func(list, _, _ members) { delete(list, "$schema") }},
		{name: "unknown member", edit: func(list, _, _ members) { list["weights"] = 9 }},
		{name: "families in a list", edit: func(list, _, _ members) {
			list["families"] = []any{"barlow"}
		}},
		{name: "no families", edit: func(list, _, _ members) { delete(list, "families") }},
		{name: "a fifth family", edit: func(_, families, barlow members) {
			families["tiempos"] = barlow
		}},
		{name: "a family as text", edit: func(_, families, _ members) {
			families["barlow"] = "v1.408"
		}},
		{name: "no Barlow", edit: dropFamily("barlow")},
		{name: "no Inter", edit: dropFamily("inter")},
		{name: "no JetBrains Mono", edit: dropFamily("jetbrains-mono")},
		{name: "no Literata", edit: dropFamily("literata")},
		{name: "unknown member of a family", edit: setBarlow("weights", 9)},

		{name: "no commit", edit: drop("commit")},
		{name: "commit in a list", edit: setBarlow("commit", []any{commit})},
		{name: "commit in capitals", edit: setBarlow("commit", strings.ToUpper(commit))},
		{name: "commit with a g", edit: setBarlow("commit", "g"+commit[1:])},
		{name: "commit of 39 digits", edit: setBarlow("commit", commit[1:])},
		{name: "commit of 41 digits", edit: setBarlow("commit", commit+"0")},

		{name: "no files", edit: drop("files")},
		{name: "no file", edit: setBarlow("files", make(members))},
		{name: "files in a list", edit: setBarlow("files", []any{file})},
		{name: "file from the root", edit: setFile("/"+file, digest)},
		{name: "file with an empty folder", edit: setFile("fonts//Barlow-Bold.woff2", digest)},
		{name: "file above the repository", edit: setFile("../../../rsms/inter/a.woff2", digest)},
		{name: "file above a folder", edit: setFile("fonts/../../../inter/a.woff2", digest)},
		{name: "file with no name", edit: setFile(".woff2", digest)},
		{name: "file with no name in a folder", edit: setFile("fonts/.woff2", digest)},
		{name: "file with no dot", edit: setFile("fonts/woff2/Barlow-Boldwoff2", digest)},
		{name: "file with another end", edit: setFile(file+".txt", digest)},
		{name: "file of OpenType", edit: setFile("fonts/woff2/Barlow-Bold.otf", digest)},
		{name: "file of WOFF", edit: setFile("fonts/woff2/Barlow-Bold.woff", digest)},
		{name: "digest in a list", edit: setFile(file, []any{digest})},
		{name: "digest in capitals", edit: setFile(file, strings.ToUpper(digest))},
		{name: "digest with a g", edit: setFile(file, "g"+digest[1:])},
		{name: "digest of 63 digits", edit: setFile(file, digest[1:])},
		{name: "digest of 65 digits", edit: setFile(file, digest+"0")},

		{name: "no license", edit: drop("license")},
		{name: "no file of the license", edit: setBarlow("license", make(members))},
		{name: "license as text", edit: setBarlow("license", "OFL.txt")},
		{name: "license in a folder", edit: setLicense("docs/OFL.txt")},
		{name: "license with no name", edit: setLicense(".txt")},
		{name: "license with no dot", edit: setLicense("OFLtxt")},
		{name: "license with another end", edit: setLicense("OFL.txt.gz")},
		{name: "license of PDF", edit: setLicense("OFL.pdf")},
		{name: "license with a short digest", edit: setBarlow(
			"license", members{"OFL.txt": digest[1:]},
		)},
		{name: "two licenses", edit: setBarlow(
			"license", members{"FONTLOG.txt": digest, "OFL.txt": digest},
		)},

		{name: "no repository", edit: drop("repository")},
		{name: "repository in a list", edit: setBarlow(
			"repository", []any{"https://github.com/jpt/barlow"},
		)},
		{name: "repository in clear", edit: setBarlow(
			"repository", "http://github.com/jpt/barlow",
		)},
		{name: "repository of Git", edit: setBarlow(
			"repository", "git+https://github.com/jpt/barlow",
		)},
		{name: "repository of a like host", edit: setBarlow(
			"repository", "https://github-com/jpt/barlow",
		)},
		{name: "repository of another host", edit: setBarlow(
			"repository", "https://example.com/jpt/barlow",
		)},
		{name: "repository of nobody", edit: setBarlow(
			"repository", "https://github.com/barlow",
		)},
		{name: "repository with no name", edit: setBarlow(
			"repository", "https://github.com/jpt/",
		)},
		{name: "repository with an empty owner", edit: setBarlow(
			"repository", "https://github.com//barlow",
		)},
		{name: "repository with a last slash", edit: setBarlow(
			"repository", "https://github.com/jpt/barlow/",
		)},
		{name: "page of a repository", edit: setBarlow(
			"repository", "https://github.com/jpt/barlow/releases",
		)},

		{name: "no version", edit: drop("version")},
		{name: "version as a number", edit: setBarlow("version", 1.408)},
		{name: "version with one number", edit: setBarlow("version", "v1")},
		{name: "version with three numbers", edit: setBarlow("version", "v1.408.0")},
		{name: "version with no first number", edit: setBarlow("version", "v.408")},
		{name: "version with no last number", edit: setBarlow("version", "v1.")},
		{name: "version with a comma", edit: setBarlow("version", "v1,408")},
		{name: "version with a suffix", edit: setBarlow("version", "v1.408-beta")},
		{name: "version with another letter", edit: setBarlow("version", "r1.408")},
		{name: "version with a prefix", edit: setBarlow("version", "vv1.408")},
		{name: "version with a letter inside", edit: setBarlow("version", "v1.40b")},
		{name: "version with a letter first", edit: setBarlow("version", "va.408")},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if resolveSchema(t).Validate(editList(t, testCase.edit)) == nil {
				t.Error("the schema takes it")
			}
		})
	}

	if resolveSchema(t).Validate("barlow") == nil {
		t.Error("the schema takes a text for the list")
	}
}

func TestSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	schema := readSchema(t)
	described := make([]string, 0)

	for place, member := range map[string]*jsonschema.Schema{
		"": schema, "digest": schema.Definitions["digest"], "family": schema.Definitions["family"],
	} {
		if member.Description != "" {
			described = append(described, place)
		}

		for name, property := range member.Properties {
			if property.Description != "" {
				described = append(described, place+"/"+name)
			}
		}
	}

	slices.Sort(described)

	want := []string{
		"", "/$schema", "/families", "digest", "family", "family/commit", "family/files",
		"family/license", "family/repository", "family/version",
	}
	if !slices.Equal(described, want) {
		t.Errorf("the members with a description are %q, want %q", described, want)
	}
}

func decodeList(t *testing.T) members {
	t.Helper()

	list := make(members)

	err := json.Unmarshal(readFile(t, "fonts.json"), &list)
	if err != nil {
		t.Fatal(err)
	}

	return list
}

func editList(t *testing.T, change edit) members {
	t.Helper()

	list := decodeList(t)
	families, isMap := list["families"].(members)
	barlow, isFamily := families["barlow"].(members)

	if !isMap || !isFamily {
		t.Fatalf("no families or no Barlow in %v", list)
	}

	change(list, families, barlow)

	if reflect.DeepEqual(list, decodeList(t)) {
		t.Fatal("the edit changes nothing")
	}

	return list
}

func findChanged(folder string, digests map[string][]string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(digests)), func(name string) bool {
		file := filepath.Join(folder, name)

		entry, err := os.Lstat(file)
		if err != nil || !entry.Mode().IsRegular() {
			return false
		}

		content, err := os.ReadFile(file) //nolint:gosec // The list gives the names.
		digest := sha256.Sum256(content)
		want := []string{hex.EncodeToString(digest[:])}

		return err == nil && slices.Equal(digests[name], want)
	})
}

func findStrays(t *testing.T, folder string, listed map[string][]string) []string {
	t.Helper()

	places := runGit(t, folder, "rev-parse", "--show-toplevel", "--show-prefix")
	root, prefix, _ := strings.Cut(strings.TrimSuffix(places, "\n"), "\n")
	names := runGit(t, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")

	return slices.DeleteFunc(strings.Split(names, "\x00"), func(name string) bool {
		inFolder, isInFolder := strings.CutPrefix(name, prefix)
		if isInFolder && strings.Contains(inFolder, "/") {
			return listed[inFolder] != nil
		}

		return !holdsFont(readListed(t, root, name))
	})
}

func holdsFont(content []byte) bool {
	starts := []string{"AAEAA", "T1RUT", "d09GM", "d09GR", "dHRjZ"}

	return isFont(content) || slices.ContainsFunc(starts, func(start string) bool {
		inText := `(?:^|[^0-9A-Za-z+/]|\\n|%[0-9A-Fa-f]{2})` + start + `[0-9A-Za-z+/]{11}`

		return bytes.Contains(content, []byte(start)) && regexp.MustCompile(inText).Match(content)
	})
}

func isFont(content []byte) bool {
	kind := http.DetectContentType(content)

	return (strings.HasPrefix(kind, "font/") || kind == "application/vnd.ms-fontobject") &&
		bytes.IndexByte(content, 0) >= 0
}

func isLicensed(name, repository, license, records string) bool {
	start := `^Copyright (?:\(c\) )?([^\n]+ Authors \(` +
		regexp.QuoteMeta(repository) + `\))\n\n` +
		`This Font Software is licensed under the SIL Open Font License, Version 1\.1\.\n`

	holder := regexp.MustCompile(start).FindStringSubmatch(license)
	if holder == nil {
		return false
	}

	return strings.Contains(records, `
[[annotations]]
path = "armorer/fonts/`+name+`/**"
precedence = "override"
SPDX-FileCopyrightText = "`+holder[1]+`"
SPDX-License-Identifier = "OFL-1.1-no-RFN"
`)
}

func placeDigests(families map[string]family) map[string][]string {
	digests := make(map[string][]string)

	for name, family := range families {
		for _, files := range []map[string]string{family.Files, family.License} {
			for origin, digest := range files {
				place := name + "/" + path.Base(origin)
				digests[place] = append(digests[place], digest)
			}
		}
	}

	return digests
}

func readFamilies(t *testing.T) map[string]family {
	t.Helper()

	var list struct {
		Families map[string]family `json:"families"`
	}

	err := json.Unmarshal(readFile(t, "fonts.json"), &list)
	if err != nil {
		t.Fatal(err)
	}

	return list.Families
}

func readFile(t *testing.T, name string) []byte {
	t.Helper()

	content, err := os.ReadFile(name) //nolint:gosec // The names are of this repository.
	if err != nil {
		t.Fatal(err)
	}

	return content
}

func readListed(t *testing.T, root, name string) []byte {
	t.Helper()

	file := filepath.Join(root, name)

	entry, err := os.Lstat(file)
	if err != nil {
		return []byte(runGit(t, root, "show", ":"+name))
	}

	if !entry.Mode().IsRegular() {
		return nil
	}

	return readFile(t, file)
}

func readSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()

	schema := new(jsonschema.Schema)

	err := json.Unmarshal(readFile(t, "fonts.schema.json"), schema)
	if err != nil {
		t.Fatal(err)
	}

	return schema
}

func resolveSchema(t *testing.T) *jsonschema.Resolved {
	t.Helper()

	resolved, err := readSchema(t).Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}

	return resolved
}

func runGit(t *testing.T, folder string, arguments ...string) string {
	t.Helper()

	//nolint:gosec // The arguments are those of these tests.
	command := exec.CommandContext(t.Context(), "git", arguments...)
	command.Dir = folder
	command.Env = []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}

	output, err := command.Output()
	if err != nil {
		t.Fatalf("git %v: %v", arguments, err)
	}

	return string(output)
}

func setBarlow(name string, value any) edit {
	return func(_, _, barlow members) { barlow[name] = value }
}

func write(t *testing.T, root, name, content string) {
	t.Helper()

	file := filepath.Join(root, name)

	err := errors.Join(
		os.MkdirAll(filepath.Dir(file), 0o700),
		os.WriteFile(file, []byte(content), 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}
}

// REUSE-IgnoreEnd // The quotes end with the file.

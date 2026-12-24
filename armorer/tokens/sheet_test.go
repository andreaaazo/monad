// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names are the executable specification.
package tokens

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const property = `--color-[a-z0-9-]+`

func TestReadmeNamesPropertiesOfTheSheet(t *testing.T) {
	t.Parallel()

	named := regexp.MustCompile(property).FindAllString(readReadme(t), -1)
	if len(named) == 0 {
		t.Fatal("README.md names no property")
	}

	for _, name := range named {
		if !slices.Contains(propertyNames(), name) {
			t.Errorf("README.md names %s, which the sheet does not hold", name)
		}
	}
}

func TestSheetSetsNothingElse(t *testing.T) {
	t.Parallel()

	sheet := readSheet(t)

	for pattern, want := range map[string]string{
		`(?m)^ *([a-z][a-z-]*): `: "background-color, color, color-scheme, print-color-adjust",
		`(?m)^ *(.*) !important`:  "color-scheme: only dark, color-scheme: only light",
		`(?m)^ *(@media.*) \{`:    "@media print",
	} {
		matches := regexp.MustCompile(pattern).FindAllStringSubmatch(sheet, -1)

		found := make([]string, 0, len(matches))
		for _, match := range matches {
			found = append(found, match[1])
		}

		slices.Sort(found)

		if got := strings.Join(slices.Compact(found), ", "); got != want {
			t.Errorf("%s finds %q, want %q", pattern, got, want)
		}
	}
}

func TestSheetHoldsTheRolesAlone(t *testing.T) {
	t.Parallel()

	declared := regexp.MustCompile(`(?m)^ *(--[^:]+):`).FindAllStringSubmatch(readSheet(t), -1)
	got := make([]string, 0, len(declared))

	for _, name := range declared {
		got = append(got, name[1])
	}

	slices.Sort(got)

	if want := propertyNames(); !slices.Equal(slices.Compact(got), want) {
		t.Errorf("got %q, want %q", slices.Compact(got), want)
	}
}

func TestBrandWritesEveryRoleButTheOneTheReadmeNames(t *testing.T) {
	t.Parallel()

	named := regexp.MustCompile("but for `(" + property + ")`").FindStringSubmatch(readReadme(t))
	if named == nil {
		t.Fatal("README.md names no role that Brand leaves out")
	}

	block := regexp.MustCompile(`(?s)print-color-adjust: exact;\n.*?\}`).FindString(readSheet(t))
	written := regexp.MustCompile(property).FindAllString(block, -1)
	slices.Sort(written)

	want := slices.DeleteFunc(propertyNames(), func(name string) bool {
		return name == named[1]
	})
	if !slices.Equal(written, want) {
		t.Errorf("Brand writes %q, want %q", written, want)
	}
}

func TestSheetOrdersItsLayersAndPrefersLight(t *testing.T) {
	t.Parallel()

	for _, line := range []string{
		"\n@layer armorer.theme, armorer.context;\n",
		"\n  :root {\n    color-scheme: only light dark;\n",
	} {
		if strings.Count(readSheet(t), line) != 1 {
			t.Errorf("not once: %q", line)
		}
	}
}

func propertyName(path string) string {
	return "--" + strings.ReplaceAll(roleName(dtcg.Token{Path: path}), ".", "-")
}

func propertyNames() []string {
	roles := signedRoles()
	names := make([]string, 0, len(roles))

	for path := range roles {
		names = append(names, propertyName(path))
	}

	slices.Sort(names)

	return names
}

func readSheet(t *testing.T) string {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS("."), "generated/armorer.css")
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func readReadme(t *testing.T) string {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS(".."), "README.md")
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func readmeLayers(t *testing.T) string {
	t.Helper()

	order := regexp.MustCompile("`(@layer [^`]*\\bapp\\b[^`]*;)`").FindStringSubmatch(readReadme(t))
	if order == nil {
		t.Fatal("README.md orders no layer named app")
	}

	return order[1]
}

func readmeRules(t *testing.T) string {
	t.Helper()

	blocks := regexp.MustCompile("(?s)```css\n(.*?)```").FindAllStringSubmatch(readReadme(t), -1)

	rules := make([]string, 0, len(blocks))
	for _, block := range blocks {
		rules = append(rules, block[1])
	}

	return strings.Join(rules, "\n")
}

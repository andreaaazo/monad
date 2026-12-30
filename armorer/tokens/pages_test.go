// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names of the documents are the specification.
package tokens

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const webPage = "docs/web.md"

func readGuide(t *testing.T) string {
	t.Helper()

	return readReadme(t) + readWebPage(t)
}

func readPage(t *testing.T, name string) string {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS(".."), name)
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func readReadme(t *testing.T) string {
	t.Helper()

	return readPage(t, "README.md")
}

func readWebPage(t *testing.T) string {
	t.Helper()

	return readPage(t, webPage)
}

func attributesIn(text, form string) []string {
	found := regexp.MustCompile(form).FindAllStringSubmatch(text, -1)

	names := make([]string, 0, len(found))
	for _, name := range found {
		names = append(names, name[1])
	}

	slices.Sort(names)

	return slices.Compact(names)
}

func changelog(t *testing.T) string {
	t.Helper()

	content, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func itemOf(t *testing.T, content, start string) string {
	t.Helper()

	_, rest, isThere := strings.Cut(content, "\n- "+start)
	if !isThere {
		t.Fatalf("no item starts with %q", start)
	}

	return strings.Join(strings.Fields(regexp.MustCompile(`\n(- |\n)`).Split(rest, 2)[0]), " ")
}

func numbersTold(t *testing.T, words, form string) []float64 {
	t.Helper()

	told := regexp.MustCompile(form).FindStringSubmatch(words)
	if len(told) == 0 {
		t.Fatalf("no %q in %q", form, words)
	}

	numbers := make([]float64, 0, len(told))

	for _, text := range told[1:] {
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			t.Fatal(err)
		}

		numbers = append(numbers, number)
	}

	return numbers
}

func namesInOrder(words string) []string {
	found := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(words, -1)
	names := make([]string, 0, len(found))

	for _, name := range found {
		names = append(names, name[1])
	}

	return names
}

func namesInQuotes(words string) []string {
	return slices.Sorted(slices.Values(namesInOrder(words)))
}

func rowsOf(t *testing.T, name, heading string) [][]string {
	t.Helper()

	_, section, isThere := strings.Cut(readPage(t, name), "\n"+heading+"\n")
	if !isThere {
		t.Fatalf("%s has no %q", name, heading)
	}

	lines := regexp.MustCompile(`(?m)^\| (.*) \|$`).
		FindAllStringSubmatch(strings.SplitN(section, "\n## ", 2)[0], -1)
	rows := make([][]string, 0, len(lines))

	for _, line := range lines {
		rows = append(rows, strings.Split(line[1], " | "))
	}

	if len(rows) < 3 {
		t.Fatalf("%s has no table under %q", name, heading)
	}

	return rows[2:]
}

func tokensThatSay(t *testing.T, form string) []string {
	t.Helper()

	said, paths := regexp.MustCompile(form), make([]string, 0)

	for _, token := range resolve(t, view{"light", "evidence", "wide", "full"}.input()) {
		if said.MatchString(token.Description) {
			paths = append(paths, token.Path)
		}
	}

	slices.Sort(paths)

	return paths
}

func webPageSection(t *testing.T, heading string) string {
	t.Helper()

	return pageSection(t, webPage, heading)
}

func pageSection(t *testing.T, name, heading string) string {
	t.Helper()

	_, section, isThere := strings.Cut(inOneSpelling(readPage(t, name)), "\n"+heading+"\n")
	if !isThere {
		t.Fatalf("%s has no %q", name, heading)
	}

	return strings.Join(strings.Fields(strings.SplitN(section, "\n#", 2)[0]), " ")
}

func inOneSpelling(text string) string {
	return regexp.MustCompile(`([Cc]olo)u?r`).ReplaceAllString(text, "${1}r")
}

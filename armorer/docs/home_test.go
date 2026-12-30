// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"encoding/json/v2"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	copied = 7
	index  = "../README.md"
	notice = "Nothing checks these rules on your work."
)

func TestADescriptionSpeaksOfItsOwnToken(t *testing.T) {
	t.Parallel()

	paths, joins := pathsOf(t), make([]string, 0)

	for name, text := range descriptions(t) {
		if len(tokensIn(text, paths)) > 1 {
			joins = append(joins, name)
		}
	}

	slices.Sort(joins)

	want := []string{
		"color.action.destructive.pressed",
		"color.action.primary.pressed",
		"type.label",
		"type.name",
	}
	if !slices.Equal(joins, want) {
		t.Errorf("the descriptions of %q name two other tokens or more, want %q: "+
			"a rule that joins them stands in a page", joins, want)
	}
}

func TestAPageOnASubjectJoinsTokens(t *testing.T) {
	t.Parallel()

	paths := pathsOf(t)

	for _, name := range []string{colorPage, resultsPage} {
		for _, said := range parts(pages(t)[name]) {
			if named := tokensIn(said, paths); len(named) == 1 {
				t.Errorf("%s says of %s alone what its description is there for: %s",
					name, named, said)
			}
		}
	}
}

func TestARuleStandsInOnePlace(t *testing.T) {
	t.Parallel()

	homes, said := make(map[string]string), descriptions(t)
	for _, name := range slices.Sorted(maps.Keys(said)) {
		settle(homes, name, said[name])
	}

	all := pages(t)
	delete(all, listName)
	names := append(slices.Sorted(maps.Keys(all)), index)
	all[index] = read(t, index)

	for _, name := range names {
		again, words := make([]string, 0), make([]string, 0)

		for _, part := range parts(all[name]) {
			for home, run := range repeated(homes, part) {
				again, words = append(again, home), append(words, home+": "+run)
			}

			settle(homes, name, part)
		}

		slices.Sort(again)
		slices.Sort(words)

		if want := waits()[name]; !slices.Equal(again, want) {
			t.Errorf("%s says again what stands in %q, want %q:\n%s",
				name, again, want, strings.Join(words, "\n"))
		}
	}
}

func descriptions(t *testing.T) map[string]string {
	t.Helper()

	found := make(map[string]string)

	files := []string{"../results/result.schema.json"}

	err := filepath.WalkDir(decisions, func(name string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(name, ".tokens.json") && !strings.Contains(name, "generated") {
			files = append(files, name)
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range files {
		var held any

		parse(t, read(t, name), &held)
		gather(held, "", found)
	}

	return found
}

func gather(held any, name string, found map[string]string) {
	members, isObject := held.(map[string]any)
	if !isObject {
		return
	}

	for key, one := range members {
		text, isText := one.(string)
		if isText && strings.TrimPrefix(key, "$") == "description" {
			found[strings.TrimPrefix(name, ".")] += text + "\n"
		}

		gather(one, name+"."+key, found)
	}
}

func parse(t *testing.T, content string, held any) {
	t.Helper()

	err := json.Unmarshal([]byte(content), held)
	if err != nil {
		t.Fatal(err)
	}
}

func parts(page string) []string {
	page = regexp.MustCompile("(?s)```.*?```|<!--.*?-->").ReplaceAllString(page, "")
	page = strings.ReplaceAll(page, notice, "")
	split := regexp.MustCompile(`\n\s*\n|\n\s*(?:- |\d+\. )`).Split(page, -1)

	return slices.DeleteFunc(split, func(part string) bool {
		return strings.TrimSpace(part) == "" || strings.HasPrefix(strings.TrimSpace(part), "#")
	})
}

// Repeated gives each place whose words a part of a page says again, with the first of them.
func repeated(homes map[string]string, part string) map[string]string {
	found := make(map[string]string)

	for _, run := range runs(part) {
		if home := homes[run]; home != "" && found[home] == "" {
			found[home] = run
		}
	}

	return found
}

// Runs gives each run of seven words that no name between backticks and no link parts.
func runs(text string) []string {
	found := make([]string, 0, len(text))

	for _, said := range code().Split(link().ReplaceAllString(text, "``"), -1) {
		words := regexp.MustCompile(`[a-z0-9]+`).FindAllString(strings.ToLower(said), -1)
		for last := copied; last <= len(words); last++ {
			found = append(found, strings.Join(words[last-copied:last], " "))
		}
	}

	return found
}

func settle(homes map[string]string, name, text string) {
	for _, run := range runs(text) {
		if homes[run] == "" {
			homes[run] = name
		}
	}
}

func tokensIn(text string, paths map[string]bool) []string {
	named := regexp.MustCompile(`[a-z]+(?:\.[a-z0-9-]+)+`).FindAllString(text, -1)
	named = slices.DeleteFunc(named, func(name string) bool { return !paths[name] })
	slices.Sort(named)

	return slices.Compact(named)
}

// Waits is what each page still says in the words of another place, once for each part of the page.
func waits() map[string][]string {
	return map[string][]string{
		colorPage: {"color.action.primary.$root", structure},
		"web.md": {
			"edge",
			"edge.current",
			"edge.disabled",
			"edge.gap",
			"mark.choice",
			"page.measure",
			"program.md",
			"program.md",
			"space.read-row",
			"target.least",
			"web.md",
			"web.md",
			"window.stack",
		},
		index: {
			index,
			colorPage,
			"definitions.answers",
			"definitions.conditions.items.properties.long",
			"definitions.denies",
			"definitions.denies",
			"definitions.digits",
			"definitions.line",
			"definitions.measure",
			"definitions.pairs",
			"definitions.phrase",
			"definitions.phrase",
			"definitions.series.properties.runs",
			"definitions.things",
			"definitions.trend",
			"definitions.trend.properties.source",
			"definitions.unit",
			"definitions.unit",
			"definitions.words",
			"definitions.words",
			"edge",
			"motion.line",
			"motion.line.clearance",
			"page",
			"program.md",
			"program.md",
			"program.md",
			"space",
			"target.least",
			"web.md",
			"web.md",
		},
	}
}

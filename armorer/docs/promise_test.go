// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestAVersionNamesOnEachSideWhatIsDecided(t *testing.T) {
	t.Parallel()

	kept := []string{
		"$extensions", "$extensions", ".type-proof", "armorer", paperLayer,
		"color.surface.page", "color.text.display", "color.text.primary", "container-type",
		"context", "data-context", "data-theme", "figures", "fonts/fonts.css",
		"fonts/fonts.css", "ink", "ligatures", "medium", "motion", "primitive.*",
		"results/result.schema.json", "theme", "tokens/armorer.resolver.json",
		"tokens/armorer.views.schema.json", "tokens/extensions.schema.json",
		"tokens/generated/armorer.css", "tokens/generated/armorer.views.json", "trim", "wrap",
	}
	if got := quoted(promised(t), "[^`]+"); !slices.Equal(got, kept) {
		t.Errorf("README.md promises %q, want %q", got, kept)
	}

	rest := []string{
		"armorer.context", "armorer.theme", "cmd/", "docs/", "internal/", "primitive.*",
		"results/generated/", "results/monados.json", "tokens/constraints.json",
		"tokens/contrast.json", "tokens/rules/",
	}
	if got := quoted(free(t), "[^`]+"); !slices.Equal(got, rest) {
		t.Errorf("README.md leaves out %q, want %q", got, rest)
	}
}

func TestAVersionSpeaksOfWhatIsThere(t *testing.T) {
	t.Parallel()

	for _, name := range quoted(promised(t)+free(t), "[^`]+/[^`]*") {
		held, err := os.Stat(filepath.Join("..", name))
		if err != nil || held.IsDir() != strings.HasSuffix(name, "/") {
			t.Errorf("README.md speaks of %s, which is not there: %v", name, err)
		}
	}
}

func TestAVersionPromisesOrFreesEachLayer(t *testing.T) {
	t.Parallel()

	sheet, page := read(t, sheetName), read(t, "web.md")
	inSheet := regexp.MustCompile(`armorer\.[a-z]+`).
		FindAllString(regexp.MustCompile(`(?m)^@layer .*$`).FindString(sheet), -1)

	slices.Sort(inSheet)

	if got := quoted(free(t), `armorer\.[a-z]+`); !slices.Equal(got, inSheet) {
		t.Errorf("README.md leaves out the layers %q, the sheet has %q", got, inSheet)
	}

	inPage := regexp.MustCompile(`(?m)^@layer (armorer\.[a-z]+) \{`).FindAllStringSubmatch(page, -1)

	want := make([]string, 0, 1+len(inPage))
	want = append(want, "armorer")

	for _, name := range inPage {
		want = append(want, name[1])
	}

	if got := quoted(promised(t), `armorer(?:\.[a-z]+)?`); !slices.Equal(got, want) {
		t.Errorf("README.md promises the layers %q, want %q", got, want)
	}
}

func TestAVersionPromisesEachAttributeOfTheSheet(t *testing.T) {
	t.Parallel()

	want := make([]string, 0)
	for _, name := range regexp.MustCompile(`\[(data-[a-z]+)`).
		FindAllStringSubmatch(read(t, sheetName), -1) {
		want = append(want, name[1])
	}

	slices.Sort(want)

	want = slices.Compact(want)
	if got := quoted(promised(t), `data-[a-z]+`); !slices.Equal(got, want) {
		t.Errorf("README.md promises the attributes %q, the sheet has %q", got, want)
	}
}

func TestAVersionPromisesEachChoiceOfTheTokens(t *testing.T) {
	t.Parallel()

	item := regexp.MustCompile(`(?s)\n- The choices .*?\n- `).FindString(promised(t))
	want := slices.Sorted(maps.Keys(permutations(t)[0].Input))

	if got := quoted(item, `[a-z]+`); !slices.Equal(got, want) {
		t.Errorf("README.md promises the choices %q, the tokens have %q", got, want)
	}
}

func TestAVersionNamesEachMemberThatTheFormatMayTake(t *testing.T) {
	t.Parallel()

	type object struct {
		Properties map[string]any `json:"properties"`
	}

	var (
		views struct {
			Definitions map[string]object `json:"definitions"`
		}
		ours struct {
			Properties map[string]object `json:"properties"`
		}
	)

	parse(t, read(t, "../tokens/armorer.views.schema.json"), &views)
	parse(t, read(t, "../tokens/extensions.schema.json"), &ours)

	want := make([]string, 0)

	for name := range ours.Properties["io.github.andreaaazo.armorer"].Properties {
		if views.Definitions["style"].Properties[name] != nil {
			want = append(want, name)
		}
	}

	slices.Sort(want)

	said := regexp.MustCompile(`that the changelog explains\.\s+So do [^.]+ in the views`).
		FindString(promised(t))
	if got := quoted(said, `[a-z]+`); len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("README.md says that the format may take %q, a style of ours holds %q", got, want)
	}
}

func TestAVersionNamesAClassThatIsThere(t *testing.T) {
	t.Parallel()

	sheet, names := read(t, sheetName), quoted(promised(t), `\.[a-z-]+`)
	if len(names) == 0 {
		t.Error("README.md promises no class by its name")
	}

	for _, name := range names {
		if !strings.Contains(sheet, "\n  "+name+" {") {
			t.Errorf("README.md promises %s, which the sheet does not have", name)
		}
	}
}

func TestThePagesOfAWebPageAndOfAProgramSendToWhatAVersionPromises(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"program.md", "web.md"} {
		if !strings.Contains(read(t, name), "(../README.md#what-a-version-promises)") {
			t.Errorf("%s does not send to what a version promises", name)
		}
	}
}

func free(t *testing.T) string {
	t.Helper()

	return sidesOfAVersion(t)[1]
}

func promised(t *testing.T) string {
	t.Helper()

	return sidesOfAVersion(t)[0]
}

func quoted(text, form string) []string {
	said := regexp.MustCompile("`("+form+")`").FindAllStringSubmatch(text, -1)

	found := make([]string, 0, len(said))
	for _, name := range said {
		found = append(found, name[1])
	}

	slices.Sort(found)

	return found
}

func sidesOfAVersion(t *testing.T) []string {
	t.Helper()

	section := regexp.MustCompile(`(?s)\n## What a version promises\n.*?\n## `).
		FindString(read(t, index))

	sides := strings.Split(section, "\nEverything else may change in any version: ")
	if len(sides) != 2 {
		t.Fatal("README.md does not part what a version promises from the rest")
	}

	return sides
}

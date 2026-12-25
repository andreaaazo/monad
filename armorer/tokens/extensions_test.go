// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // The names of the members are the specification.
package tokens

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const extensionsName = "io.github.andreaaazo.armorer"

func TestExtensionsSchemaTakesEachToken(t *testing.T) {
	t.Parallel()

	for _, name := range namedFiles(t) {
		for _, object := range objectsOf(readFile(t, name)) {
			held, isHeld := object["$extensions"]
			if !isHeld {
				continue
			}

			err := extensionsOfTokens().validate(t, held)
			if err != nil {
				t.Errorf("%s holds %v: %v", name, held, err)
			}
		}
	}
}

func TestExtensionsSchemaTakesItsEdges(t *testing.T) {
	t.Parallel()

	for _, held := range []members{
		{"media": []any{"wide"}},
		{"media": []any{"slide", "cover"}},
		{"media": []any{"wide", "narrow", "sheet"}},
		{"ink": "color.text.primary"},
		{"ink": "color.data.series.4"},
		{"figures": "proportional"},
		{"figures": "tabular"},
		{"ligatures": "none"},
		{"trim": "cap alphabetic"},
		{"wrap": "balance"},
	} {
		err := extensionsOfTokens().validate(t, members{extensionsName: held})
		if err != nil {
			t.Errorf("%v is refused: %v", held, err)
		}
	}
}

func TestExtensionsSchemaRefusesEachFault(t *testing.T) {
	t.Parallel()

	media := members{"media": []any{"wide"}}
	for name, value := range map[string]any{
		"a text":         "wide",
		"nothing":        members{},
		"another key":    members{"io.github.andreaaazo.armor": media},
		"a key more":     members{extensionsName: media, "com.example": media},
		"a part as text": members{extensionsName: "wide"},
		"an empty part":  members{extensionsName: members{}},
	} {
		if extensionsOfTokens().validate(t, value) == nil {
			t.Errorf("the schema takes %s", name)
		}
	}

	for _, held := range []members{
		{"medium": []any{"wide"}},
		{"media": "wide"},
		{"media": make([]any, 0)},
		{"media": []any{"wide", "wide"}},
		{"media": []any{"wide", "narow"}},
		{"media": []any{"wide", 1}},
		{"wordSpacing": -0.1},
		{"ink": 1},
		{"ink": "{color.text.primary}"},
		{"ink": "text.primary"},
		{"ink": "color"},
		{"ink": "color.text."},
		{"ink": "color.text.Primary"},
		{"ink": "color.text.primary 1"},
		{"ink": "the color.text.primary"},
		{"figures": "oldstyle"},
		{"ligatures": "common"},
		{"trim": "cap"},
		{"wrap": "pretty"},
	} {
		if extensionsOfTokens().validate(t, members{extensionsName: held}) == nil {
			t.Errorf("the schema takes %v", held)
		}
	}
}

func TestExtensionsSchemaDescribesEveryMember(t *testing.T) {
	t.Parallel()

	key := "/" + extensionsName

	extensionsOfTokens().describes(t, []string{
		"", key, key + "/figures", key + "/ink", key + "/ligatures", key + "/media",
		key + "/media/*", key + "/trim", key + "/wrap",
	})
}

func TestExtensionsSchemaNamesTheMediaOfTheDocument(t *testing.T) {
	t.Parallel()

	own := extensionsOfTokens().readSchema(t).Properties[extensionsName]
	want := make([]any, 0)

	for _, modifier := range load(t).Modifiers() {
		if modifier.Name == "medium" {
			for _, medium := range modifier.Contexts {
				want = append(want, medium)
			}
		}
	}

	if got := own.Properties["media"].Items.Enum; !slices.Equal(got, want) {
		t.Errorf("the schema names the media %v, the document %v", got, want)
	}
}

func TestChangelogNamesEachMemberOfTheExtensions(t *testing.T) {
	t.Parallel()

	own := extensionsOfTokens().readSchema(t).Properties[extensionsName]
	want := slices.Sorted(maps.Keys(own.Properties))

	words := itemOf(t, changelog(t), "The member")
	got := regexp.MustCompile("`[a-z]+`").FindAllString(words, -1)
	slices.Sort(got)

	if strings.Join(got, " ") != "`"+strings.Join(want, "` `")+"`" {
		t.Errorf("CHANGELOG.md names the members %s, the schema %q", got, want)
	}
}

func extensionsOfTokens() decision {
	return decision{schema: "extensions.schema.json"}
}

// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package dtcg

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

const (
	themeLast = `{"$ref": "#/modifiers/brand"}, {"$ref": "#/modifiers/theme"}`
	brandLast = `{"$ref": "#/modifiers/theme"}, {"$ref": "#/modifiers/brand"}`
)

func TestResolveMergesGroupsOfTwoFiles(t *testing.T) {
	t.Parallel()

	files := twoFiles(
		`{"grays":{"$type":"color","two":{"$value":`+oklch(`0.2,0,0`)+`}}}`,
		`{"grays":{"one":`+gray("0.1")+`},"role":`+alias("grays.two")+`}`,
	)

	checkTokens(t, files, nil, []Token{
		grayToken("grays.one", 0.1),
		grayToken("grays.two", 0.2),
		{Path: "role", Alias: "grays.two", Value: Color{Lightness: 0.2}},
	})
}

func TestLoadRefusesTokenThatTwoFilesOfTheSetsDeclare(t *testing.T) {
	t.Parallel()

	files := twoFiles(`{"grays":{"one":`+gray("0.1")+`}}`, `{"grays":{"one":`+gray("0.1")+`}}`)

	_, err := loadFrom(files.open(), documentName)

	checkRefusal(t, err, &Error{
		Kind: Unsupported, File: "second.json", Path: "grays.one", Detail: "token of two set files",
	})
}

func TestLoadRefusesTypeThatOnlyAnotherFileDeclares(t *testing.T) {
	t.Parallel()

	files := twoFiles(
		`{"grays":{"$type":"color"}}`,
		`{"grays":{"one":{"$value":`+oklch(`0.1,0,0`)+`}}}`,
	)

	_, err := loadFrom(files.open(), documentName)

	checkRefusal(t, err, &Error{Kind: MissingType, File: "second.json", Path: "grays.one"})
}

func TestResolveReplacesWholeTokenInContext(t *testing.T) {
	t.Parallel()

	files := themed(
		`{"red":`+described("Of the base", "0.2")+`,"role":`+alias("red")+`}`,
		`{"red":`+gray("0.8")+`,"role":`+described("Of the dark", "0.7")+`}`,
	)

	checkTokens(t, files, Input{"theme": "light"}, []Token{
		{Path: "red", Description: "Of the base", Value: Color{Lightness: 0.2}},
		{Path: "role", Alias: "red", Value: Color{Lightness: 0.2}},
	})
	checkTokens(t, files, Input{"theme": "dark"}, []Token{
		grayToken("red", 0.8),
		{Path: "role", Description: "Of the dark", Value: Color{Lightness: 0.7}},
	})
}

func TestResolveFollowsAliasesAfterTheMerge(t *testing.T) {
	t.Parallel()

	files := themed(
		`{"a":`+gray("0.2")+`,"r":`+alias("a")+`,"z":`+alias("r")+`}`,
		`{"a":`+gray("0.8")+`}`,
	)

	checkTokens(t, files, Input{"theme": "dark"}, []Token{
		grayToken("a", 0.8),
		{Path: "r", Alias: "a", Value: Color{Lightness: 0.8}},
		{Path: "z", Alias: "r", Value: Color{Lightness: 0.8}},
	})
}

func TestResolveLaysLastFileOfContextOnTop(t *testing.T) {
	t.Parallel()

	files := themed(`{"red":`+gray("0.1")+`}`, `{"red":`+gray("0.2")+`}`)
	files[documentName] = `{
		"version": "2025.10",
		"sets": {"base": {"sources": [{"$ref": "base.json"}]}},
		"modifiers": {"theme": {"contexts": {
			"dark": [{"$ref": "dark.json"}],
			"darker": [{"$ref": "dark.json"}, {"$ref": "darker.json"}]
		}}},
		"resolutionOrder": [{"$ref": "#/sets/base"}, {"$ref": "#/modifiers/theme"}]
	}`
	files["darker.json"] = `{"red":` + gray("0.3") + `}`

	checkTokens(t, files, Input{"theme": "dark"}, []Token{grayToken("red", 0.2)})
	checkTokens(t, files, Input{"theme": "darker"}, []Token{grayToken("red", 0.3)})
}

func TestResolveRefusesTokenThatIsAlsoGroup(t *testing.T) {
	t.Parallel()

	token := `{"red":` + gray("0.2") + `}`
	group := `{"red":{"one":` + gray("0.8") + `}}`

	for _, testCase := range []struct {
		name string
		base string
		dark string
		want Error
	}{
		{
			name: "group over token", base: token, dark: group,
			want: Error{Kind: TokenAndGroup, File: "base.json", Path: "red", Detail: "dark.json"},
		},
		{
			name: "token over group", base: group, dark: token,
			want: Error{Kind: TokenAndGroup, File: "dark.json", Path: "red", Detail: "base.json"},
		},
		{
			name: "empty group over token", base: token, dark: `{"red":{}}`,
			want: Error{Kind: TokenAndGroup, File: "base.json", Path: "red", Detail: "dark.json"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := themed(testCase.base, testCase.dark)
			checkResolveRefusal(t, files, Input{"theme": "dark"}, &testCase.want)

			document, err := loadFrom(files.open(), documentName)
			if err != nil {
				t.Fatalf("load the document: %v", err)
			}

			_, err = document.Resolve(Input{"theme": "light"})
			if err != nil {
				t.Errorf("resolve the combination with no conflict: %v", err)
			}
		})
	}
}

func TestResolveRefusesAliasWithNoTarget(t *testing.T) {
	t.Parallel()

	files := twoFiles(
		`{"role":`+alias("grays.nine")+`,"through":`+alias("role")+`}`,
		`{"grays":{"one":`+gray("0.1")+`}}`,
	)
	checkResolveRefusal(t, files, nil, &Error{
		Kind: MissingTarget, File: "first.json", Path: "role", Detail: "grays.nine",
	})

	files["first.json"] = `{"after":` + alias("role") + `,"role":` + alias("grays") + `}`
	checkResolveRefusal(t, files, nil, &Error{
		Kind: MissingTarget, File: "first.json", Path: "role", Detail: "grays",
	})

	files["first.json"] = `{"role":` + alias(" grays.one ") + `}`
	checkResolveRefusal(t, files, nil, &Error{
		Kind: MissingTarget, File: "first.json", Path: "role", Detail: " grays.one ",
	})

	files = twoFiles(`{"role":`+alias("through")+`}`, `{"through":`+alias("absent")+`}`)
	checkResolveRefusal(t, files, nil, &Error{
		Kind: MissingTarget, File: "second.json", Path: "through", Detail: "absent",
	})
}

func TestResolveGivesAnOldNameTheValueOfTheNewOne(t *testing.T) {
	t.Parallel()

	const words = "Use {new}."

	files := themed(
		`{"new":{"$root":`+gray("0.2")+`},"old":{"$value":"{new.$root}","$deprecated":"`+
			words+`"}}`,
		`{"new":{"$root":`+gray("0.8")+`}}`,
	)

	for theme, lightness := range map[string]float64{"light": 0.2, "dark": 0.8} {
		checkTokens(t, files, Input{"theme": theme}, []Token{
			grayToken("new.$root", lightness),
			{
				Path: "old", Alias: "new.$root", Deprecated: words,
				Value: Color{Lightness: lightness},
			},
		})
	}
}

func TestResolveRefusesAnAliasOfAnOldName(t *testing.T) {
	t.Parallel()

	for _, leaning := range []string{
		alias("old"), `{"$value":"{old}","$deprecated":"Use {old}."}`,
	} {
		files := oneFile(`{"new":` + gray("0.1") +
			`,"old":{"$value":"{new}","$deprecated":"Use {new}."},"role":` + leaning + `}`)
		checkResolveRefusal(t, files, nil, &Error{
			Kind: Unsupported, File: "base.json", Path: "role",
			Detail: "an alias of the old name old",
		})
	}

	files := oneFile(
		"{" + timeTokens() + `,"old":{"$value":"{curve}","$deprecated":"Use {curve}."},` +
			transitionNaming("timingFunction", "old") + "}",
	)
	checkResolveRefusal(t, files, nil, &Error{
		Kind: Unsupported, File: "base.json", Path: "change.timingFunction",
		Detail: "an alias of the old name old",
	})
}

func TestResolveRefusesCycle(t *testing.T) {
	t.Parallel()

	files := twoFiles(
		`{"a":`+alias("b")+`,"b":`+alias("c")+`}`,
		`{"c":`+alias("b")+`}`,
	)

	checkResolveRefusal(t, files, nil, &Error{
		Kind: Cycle, File: "first.json", Path: "b", Detail: "b -> c -> b",
	})

	files = twoFiles(`{"a":`+alias("b")+`}`, `{"b":`+alias("a")+`}`)
	checkResolveRefusal(t, files, nil, &Error{
		Kind: Cycle, File: "first.json", Path: "a", Detail: "a -> b -> a",
	})

	files = twoFiles(`{"a":`+alias("b")+`}`, `{"b":`+alias("c")+`,"c":`+alias("b")+`}`)
	checkResolveRefusal(t, files, nil, &Error{
		Kind: Cycle, File: "second.json", Path: "b", Detail: "b -> c -> b",
	})
}

func TestChooseSharesNothingBetweenTwoInputs(t *testing.T) {
	t.Parallel()

	document, err := loadFrom(twoModifiers(themeLast).open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	document.sets = slices.Grow(document.sets, len(document.modifiers))

	plain, err := document.choose(Input{"brand": "plain", "theme": "dark"})
	if err != nil {
		t.Fatalf("choose plain and dark: %v", err)
	}

	want := slices.Clone(plain)

	_, err = document.choose(Input{"brand": "loud", "theme": "light"})
	if err != nil {
		t.Fatalf("choose loud and light: %v", err)
	}

	if !slices.Equal(plain, want) {
		t.Error("the files of the first input changed once a second one was chosen")
	}
}

func TestResolveChecksInput(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name  string
		input Input
		want  Error
	}{
		{
			name: "unknown modifier", input: Input{"brand": "loud", "Theme": "dark"},
			want: Error{Kind: UnknownInput, Path: "Theme"},
		},
		{
			name: "unknown context", input: Input{"brand": "loud", "theme": "Dark"},
			want: Error{Kind: UnknownContext, Path: "theme", Detail: "Dark"},
		},
		{
			name: "empty context", input: Input{"brand": "loud", "theme": ""},
			want: Error{Kind: UnknownContext, Path: "theme"},
		},
		{
			name: "no context and no default", input: Input{"theme": "dark"},
			want: Error{Kind: MissingInput, Path: "brand"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			want := testCase.want
			want.File = documentName
			checkResolveRefusal(t, twoModifiers(themeLast), testCase.input, &want)
		})
	}
}

func TestResolveTakesDeclaredDefault(t *testing.T) {
	t.Parallel()

	files := twoModifiers(themeLast)

	checkTokens(t, files, Input{"brand": "loud"}, []Token{grayToken("red", 0.3)})
	checkTokens(t, files, Input{"brand": "loud", "theme": "dark"}, []Token{grayToken("red", 0.1)})
}

func TestResolveAppliesModifiersInOrder(t *testing.T) {
	t.Parallel()

	input := Input{"brand": "loud", "theme": "light"}

	checkTokens(t, twoModifiers(themeLast), input, []Token{grayToken("red", 0.9)})
	checkTokens(t, twoModifiers(brandLast), input, []Token{grayToken("red", 0.6)})
}

func TestResolveGivesTheSameTokensTwice(t *testing.T) {
	t.Parallel()

	document, err := loadFrom(twoModifiers(themeLast).open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	themes := []string{"dark", "light", "dark"}
	lightnesses := make([]float64, 0, len(themes))

	for _, theme := range themes {
		tokens, resolveErr := document.Resolve(Input{"brand": "plain", "theme": theme})
		if resolveErr != nil {
			t.Fatalf("resolve %s: %v", theme, resolveErr)
		}

		lightnesses = append(lightnesses, lightnessOf(t, tokens[0].Value))
		tokens[0] = Token{}
	}

	if want := []float64{0.1, 0.9, 0.1}; !slices.Equal(lightnesses, want) {
		t.Errorf("got %v, want %v", lightnesses, want)
	}
}

func TestModifiersFollowTheOrderAndHoldTheirOwnContexts(t *testing.T) {
	t.Parallel()

	document, err := loadFrom(twoModifiers(brandLast).open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	document.Modifiers()[0].Contexts[0] = "changed"

	want := []Modifier{
		{Name: "theme", Default: "dim", Contexts: []string{"dark", "dim", "light"}},
		{Name: "brand", Contexts: []string{"loud", "plain"}},
	}

	got := document.Modifiers()
	if !slices.EqualFunc(got, want, func(left, right Modifier) bool {
		return left.Name == right.Name && left.Default == right.Default &&
			slices.Equal(left.Contexts, right.Contexts)
	}) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadFollowsLinkInsideTheFolder(t *testing.T) {
	t.Parallel()

	files := oneFile("")
	delete(files, "base.json")
	files["real.json"] = `{"red":` + gray("0.4") + `}`
	dir := writeFolder(t, files)

	err := os.Symlink("real.json", filepath.Join(dir, "base.json"))
	if err != nil {
		t.Fatalf("link the token file: %v", err)
	}

	document, err := Load(dir, documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	tokens, err := document.Resolve(nil)
	if err != nil {
		t.Fatalf("resolve the tokens: %v", err)
	}

	if want := []Token{grayToken("red", 0.4)}; !reflect.DeepEqual(tokens, want) {
		t.Errorf("got %+v, want %+v", tokens, want)
	}
}

func TestLoadRefusesLinkOutOfTheFolder(t *testing.T) {
	t.Parallel()

	files := oneFile("")
	delete(files, "base.json")
	dir := writeFolder(t, files)
	outside := writeFolder(t, folder{"outside.json": `{"red":` + gray("0.4") + `}`})
	link := filepath.Join(dir, "base.json")

	target, err := filepath.Rel(dir, filepath.Join(outside, "outside.json"))
	if err != nil {
		t.Fatalf("find the way to the outside file: %v", err)
	}

	err = os.Symlink(target, link)
	if err != nil {
		t.Fatalf("link the token file: %v", err)
	}

	//nolint:gosec // The link belongs to the folder of this test.
	_, err = os.ReadFile(link)
	if err != nil {
		t.Fatalf("read through the link with no guard: %v", err)
	}

	_, err = Load(dir, documentName)
	checkRefusal(t, err, &Error{Kind: Read, File: "base.json"})
}

func TestLoadRefusesAbsentFolder(t *testing.T) {
	t.Parallel()

	_, err := Load(filepath.Join(t.TempDir(), "absent"), documentName)
	checkRefusal(t, err, &Error{Kind: Read, File: documentName})
}

func alias(target string) string {
	return `{"$type":"color","$value":"{` + target + `}"}`
}

func described(description, lightness string) string {
	return `{"$type":"color","$description":"` + description + `","$value":` +
		oklch(lightness+`,0,0`) + `}`
}

func grayToken(path string, lightness float64) Token {
	return Token{Path: path, Value: Color{Lightness: lightness}}
}

func lightnessOf(t *testing.T, value Value) float64 {
	t.Helper()

	color, isColor := value.(Color)
	if !isColor {
		t.Fatalf("got %+v, want a color", value)
	}

	return color.Lightness
}

func twoFiles(first, second string) folder {
	return folder{
		documentName: `{
			"version": "2025.10",
			"sets": {
				"first": {"sources": [{"$ref": "first.json"}]},
				"second": {"sources": [{"$ref": "second.json"}]}
			},
			"resolutionOrder": [{"$ref": "#/sets/first"}, {"$ref": "#/sets/second"}]
		}`,
		"first.json":  first,
		"second.json": second,
	}
}

func twoModifiers(order string) folder {
	return folder{
		documentName: `{
			"version": "2025.10",
			"sets": {"base": {"sources": [{"$ref": "base.json"}]}},
			"modifiers": {
				"theme": {
					"contexts": {
						"light": [{"$ref": "light.json"}],
						"dark": [{"$ref": "dark.json"}],
						"dim": [{"$ref": "dim.json"}]
					},
					"default": "dim"
				},
				"brand": {"contexts": {"plain": [], "loud": [{"$ref": "loud.json"}]}}
			},
			"resolutionOrder": [{"$ref": "#/sets/base"}, ` + order + `]
		}`,
		"base.json":  `{"red":` + gray("0") + `}`,
		"light.json": `{"red":` + gray("0.9") + `}`,
		"dark.json":  `{"red":` + gray("0.1") + `}`,
		"dim.json":   `{"red":` + gray("0.3") + `}`,
		"loud.json":  `{"red":` + gray("0.6") + `}`,
	}
}

func writeFolder(t *testing.T, files folder) string {
	t.Helper()

	dir := t.TempDir()
	for name, content := range files {
		err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)
		if err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	return dir
}

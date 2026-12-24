// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of fixtures are the specification.
package dtcg

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	familyValue = `["Literata","Georgia","serif"]`
	weightValue = `400`
	sizeValue   = `{"value":1.125,"unit":"rem"}`
	spaceValue  = `{"value":-0.5,"unit":"px"}`
	lineValue   = `1.5`
)

func TestResolveReadsEachType(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		want  Value
		name  string
		kind  string
		value string
	}{
		{
			name: "size", kind: "dimension", value: sizeValue,
			want: Dimension{Value: 1.125, Unit: Rem},
		},
		{
			name: "negative size", kind: "dimension", value: spaceValue,
			want: Dimension{Value: -0.5, Unit: Pixel},
		},
		{
			name: "fonts", kind: "fontFamily", value: familyValue,
			want: FontFamily{"Literata", "Georgia", "serif"},
		},
		{
			name: "fonts with one brace", kind: "fontFamily", value: `["{Inter","Inter}"]`,
			want: FontFamily{"{Inter", "Inter}"},
		},
		{name: "one font", kind: "fontFamily", value: `["Inter"]`, want: FontFamily{"Inter"}},
		{name: "least weight", kind: "fontWeight", value: `1`, want: FontWeight(1)},
		{name: "most weight", kind: "fontWeight", value: `1000`, want: FontWeight(1000)},
		{name: "part of a weight", kind: "fontWeight", value: `450.5`, want: FontWeight(450.5)},
		{name: "line", kind: "strokeStyle", value: `"dashed"`, want: Dashed},
		{name: "style", kind: "typography", value: styleWith(nil), want: wholeStyle()},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			content := `{"one":` + tokenOf(testCase.kind, testCase.value) + `}`
			checkTokens(t, oneFile(content), nil, []Token{{Path: "one", Value: testCase.want}})
		})
	}
}

func TestResolveGivesTheLineThatAnotherNames(t *testing.T) {
	t.Parallel()

	content := `{"button":` + tokenOf("strokeStyle", `"inset"`) + `,"line":` +
		tokenOf("strokeStyle", `"dashed"`) + `,"off":` + tokenOf("strokeStyle", `"{line}"`) +
		`,"table":` + tokenOf("strokeStyle", `"solid"`) + `}`

	checkTokens(t, oneFile(content), nil, []Token{
		{Path: "button", Value: Inset},
		{Path: "line", Value: Dashed},
		{Path: "off", Alias: "line", Value: Dashed},
		{Path: "table", Value: Solid},
	})
}

func TestResolveFillsTheNamedPartsOfAStyle(t *testing.T) {
	t.Parallel()

	content := `{` + partTokens() + `,"text":` + tokenOf("typography", styleWith(map[string]string{
		"fontFamily":    `"{family.first}"`,
		"fontSize":      `"{size}"`,
		"fontWeight":    `"{weight}"`,
		"letterSpacing": `"{space}"`,
	})) + `,"title":` + tokenOf("typography", `"{text}"`) + `}`

	checkTokens(t, oneFile(content), nil, []Token{
		{
			Path:  "family.first",
			Alias: "family.own",
			Value: FontFamily{"Literata", "Georgia", "serif"},
		},
		{Path: "family.own", Value: FontFamily{"Literata", "Georgia", "serif"}},
		{Path: "size", Value: Dimension{Value: 1.125, Unit: Rem}},
		{Path: "space", Value: Dimension{Value: -0.5, Unit: Pixel}},
		{Path: "text", Value: wholeStyle()},
		{Path: "title", Alias: "text", Value: wholeStyle()},
		{Path: "weight", Value: FontWeight(400)},
	})
}

func TestResolveFillsThePartsAfterTheMerge(t *testing.T) {
	t.Parallel()

	style := tokenOf("typography", styleWith(map[string]string{"fontWeight": `"{weight}"`}))
	files := themed(
		`{"text":`+style+`,"weight":`+tokenOf("fontWeight", "400")+`}`,
		`{"weight":`+tokenOf("fontWeight", "600")+`}`,
	)

	bold := wholeStyle()
	bold.FontWeight = 600

	checkTokens(t, files, Input{"theme": "light"}, []Token{
		{Path: "text", Value: wholeStyle()},
		{Path: "weight", Value: FontWeight(400)},
	})
	checkTokens(t, files, Input{"theme": "dark"}, []Token{
		{Path: "text", Value: bold},
		{Path: "weight", Value: FontWeight(600)},
	})
}

func TestLoadRefusesEachValueByItsFault(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(
		dimensionCases(), familyCases(), weightCases(), strokeCases(), styleCases(),
	) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := loadFrom(oneFile(testCase.content).open(), documentName)

			want := testCase.want
			want.File = "base.json"
			checkRefusal(t, err, &want)
		})
	}
}

func TestLoadNamesEachWeightWordOfTheFormat(t *testing.T) {
	t.Parallel()

	for word := range strings.FieldsSeq(`thin hairline extra-light ultra-light light normal
		regular book medium semi-bold demi-bold bold extra-bold ultra-bold black heavy
		extra-black ultra-black`) {
		_, err := loadFrom(oneFile(oneOf("fontWeight", `"`+word+`"`)).open(), documentName)
		checkRefusal(t, err, &Error{
			Kind: Unsupported, File: "base.json", Path: "one", Detail: "fontWeight as a text",
		})
	}
}

func TestResolveGivesValuesOfItsOwn(t *testing.T) {
	t.Parallel()

	const extensions = `{ "b": 1.0, "a": 2 }`

	files := oneFile(`{"family":` + tokenOf("fontFamily", familyValue) + `,"red":` +
		extended("color", oklch(`0.2,0,0`), extensions) + `,"text":` +
		tokenOf("typography", styleWith(nil)) + `}`)

	document, err := loadFrom(files.open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	for range 2 {
		tokens, resolveErr := document.Resolve(nil)
		if resolveErr != nil {
			t.Fatalf("resolve the tokens: %v", resolveErr)
		}

		want := []Token{
			{Path: "family", Value: FontFamily{"Literata", "Georgia", "serif"}},
			{Path: "red", Extensions: []byte(extensions), Value: Color{Lightness: 0.2}},
			{Path: "text", Value: wholeStyle()},
		}
		if !reflect.DeepEqual(tokens, want) {
			t.Fatalf("got %+v, want %+v", tokens, want)
		}

		changeLists(t, tokens)
	}
}

func TestResolveRefusesAnotherType(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		content string
		want    Error
	}{
		{
			name:    "color that names a size",
			content: `"red":` + tokenOf("color", `"{size}"`),
			want:    Error{Kind: TypeMismatch, Path: "red", Detail: "size is a dimension"},
		},
		{
			name:    "color that names a size through a token with no type",
			content: `"one":{"$value":"{size}"},"red":` + tokenOf("color", `"{one}"`),
			want:    Error{Kind: TypeMismatch, Path: "red", Detail: "one is a dimension"},
		},
		{
			name:    "second name of a chain",
			content: `"a":{"$value":"{red}"},"red":` + tokenOf("color", `"{size}"`),
			want:    Error{Kind: TypeMismatch, Path: "red", Detail: "size is a dimension"},
		},
		{
			name:    "type of the group",
			content: `"reds":{"$type":"color","one":{"$value":"{size}"}}`,
			want:    Error{Kind: TypeMismatch, Path: "reds.one", Detail: "size is a dimension"},
		},
		{
			name:    "family that is a weight",
			content: styleNaming("fontFamily", "weight"),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontFamily", Detail: "weight is a fontWeight",
			},
		},
		{
			name:    "size that is a weight",
			content: styleNaming("fontSize", "weight"),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontSize", Detail: "weight is a fontWeight",
			},
		},
		{
			name:    "weight that is a size",
			content: styleNaming("fontWeight", "size"),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontWeight", Detail: "size is a dimension",
			},
		},
		{
			name:    "spacing that is a family",
			content: styleNaming("letterSpacing", "family.own"),
			want: Error{
				Kind: TypeMismatch, Path: "text.letterSpacing",
				Detail: "family.own is a fontFamily",
			},
		},
		{
			name:    "line height that is a size",
			content: styleNaming("lineHeight", "size"),
			want: Error{
				Kind: TypeMismatch, Path: "text.lineHeight", Detail: "size is a dimension",
			},
		},
		{
			name:    "part that names a style",
			content: styleNaming("fontSize", "text"),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontSize", Detail: "text is a typography",
			},
		},
		{
			name: "each part that names a style",
			content: `"text":` + tokenOf("typography", styleWith(map[string]string{
				"fontFamily": `"{text}"`, "fontSize": `"{text}"`, "fontWeight": `"{text}"`,
				"letterSpacing": `"{text}"`, "lineHeight": `"{text}"`,
			})),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontFamily", Detail: "text is a typography",
			},
		},
		{
			name:    "line that names a size",
			content: `"line":` + tokenOf("strokeStyle", `"{size}"`),
			want:    Error{Kind: TypeMismatch, Path: "line", Detail: "size is a dimension"},
		},
		{
			name: "size that names a line",
			content: `"line":` + tokenOf("strokeStyle", `"dashed"`) + `,"one":` +
				tokenOf("dimension", `"{line}"`),
			want: Error{Kind: TypeMismatch, Path: "one", Detail: "line is a strokeStyle"},
		},
		{
			name:    "part with no target",
			content: styleNaming("fontSize", "absent"),
			want:    Error{Kind: MissingTarget, Path: "text.fontSize", Detail: "absent"},
		},
		{
			name: "part that goes round",
			content: styleNaming("fontSize", "a") + `,"a":` + tokenOf("dimension", `"{b}"`) +
				`,"b":` + tokenOf("dimension", `"{a}"`),
			want: Error{Kind: Cycle, Path: "a", Detail: "a -> b -> a"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.want.File = "base.json"

			files := oneFile(`{` + partTokens() + `,` + testCase.content + `}`)
			checkResolveRefusal(t, files, nil, &testCase.want)
		})
	}
}

func TestResolveNamesTheFileThatHoldsTheFaultOfAPart(t *testing.T) {
	t.Parallel()

	const whole = `"a":{"$value":"{text}"}`

	for _, testCase := range []struct {
		name   string
		first  string
		second string
		want   Error
	}{
		{
			name:  "part with no target, reached through an alias of the style",
			first: whole, second: styleNaming("fontSize", "absent"),
			want: Error{Kind: MissingTarget, Path: "text.fontSize", Detail: "absent"},
		},
		{
			name:  "part of another type, reached through an alias of the style",
			first: whole + `,` + partTokens(), second: styleNaming("fontSize", "weight"),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontSize", Detail: "weight is a fontWeight",
			},
		},
		{
			name:  "token with no target, named by a part",
			first: styleNaming("fontSize", "through"), second: `"through":` + alias("absent"),
			want: Error{Kind: MissingTarget, Path: "through", Detail: "absent"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.want.File = "second.json"

			files := twoFiles(`{`+testCase.first+`}`, `{`+testCase.second+`}`)
			checkResolveRefusal(t, files, nil, &testCase.want)
		})
	}
}

func TestResolveKeepsTheExtensionsOfEachToken(t *testing.T) {
	t.Parallel()

	const extensions = `{"org.example": {"z": 1.50, "a": [null, "\u00e9", 9007199254740993]}}`

	files := themed(
		`{"red":`+extended("color", oklch(`0.2,0,0`), extensions)+`,"role":`+alias("red")+
			`,"rule":`+extended("color", `"{red}"`, `{}`)+`}`,
		`{"red":`+gray("0.8")+`}`,
	)

	checkTokens(t, files, Input{"theme": "light"}, []Token{
		{Path: "red", Extensions: []byte(extensions), Value: Color{Lightness: 0.2}},
		{Path: "role", Alias: "red", Value: Color{Lightness: 0.2}},
		{Path: "rule", Alias: "red", Extensions: []byte(`{}`), Value: Color{Lightness: 0.2}},
	})
	checkTokens(t, files, Input{"theme": "dark"}, []Token{
		grayToken("red", 0.8),
		{Path: "role", Alias: "red", Value: Color{Lightness: 0.8}},
		{Path: "rule", Alias: "red", Extensions: []byte(`{}`), Value: Color{Lightness: 0.8}},
	})
}

func TestResolveKeepsTheExtensionsOfAStyle(t *testing.T) {
	t.Parallel()

	const (
		whole = `{"org.example": {"ink": "text.primary", "size": 1.50}}`
		named = `{"org.example": {"ink": "text.faint"}}`
	)

	styled := styleWith(map[string]string{"fontSize": `"{size}"`})

	checkTokens(t, oneFile(
		`{"alias":{"$value":"{text}"},"named":`+extended("typography", styled, named)+
			`,"size":`+tokenOf("dimension", sizeValue)+
			`,"text":`+extended("typography", styleWith(nil), whole)+`}`,
	), nil, []Token{
		{Path: "alias", Alias: "text", Value: wholeStyle()},
		{Path: "named", Extensions: []byte(named), Value: wholeStyle()},
		{Path: "size", Value: Dimension{Value: 1.125, Unit: Rem}},
		{Path: "text", Extensions: []byte(whole), Value: wholeStyle()},
	})
}

func TestDeclaredGivesNoValueToAStyleThatNamesATokenInAPart(t *testing.T) {
	t.Parallel()

	files := themed(
		`{"whole":`+tokenOf("typography", styleWith(nil))+`,"text":`+
			tokenOf("typography", styleWith(map[string]string{"fontWeight": `"{absent}"`}))+`}`,
		`{}`,
	)

	got, err := Declared(writeFolder(t, files), documentName, "dark.json")
	if err != nil {
		t.Fatal(err)
	}

	want := []Token{{Path: "text"}, {Path: "whole", Value: wholeStyle()}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func changeLists(t *testing.T, tokens []Token) {
	t.Helper()

	for index := range tokens {
		clear(tokens[index].Extensions)

		if family, isFamily := tokens[index].Value.(FontFamily); isFamily {
			clear(family)
		}

		if style, isStyle := tokens[index].Value.(Typography); isStyle {
			clear(style.FontFamily)
		}
	}
}

func dimensionCases() []refusalCase {
	return []refusalCase{
		{
			name:    "size as a number",
			content: oneOf("dimension", `1`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "size as a text",
			content: oneOf("dimension", `"1px"`),
			want:    Error{Kind: InvalidAlias, Path: "one", Detail: "1px"},
		},
		{
			name:    "size as a word of a weight",
			content: oneOf("dimension", `"bold"`),
			want:    Error{Kind: InvalidAlias, Path: "one", Detail: "bold"},
		},
		{
			name:    "size with no members",
			content: oneOf("dimension", `{}`),
			want:    Error{Kind: MissingMember, Path: "one", Detail: "value"},
		},
		{
			name:    "size with no unit",
			content: oneOf("dimension", `{"value":0}`),
			want:    Error{Kind: MissingMember, Path: "one", Detail: "unit"},
		},
		{
			name:    "size with one more member",
			content: oneOf("dimension", `{"value":1,"unit":"px","base":16}`),
			want:    Error{Kind: UnknownMember, Path: "one", Detail: "base"},
		},
		{
			name:    "size with two more members",
			content: oneOf("dimension", `{"value":1,"unit":"px","step":2,"base":16}`),
			want:    Error{Kind: UnknownMember, Path: "one", Detail: "base"},
		},
		{
			name:    "value of a size as null",
			content: oneOf("dimension", `{"value":null,"unit":"px"}`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "value"},
		},
		{
			name:    "value of a size as a text",
			content: oneOf("dimension", `{"value":"1","unit":"px"}`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "value"},
		},
		{
			name:    "value of a size no float holds",
			content: oneOf("dimension", `{"value":1e999,"unit":"px"}`),
			want:    Error{Kind: Range, Path: "one.value", Detail: "1e999"},
		},
		{
			name:    "value of a size that points into the file",
			content: oneOf("dimension", `{"value":{"$ref":"#/two"},"unit":"px"}`),
			want:    Error{Kind: Unsupported, Path: "one.value", Detail: "$ref"},
		},
		{
			name:    "unit as a number",
			content: oneOf("dimension", `{"value":1,"unit":1}`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "unit"},
		},
		{
			name:    "unit in capitals",
			content: oneOf("dimension", `{"value":1,"unit":"PX"}`),
			want:    Error{Kind: InvalidValue, Path: "one.unit", Detail: "PX"},
		},
		{
			name:    "unit that points into the file",
			content: oneOf("dimension", `{"value":1,"unit":{"$ref":"#/two"}}`),
			want:    Error{Kind: Unsupported, Path: "one.unit", Detail: "$ref"},
		},
		{
			name:    "size that points into the file",
			content: oneOf("dimension", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
	}
}

func familyCases() []refusalCase {
	return []refusalCase{
		{
			name:    "font as a text",
			content: oneOf("fontFamily", `"Inter"`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "fontFamily as a text"},
		},
		{
			name:    "name of a token with no braces",
			content: oneOf("fontFamily", `"two.three"`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "fontFamily as a text"},
		},
		{
			name:    "font as a number",
			content: oneOf("fontFamily", `1`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "no fonts",
			content: oneOf("fontFamily", `[]`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "0 names"},
		},
		{
			name:    "font in a list as null",
			content: oneOf("fontFamily", `["Inter",null]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "first font in a list as a number",
			content: oneOf("fontFamily", `[1,"Inter"]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "last font in a list as a number",
			content: oneOf("fontFamily", `["Inter",1]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "font in a list that names a token",
			content: oneOf("fontFamily", `["{two}"]`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "{two}"},
		},
		{
			name:    "font in a list that points into the file",
			content: oneOf("fontFamily", `[{"$ref":"#/two"}]`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
	}
}

func weightCases() []refusalCase {
	return []refusalCase{
		{
			name:    "weight under 1",
			content: oneOf("fontWeight", `0.999`),
			want:    Error{Kind: Range, Path: "one", Detail: "0.999"},
		},
		{
			name:    "weight over 1000",
			content: oneOf("fontWeight", `1000.001`),
			want:    Error{Kind: Range, Path: "one", Detail: "1000.001"},
		},
		{
			name:    "weight as a text",
			content: oneOf("fontWeight", `"bold"`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "fontWeight as a text"},
		},
		{
			name:    "weight as another word",
			content: oneOf("fontWeight", `"Bold"`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "Bold"},
		},
		{
			name:    "weight as a number in a text",
			content: oneOf("fontWeight", `"400"`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "400"},
		},
		{
			name:    "weight as a list",
			content: oneOf("fontWeight", `[400]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "weight that points into the file",
			content: oneOf("fontWeight", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
	}
}

func strokeCases() []refusalCase {
	return []refusalCase{
		{
			name:    "no line, as a style sheet says it",
			content: oneOf("strokeStyle", `"none"`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "none"},
		},
		{
			name:    "hidden line, as a style sheet says it",
			content: oneOf("strokeStyle", `"hidden"`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "hidden"},
		},
		{
			name:    "line with no name",
			content: oneOf("strokeStyle", `""`),
			want:    Error{Kind: InvalidValue, Path: "one"},
		},
		{
			name:    "line in capitals",
			content: oneOf("strokeStyle", `"Dashed"`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "Dashed"},
		},
		{
			name:    "line with a space after its name",
			content: oneOf("strokeStyle", `"dashed "`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "dashed "},
		},
		{
			name:    "line that names a token with one brace",
			content: oneOf("strokeStyle", `"{two"`),
			want:    Error{Kind: InvalidValue, Path: "one", Detail: "{two"},
		},
		{
			name:    "line as an object",
			content: oneOf("strokeStyle", `{"dashArray":[`+sizeValue+`],"lineCap":"butt"}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "strokeStyle as an object"},
		},
		{
			name:    "line as an object with no members",
			content: oneOf("strokeStyle", `{}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "strokeStyle as an object"},
		},
		{
			name:    "line as a number",
			content: oneOf("strokeStyle", `1`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "line in a list",
			content: oneOf("strokeStyle", `["dashed"]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "line that points into the file",
			content: oneOf("strokeStyle", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
	}
}

func styleCases() []refusalCase {
	styleOf := func(member, value string) string {
		return oneOf("typography", styleWith(map[string]string{member: value}))
	}
	names := []string{"fontFamily", "fontSize", "fontWeight", "letterSpacing", "lineHeight"}
	missing := make([]refusalCase, 0, len(names))

	for _, member := range names {
		missing = append(missing, refusalCase{
			name:    "style with no " + member,
			content: styleOf(member, ""),
			want:    Error{Kind: MissingMember, Path: "one", Detail: member},
		})
	}

	return append(missing, []refusalCase{
		{
			name:    "style with no members",
			content: oneOf("typography", `{}`),
			want:    Error{Kind: MissingMember, Path: "one", Detail: "fontFamily"},
		},
		{
			name:    "style as a list",
			content: oneOf("typography", `[]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "style as a text",
			content: oneOf("typography", `"two"`),
			want:    Error{Kind: InvalidAlias, Path: "one", Detail: "two"},
		},
		{
			name:    "style that points into the file",
			content: oneOf("typography", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
		{
			name:    "style with one more member",
			content: styleOf("fontStyle", `"italic"`),
			want:    Error{Kind: UnknownMember, Path: "one", Detail: "fontStyle"},
		},
		{
			name:    "part as null",
			content: styleOf("fontSize", `null`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "fontSize"},
		},
		{
			name:    "family of a style as a number",
			content: styleOf("fontFamily", `1`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "fontFamily"},
		},
		{
			name:    "family of a style as a text",
			content: styleOf("fontFamily", `"Inter"`),
			want: Error{
				Kind: Unsupported, Path: "one.fontFamily", Detail: "fontFamily as a text",
			},
		},
		{
			name:    "family of a style with no name",
			content: styleOf("fontFamily", `[]`),
			want:    Error{Kind: InvalidValue, Path: "one.fontFamily", Detail: "0 names"},
		},
		{
			name:    "family of a style that names a token in its list",
			content: styleOf("fontFamily", `["Inter","{two}"]`),
			want:    Error{Kind: InvalidValue, Path: "one.fontFamily", Detail: "{two}"},
		},
		{
			name:    "family of a style that points into the file in its list",
			content: styleOf("fontFamily", `[{"$ref":"#/two"},"Inter"]`),
			want:    Error{Kind: Unsupported, Path: "one.fontFamily", Detail: "$ref"},
		},
		{
			name:    "size of a style that points into the file",
			content: styleOf("fontSize", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one.fontSize", Detail: "$ref"},
		},
		{
			name:    "size of a style as a number",
			content: styleOf("fontSize", `16`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "fontSize"},
		},
		{
			name:    "size of a style with no unit",
			content: styleOf("fontSize", `{"value":16}`),
			want:    Error{Kind: MissingMember, Path: "one.fontSize", Detail: "unit"},
		},
		{
			name:    "spacing of a style as a text",
			content: styleOf("letterSpacing", `"0.1em"`),
			want:    Error{Kind: InvalidAlias, Path: "one.letterSpacing", Detail: "0.1em"},
		},
		{
			name:    "weight of a style as a word of the format",
			content: styleOf("fontWeight", `"bold"`),
			want: Error{
				Kind: Unsupported, Path: "one.fontWeight", Detail: "fontWeight as a text",
			},
		},
		{
			name:    "weight of a style as another text",
			content: styleOf("fontWeight", `"Bold"`),
			want:    Error{Kind: InvalidValue, Path: "one.fontWeight", Detail: "Bold"},
		},
		{
			name:    "weight of a style over 1000",
			content: styleOf("fontWeight", `1001`),
			want:    Error{Kind: Range, Path: "one.fontWeight", Detail: "1001"},
		},
		{
			name:    "line height as a size",
			content: styleOf("lineHeight", sizeValue),
			want:    Error{Kind: MemberType, Path: "one", Detail: "lineHeight"},
		},
		{
			name:    "line height as a text",
			content: styleOf("lineHeight", `"1.5"`),
			want:    Error{Kind: InvalidAlias, Path: "one.lineHeight", Detail: "1.5"},
		},
		{
			name:    "line height that points into the file",
			content: styleOf("lineHeight", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one.lineHeight", Detail: "$ref"},
		},
	}...)
}

func extended(kind, value, extensions string) string {
	return `{"$type":"` + kind + `","$extensions":` + extensions + `,"$value":` + value + `}`
}

func oneOf(kind, value string) string {
	return `{"one":` + tokenOf(kind, value) + `}`
}

func partTokens() string {
	return `"family":{"$type":"fontFamily","first":{"$value":"{family.own}"},"own":{"$value":` +
		familyValue + `}},"size":` + tokenOf("dimension", sizeValue) + `,"space":` +
		tokenOf("dimension", spaceValue) + `,"weight":` + tokenOf("fontWeight", weightValue)
}

func styleNaming(member, target string) string {
	return `"text":` + tokenOf(
		"typography", styleWith(map[string]string{member: `"{` + target + `}"`}),
	)
}

func styleWith(changed map[string]string) string {
	members := map[string]string{
		"fontFamily":    familyValue,
		"fontSize":      sizeValue,
		"fontWeight":    weightValue,
		"letterSpacing": spaceValue,
		"lineHeight":    lineValue,
	}
	maps.Copy(members, changed)

	written := make([]string, 0, len(members))

	for _, name := range sortedKeys(members) {
		if members[name] != "" {
			written = append(written, `"`+name+`":`+members[name])
		}
	}

	return `{` + strings.Join(written, `,`) + `}`
}

func tokenOf(kind, value string) string {
	return `{"$type":"` + kind + `","$value":` + value + `}`
}

func wholeStyle() Typography {
	return Typography{
		FontFamily:    FontFamily{"Literata", "Georgia", "serif"},
		FontSize:      Dimension{Value: 1.125, Unit: Rem},
		FontWeight:    400,
		LetterSpacing: Dimension{Value: -0.5, Unit: Pixel},
		LineHeight:    1.5,
	}
}

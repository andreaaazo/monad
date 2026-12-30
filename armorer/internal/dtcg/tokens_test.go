// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of fixtures are the specification.
package dtcg

import (
	"slices"
	"strings"
	"testing"
)

func TestLoadRefusesTokenFileByItsFault(t *testing.T) {
	t.Parallel()

	inRed := slices.Concat(valueCases(), rangeCases(), aliasCases())
	for index := range inRed {
		inRed[index].name = "value: " + inRed[index].name
		inRed[index].want.Path = "red"
	}

	for _, testCase := range slices.Concat(nodeCases(), memberCases(), inRed, alphaCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := loadFrom(oneFile(testCase.content).open(), documentName)

			want := testCase.want
			want.File = "base.json"
			checkRefusal(t, err, &want)
		})
	}
}

func TestLoadNamesTokenFaultsInOrder(t *testing.T) {
	t.Parallel()

	const (
		unsupported = `"a":{"$type":"number","$value":1}`
		structure   = `"b":{"$type":"color","$value":"blue"}`
		outOfRange  = `"0":{"$type":"color","$value":{"colorSpace":"oklch","components":[2,0,0]}}`
	)

	_, err := loadFrom(
		oneFile(`{`+outOfRange+`,`+unsupported+`,`+structure+`}`).open(),
		documentName,
	)
	checkRefusal(t, err, &Error{Kind: InvalidAlias, File: "base.json", Path: "b", Detail: "blue"})

	_, err = loadFrom(oneFile(`{`+outOfRange+`,`+unsupported+`}`).open(), documentName)
	checkRefusal(
		t,
		err,
		&Error{Kind: Unsupported, File: "base.json", Path: "a", Detail: "number"},
	)
}

func TestLoadReadsTokens(t *testing.T) {
	t.Parallel()

	const content = `{
		"$schema": "https://www.designtokens.org/schemas/2025.10/format.json",
		"$description": "Everything",
		"empty": {},
		"reds": {
			"$description": "The reds",
			"$type": "color",
			"$root": {"$value": {"colorSpace": "oklch", "components": [0, 0, 0]}},
			"deep": {
				"one": {
					"$description": "The \"first\"",
					"$value": {"colorSpace": "oklch", "components": [1, 0.3225, 359.99]}
				}
			}
		},
		"role": {"$value": "{reds.$root}"},
		"r\u00f4le": {"$value": "{r\u006fle}"}
	}`

	want := []Token{
		{Path: "reds.$root", Value: Color{}},
		{
			Path:        "reds.deep.one",
			Description: `The "first"`,
			Value:       Color{Lightness: 1, Chroma: 0.3225, Hue: 359.99},
		},
		{Path: "role", Alias: "reds.$root", Value: Color{}},
		{Path: "rôle", Alias: "role", Value: Color{}},
	}

	checkTokens(t, oneFile(content), nil, want)
}

func TestLoadReadsAColorThatLetsSomethingThrough(t *testing.T) {
	t.Parallel()

	const content = `{
		"reds": {
			"$type": "color",
			"faint": {"$value": {
				"alpha": 1e-7, "colorSpace": "oklch", "components": [0.5, 0.1, 20]
			}},
			"named": {"$value": "{reds.faint}"},
			"strong": {"$value": {
				"alpha": 0.9999999, "colorSpace": "oklch", "components": [0.5, 0.1, 20]
			}}
		},
		"role": {"$value": "{reds.strong}"}
	}`

	red := Color{Lightness: 0.5, Chroma: 0.1, Hue: 20}

	checkTokens(t, oneFile(content), nil, []Token{
		{Path: "reds.faint", Value: Translucent{Color: red, Alpha: 1e-7}},
		{Path: "reds.named", Alias: "reds.faint", Value: Translucent{Color: red, Alpha: 1e-7}},
		{Path: "reds.strong", Value: Translucent{Color: red, Alpha: 0.9999999}},
		{Path: "role", Alias: "reds.strong", Value: Translucent{Color: red, Alpha: 0.9999999}},
	})
}

func TestWithAlphaTakesColorsAlone(t *testing.T) {
	t.Parallel()

	red := Color{Lightness: 0.5, Chroma: 0.1, Hue: 20}

	for _, testCase := range []struct {
		value   Value
		want    Translucent
		isColor bool
	}{
		{value: red, want: Translucent{Color: red, Alpha: 1}, isColor: true},
		{
			value: Translucent{Color: red, Alpha: 0.25},
			want:  Translucent{Color: red, Alpha: 0.25}, isColor: true,
		},
		{value: FontWeight(400)},
		{value: nil},
	} {
		got, isColor := WithAlpha(testCase.value)
		if got != testCase.want || isColor != testCase.isColor {
			t.Errorf("%v gives %v, %t; want %v, %t",
				testCase.value, got, isColor, testCase.want, testCase.isColor)
		}
	}
}

func TestErrorTellsWhereAndWhy(t *testing.T) {
	t.Parallel()

	_, err := loadFrom(oneFile(`{"red":{"blue":{},"blue":{}}}`).open(), documentName)
	if err == nil {
		t.Fatal("got no error for a member declared twice")
	}

	for _, part := range []string{"Syntax in base.json", "duplicate", `"blue"`, `"/red"`} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("got %q, want it to hold %q", err, part)
		}
	}

	refusal := Error{Kind: Range, File: "base.json", Path: "red", Detail: "hue 360"}

	const want = "dtcg: Range in base.json at red: hue 360"
	if refusal.Error() != want {
		t.Errorf("got %q, want %q", refusal.Error(), want)
	}
}

func colorWith(value string) string {
	return `{"red":{"$type":"color","$value":` + value + `}}`
}

func memberWith(member string) string {
	return `{"red":{"$type":"color",` + member + `,"$value":` + oklch(`0.5,0,0`) + `}}`
}

func nodeCases() []refusalCase {
	return []refusalCase{
		{name: "truncated", content: `{"red":`, want: Error{Kind: Syntax}},
		{name: "token declared twice", content: `{"red":{},"red":{}}`, want: Error{Kind: Syntax}},
		{name: "a list", content: `[]`, want: Error{Kind: MemberType}},
		{name: "null", content: `null`, want: Error{Kind: MemberType}},
		{
			name:    "schema of the resolver document",
			content: `{"$schema":"https://www.designtokens.org/schemas/2025.10/resolver.json"}`,
			want: Error{
				Kind:   Schema,
				Detail: "https://www.designtokens.org/schemas/2025.10/resolver.json",
			},
		},
		{
			name:    "schema as a number",
			content: `{"$schema":1}`,
			want:    Error{Kind: MemberType, Detail: "$schema"},
		},
		{
			name: "schema in a group",
			content: `{"red":{"$schema":` +
				`"https://www.designtokens.org/schemas/2025.10/format.json"}}`,
			want: Error{Kind: UnknownMember, Path: "red", Detail: "$schema"},
		},
		{
			name:    "period in a name",
			content: `{"red":{"one.two":` + gray("0.5") + `}}`,
			want:    Error{Kind: InvalidName, Path: "red", Detail: "one.two"},
		},
		{
			name:    "opening brace in a name",
			content: `{"red":{"one{two":` + gray("0.5") + `}}`,
			want:    Error{Kind: InvalidName, Path: "red", Detail: "one{two"},
		},
		{
			name:    "closing brace in a name",
			content: `{"red":{"one}two":` + gray("0.5") + `}}`,
			want:    Error{Kind: InvalidName, Path: "red", Detail: "one}two"},
		},
		{
			name:    "dollar at the start of a name",
			content: `{"red":{"$one":` + gray("0.5") + `}}`,
			want:    Error{Kind: InvalidName, Path: "red", Detail: "$one"},
		},
		{
			name:    "empty name",
			content: `{"":` + gray("0.5") + `}`,
			want:    Error{Kind: InvalidName},
		},
		{
			name:    "group named as a root token",
			content: `{"red":{"$root":{"one":` + gray("0.5") + `}}}`,
			want:    Error{Kind: InvalidName, Path: "red", Detail: "$root"},
		},
		{
			name:    "file that is itself a token",
			content: gray("0.5"),
			want:    Error{Kind: InvalidName, Detail: "$value"},
		},
		{
			name: "token that is also a group",
			content: `{"red":{"$type":"color","$value":` + oklch(`0.5,0,0`) +
				`,"one":` + gray("0.5") + `}}`,
			want: Error{Kind: TokenAndGroup, Path: "red", Detail: "one"},
		},
		{
			name: "token that also holds a root token",
			content: `{"red":{"$type":"color","$value":` + oklch(`0.5,0,0`) +
				`,"$root":` + gray("0.5") + `}}`,
			want: Error{Kind: TokenAndGroup, Path: "red", Detail: "$root"},
		},
	}
}

func memberCases() []refusalCase {
	return []refusalCase{
		{
			name:    "unknown member of a token",
			content: memberWith(`"$comment":"More"`),
			want:    Error{Kind: UnknownMember, Path: "red", Detail: "$comment"},
		},
		{
			name:    "token as a string",
			content: `{"colors":{"red":"#ff0000"}}`,
			want:    Error{Kind: MemberType, Path: "colors", Detail: "red"},
		},
		{
			name:    "token as null",
			content: `{"colors":{"red":null}}`,
			want:    Error{Kind: MemberType, Path: "colors", Detail: "red"},
		},
		{
			name:    "description of a group as null",
			content: `{"colors":{"$description":null}}`,
			want:    Error{Kind: MemberType, Path: "colors", Detail: "$description"},
		},
		{
			name:    "description as a number",
			content: memberWith(`"$description":1`),
			want:    Error{Kind: MemberType, Path: "red", Detail: "$description"},
		},
		{
			name:    "type as a list",
			content: `{"colors":{"$type":["color"]}}`,
			want:    Error{Kind: MemberType, Path: "colors", Detail: "$type"},
		},
		{
			name:    "type DTCG does not have",
			content: `{"red":{"$type":"Color","$value":` + oklch(`0.5,0,0`) + `}}`,
			want:    Error{Kind: InvalidType, Path: "red", Detail: "Color"},
		},
		{
			name:    "no type",
			content: `{"colors":{"red":{"$value":` + oklch(`0.5,0,0`) + `}}}`,
			want:    Error{Kind: MissingType, Path: "colors.red"},
		},
		{
			name:    "value with no type that points into the file",
			content: `{"red":{"$value":{"$ref":"#/blue"}}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$ref"},
		},
		{
			name: "type of the group beside",
			content: `{"blues":{"$type":"color"},"reds":{"red":{"$value":` +
				oklch(`0.5,0,0`) + `}}}`,
			want: Error{Kind: MissingType, Path: "reds.red"},
		},
		{
			name:    "deprecated token",
			content: memberWith(`"$deprecated":true`),
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "deprecated token with a value of its own",
			content: memberWith(`"$deprecated":"Use {blue}."`),
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "old name that says no other",
			content: `{"red":{"$value":"{blue}","$deprecated":true}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "old name that says another than its own",
			content: `{"red":{"$value":"{blue}","$deprecated":"Use {blue.dark}."}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "old name that says another that ends as its own",
			content: `{"red":{"$value":"{blue}","$deprecated":"Use {dark.blue}."}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "deprecated token whose words name another one too",
			content: `{"red":{"$value":"{blue}","$deprecated":"Never {blue}: use {dark}."}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "deprecated token with extensions",
			content: `{"red":{"$value":"{blue}","$deprecated":"Use {blue}.","$extensions":{}}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$extensions"},
		},
		{
			name:    "deprecated token that says no name between its braces",
			content: memberWith(`"$deprecated":"Use {}."`),
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "old name that says the root of a group as its path",
			content: `{"red":{"$value":"{blue.$root}","$deprecated":"Use {blue.$root}."}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$deprecated"},
		},
		{
			name:    "deprecated group",
			content: `{"reds":{"$deprecated":"Use {blue}."}}`,
			want:    Error{Kind: Unsupported, Path: "reds", Detail: "$deprecated"},
		},
		{
			name:    "extensions of a group",
			content: `{"reds":{"$extensions":{"com.example":null}}}`,
			want:    Error{Kind: Unsupported, Path: "reds", Detail: "$extensions"},
		},
		{
			name:    "extensions of a file",
			content: `{"$extensions":{"com.example":null}}`,
			want:    Error{Kind: Unsupported, Detail: "$extensions"},
		},
		{
			name:    "extensions as a list",
			content: memberWith(`"$extensions":["com.example"]`),
			want:    Error{Kind: MemberType, Path: "red", Detail: "$extensions"},
		},
		{
			name:    "extensions with a name twice",
			content: memberWith(`"$extensions":{"com.example":{"one":1,"one":2}}`),
			want:    Error{Kind: Syntax},
		},
		{
			name:    "group that extends another",
			content: `{"blues":{"$extends":"{reds}"},"reds":{}}`,
			want:    Error{Kind: Unsupported, Path: "blues", Detail: "$extends"},
		},
		{
			name:    "token that points into the file",
			content: `{"red":{"$ref":"#/blue/$value"}}`,
			want:    Error{Kind: Unsupported, Path: "red", Detail: "$ref"},
		},
		{
			name:    "type of a group outside the subset",
			content: `{"ratios":{"$type":"number"}}`,
			want:    Error{Kind: Unsupported, Path: "ratios", Detail: "number"},
		},
	}
}

func valueCases() []refusalCase {
	return []refusalCase{
		{name: "null", content: colorWith(`null`), want: Error{Kind: MemberType, Detail: "$value"}},
		{name: "number", content: colorWith(`1`), want: Error{Kind: MemberType, Detail: "$value"}},
		{
			name:    "no space",
			content: colorWith(`{"components":[0.5,0,0]}`),
			want:    Error{Kind: MissingMember, Detail: "colorSpace"},
		},
		{
			name:    "no components",
			content: colorWith(`{"colorSpace":"oklch"}`),
			want:    Error{Kind: MissingMember, Detail: "components"},
		},
		{
			name:    "unknown member",
			content: colorWith(`{"colorSpace":"oklch","components":[0.5,0,0],"gamut":"srgb"}`),
			want:    Error{Kind: UnknownMember, Detail: "gamut"},
		},
		{
			name:    "space as a number",
			content: colorWith(`{"colorSpace":1,"components":[0.5,0,0]}`),
			want:    Error{Kind: MemberType, Detail: "colorSpace"},
		},
		{
			name:    "components as a string",
			content: colorWith(`{"colorSpace":"oklch","components":"0.5 0 0"}`),
			want:    Error{Kind: MemberType, Detail: "components"},
		},
		{
			name:    "component as null",
			content: colorWith(oklch(`0.5,null,0`)),
			want:    Error{Kind: MemberType, Detail: "components"},
		},
		{
			name:    "space as null",
			content: colorWith(`{"colorSpace":null,"components":[0.5,0,0]}`),
			want:    Error{Kind: MemberType, Detail: "colorSpace"},
		},
		{
			name:    "component as true",
			content: colorWith(oklch(`0.5,true,0`)),
			want:    Error{Kind: MemberType, Detail: "components"},
		},
		{
			name:    "component as a word",
			content: colorWith(oklch(`0.5,"0",0`)),
			want:    Error{Kind: InvalidValue, Detail: `"0"`},
		},
		{
			name:    "two components",
			content: colorWith(oklch(`0.5,0`)),
			want:    Error{Kind: InvalidValue, Detail: "2 components"},
		},
		{
			name:    "four components",
			content: colorWith(oklch(`0.5,0,0,1`)),
			want:    Error{Kind: InvalidValue, Detail: "4 components"},
		},
		{
			name:    "space DTCG does not have",
			content: colorWith(`{"colorSpace":"OKLCH","components":[0.5,0,0]}`),
			want:    Error{Kind: InvalidValue, Detail: "OKLCH"},
		},
		{
			name:    "another space",
			content: colorWith(`{"colorSpace":"display-p3","components":[0.5,0,0]}`),
			want:    Error{Kind: Unsupported, Detail: "display-p3"},
		},
		{
			name:    "fallback",
			content: colorWith(`{"colorSpace":"oklch","components":[0.5,0,0],"hex":"#636363"}`),
			want:    Error{Kind: Unsupported, Detail: "hex"},
		},
		{
			name:    "component with no value",
			content: colorWith(oklch(`0.5,0,"none"`)),
			want:    Error{Kind: Unsupported, Detail: "none"},
		},
		{
			name:    "value that points into the file",
			content: colorWith(`{"$ref":"#/blue"}`),
			want:    Error{Kind: Unsupported, Detail: "$ref"},
		},
		{
			name:    "space that points into the file",
			content: colorWith(`{"colorSpace":{"$ref":"#/blue"},"components":[0.5,0,0]}`),
			want:    Error{Kind: Unsupported, Detail: "$ref"},
		},
		{
			name:    "components that point into the file",
			content: colorWith(`{"colorSpace":"oklch","components":{"$ref":"#/blue"}}`),
			want:    Error{Kind: Unsupported, Detail: "$ref"},
		},
		{
			name:    "component that points into the file",
			content: colorWith(oklch(`{"$ref":"#/blue"},0,0`)),
			want:    Error{Kind: Unsupported, Detail: "$ref"},
		},
	}
}

func alphaCases() []refusalCase {
	cases := make([]refusalCase, 0, 11)

	for value, want := range map[string]Error{
		`0`:                    {Kind: Unsupported, Path: "red.alpha", Detail: "0"},
		`1`:                    {Kind: Unsupported, Path: "red.alpha", Detail: "1"},
		`1.0`:                  {Kind: Unsupported, Path: "red.alpha", Detail: "1.0"},
		`-0.0000001`:           {Kind: Range, Path: "red.alpha", Detail: "-0.0000001"},
		`1.0000001`:            {Kind: Range, Path: "red.alpha", Detail: "1.0000001"},
		`1e999`:                {Kind: Range, Path: "red.alpha", Detail: "1e999"},
		`null`:                 {Kind: MemberType, Path: "red", Detail: "alpha"},
		`"0.5"`:                {Kind: MemberType, Path: "red", Detail: "alpha"},
		`"none"`:               {Kind: MemberType, Path: "red", Detail: "alpha"},
		`"{strengths.half}"`:   {Kind: MemberType, Path: "red", Detail: "alpha"},
		`{"$ref":"#/a/alpha"}`: {Kind: Unsupported, Path: "red.alpha", Detail: "$ref"},
	} {
		cases = append(cases, refusalCase{
			name: "alpha of " + value, want: want,
			content: colorWith(
				`{"alpha":` + value + `,"colorSpace":"oklch","components":[0.5,0,0]}`,
			),
		})
	}

	return cases
}

func rangeCases() []refusalCase {
	return []refusalCase{
		{
			name:    "lightness under 0",
			content: colorWith(oklch(`-0.0000001,0,0`)),
			want:    Error{Kind: Range, Detail: "lightness -0.0000001"},
		},
		{
			name:    "lightness over 1",
			content: colorWith(oklch(`1.0000001,0,0`)),
			want:    Error{Kind: Range, Detail: "lightness 1.0000001"},
		},
		{
			name:    "chroma under 0",
			content: colorWith(oklch(`0.5,-0.0000001,0`)),
			want:    Error{Kind: Range, Detail: "chroma -0.0000001"},
		},
		{
			name:    "chroma no float holds",
			content: colorWith(oklch(`0.5,1e999,0`)),
			want:    Error{Kind: Range, Detail: "chroma 1e999"},
		},
		{
			name:    "hue under 0",
			content: colorWith(oklch(`0.5,0,-0.0000001`)),
			want:    Error{Kind: Range, Detail: "hue -0.0000001"},
		},
		{
			name:    "hue of a whole turn",
			content: colorWith(oklch(`0.5,0,360`)),
			want:    Error{Kind: Range, Detail: "hue 360"},
		},
	}
}

func aliasCases() []refusalCase {
	return []refusalCase{
		{name: "empty", content: colorWith(`""`), want: Error{Kind: InvalidAlias}},
		{
			name:    "no name",
			content: colorWith(`"{}"`),
			want:    Error{Kind: InvalidAlias, Detail: "{}"},
		},
		{
			name:    "no braces",
			content: colorWith(`"blue"`),
			want:    Error{Kind: InvalidAlias, Detail: "blue"},
		},
		{
			name:    "no closing brace",
			content: colorWith(`"{blue"`),
			want:    Error{Kind: InvalidAlias, Detail: "{blue"},
		},
		{
			name:    "no opening brace",
			content: colorWith(`"blue}"`),
			want:    Error{Kind: InvalidAlias, Detail: "blue}"},
		},
		{
			name:    "two names",
			content: colorWith(`"{blue}{green}"`),
			want:    Error{Kind: InvalidAlias, Detail: "{blue}{green}"},
		},
	}
}

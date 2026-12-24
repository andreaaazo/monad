// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of fixtures are the specification.
package dtcg

import (
	"errors"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestLoadRefusesDocumentByItsFault(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(
		decodingCases(),
		nullCases(),
		structureCases(),
		referenceCases(),
		escapeCases(),
		unsupportedCases(),
	)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := loadFrom(documentFiles(testCase.content).open(), documentName)

			want := testCase.want
			want.File = documentName
			checkRefusal(t, err, &want)
		})
	}
}

func TestLoadNamesStructureBeforeWhatIsUnsupported(t *testing.T) {
	t.Parallel()

	content := documentWith(
		`"base":{"sources":[{"$ref":"https://example.com/base.json"}],"$extensions":{}}`,
		`"theme":{"contexts":{"dark":[]}}`,
		`{"type":"set","name":"inline","sources":[]}`,
	)

	_, err := loadFrom(documentFiles(content).open(), documentName)

	checkRefusal(t, err, &Error{
		Kind: ContextCount, File: documentName, Path: "/modifiers/theme", Detail: "1",
	})
}

func TestLoadNamesWhatIsUnsupportedBeforeTheFiles(t *testing.T) {
	t.Parallel()

	content := setWith(`{"$ref":"../outside.json"},{"$ref":"https://example.com/base.json"}`)

	_, err := loadFrom(documentFiles(content).open(), documentName)

	checkRefusal(t, err, &Error{
		Kind: Unsupported, File: documentName, Path: "/sets/base/sources/1", Detail: "address",
	})
}

func TestLoadIgnoresDefinitions(t *testing.T) {
	t.Parallel()

	content := strings.Replace(
		setWith(`{"$ref":"base.json"}`),
		`{`,
		`{"$schema":"https://www.designtokens.org/schemas/2025.10/resolver.json",`+
			`"name":"Colors","description":"All of them","$defs":{"any":{"$ref":null}},`,
		1,
	)

	document, err := loadFrom(documentFiles(content).open(), documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	tokens, err := document.Resolve(nil)
	if err != nil {
		t.Fatalf("resolve the tokens: %v", err)
	}

	want := []Token{{Path: "base", Value: Color{Lightness: 0.5}}}
	if !reflect.DeepEqual(tokens, want) {
		t.Errorf("got %+v, want %+v", tokens, want)
	}
}

func TestLoadRefusesAbsentFile(t *testing.T) {
	t.Parallel()

	for _, content := range []string{
		setWith(`{"$ref":"absent.json"}`),
		contextWith(`{"$ref":"absent.json"}`),
	} {
		_, err := loadFrom(documentFiles(content).open(), documentName)
		checkRefusal(t, err, &Error{Kind: Read, File: "absent.json"})

		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("got %v, want it to hold the cause", err)
		}
	}

	_, err := loadFrom(folder{}.open(), documentName)
	checkRefusal(t, err, &Error{Kind: Read, File: documentName})
}

func TestLoadReadsFilesFromTheFolderOfTheDocument(t *testing.T) {
	t.Parallel()

	files := folder{
		"nested/" + documentName: setWith(`{"$ref":"deep.json"},{"$ref":"../the%20base.json"}`),
		"nested/deep.json":       `{"deep":` + gray("0.25") + `}`,
		"the base.json":          `{"base":` + gray("0.75") + `}`,
	}

	document, err := loadFrom(files.open(), "nested/"+documentName)
	if err != nil {
		t.Fatalf("load the document: %v", err)
	}

	tokens, err := document.Resolve(nil)
	if err != nil {
		t.Fatalf("resolve the tokens: %v", err)
	}

	want := []Token{
		{Path: "base", Value: Color{Lightness: 0.75}},
		{Path: "deep", Value: Color{Lightness: 0.25}},
	}
	if !reflect.DeepEqual(tokens, want) {
		t.Errorf("got %+v, want %+v", tokens, want)
	}

	files["nested/deep.json"] = `{"deep":` + alias("base") + `,"$value":1}`

	_, err = loadFrom(files.open(), "nested/"+documentName)
	checkRefusal(t, err, &Error{
		Kind: InvalidName, File: "nested/deep.json", Detail: "$value",
	})
}

func documentWith(sets, modifiers, order string) string {
	return `{"version":"2025.10","sets":{` + sets + `},"modifiers":{` + modifiers +
		`},"resolutionOrder":[` + order + `]}`
}

func documentFiles(content string) folder {
	return folder{
		documentName:       content,
		"base.json":        `{"base":` + gray("0.5") + `}`,
		"other.json":       `{"other":` + gray("0.5") + `}`,
		"nested/deep.json": `{"deep":` + gray("0.5") + `}`,
	}
}

func setWith(source string) string {
	return documentWith(`"base":{"sources":[`+source+`]}`, ``, `{"$ref":"#/sets/base"}`)
}

func contextWith(source string) string {
	return documentWith(
		`"base":{"sources":[]}`,
		`"theme":{"contexts":{"dark":[`+source+`],"light":[]}}`,
		`{"$ref":"#/sets/base"},{"$ref":"#/modifiers/theme"}`,
	)
}

func modifierWith(members string) string {
	return documentWith(``, `"theme":{`+members+`}`, `{"$ref":"#/modifiers/theme"}`)
}

func orderWith(order string) string {
	return documentWith(
		`"base":{"sources":[{"$ref":"base.json"}]},"shared":{"sources":[]}`,
		`"shared":{"contexts":{"dark":[],"light":[]}}`,
		order,
	)
}

func decodingCases() []refusalCase {
	return []refusalCase{
		{name: "empty", content: ``, want: Error{Kind: Syntax}},
		{name: "trailing comma", content: `{"version":"2025.10",}`, want: Error{Kind: Syntax}},
		{
			name:    "second value",
			content: orderWith(`{"$ref":"#/sets/base"}`) + `{}`,
			want:    Error{Kind: Syntax},
		},
		{
			name:    "repeated member",
			content: `{"sets":{"base":{"sources":[],"sources":[]}}}`,
			want:    Error{Kind: Syntax},
		},
		{
			name:    "a list",
			content: `[]`,
			want:    Error{Kind: MemberType},
		},
		{
			name:    "unknown member",
			content: `{"version":"2025.10","order":[]}`,
			want:    Error{Kind: UnknownMember, Detail: "order"},
		},
		{
			name:    "member in another case",
			content: `{"Version":"2025.10"}`,
			want:    Error{Kind: UnknownMember, Detail: "Version"},
		},
		{
			name: "unknown member of a set",
			content: documentWith(
				`"base":{"sources":[],"source":[]}`,
				``,
				`{"$ref":"#/sets/base"}`,
			),
			want: Error{Kind: UnknownMember, Path: "/sets/base", Detail: "source"},
		},
		{
			name:    "unknown member of a modifier",
			content: modifierWith(`"contexts":{"dark":[],"light":[]},"context":{}`),
			want:    Error{Kind: UnknownMember, Path: "/modifiers/theme", Detail: "context"},
		},
		{
			name:    "version as a number",
			content: `{"version":2025.10}`,
			want:    Error{Kind: MemberType, Detail: "version"},
		},
		{
			name:    "source as a string",
			content: setWith(`"base.json"`),
			want:    Error{Kind: MemberType, Path: "/sets/base/sources", Detail: "0"},
		},
		{
			name:    "reference as a number",
			content: setWith(`{"$ref":1}`),
			want:    Error{Kind: MemberType, Path: "/sets/base/sources/0", Detail: "$ref"},
		},
		{
			name:    "definitions as a list",
			content: `{"$defs":[],` + strings.TrimPrefix(orderWith(`{"$ref":"#/sets/base"}`), `{`),
			want:    Error{Kind: MemberType, Detail: "$defs"},
		},
		{
			name: "extensions as a list",
			content: documentWith(
				`"base":{"sources":[],"$extensions":[]}`,
				``,
				`{"$ref":"#/sets/base"}`,
			),
			want: Error{Kind: MemberType, Path: "/sets/base", Detail: "$extensions"},
		},
	}
}

func nullCases() []refusalCase {
	return []refusalCase{
		{
			name:    "null context",
			content: modifierWith(`"contexts":{"dark":null,"light":[]}`),
			want:    Error{Kind: MemberType, Path: "/modifiers/theme/contexts", Detail: "dark"},
		},
		{
			name:    "null default",
			content: modifierWith(`"contexts":{"dark":[],"light":[]},"default":null`),
			want:    Error{Kind: MemberType, Path: "/modifiers/theme", Detail: "default"},
		},
		{
			name:    "null description",
			content: `{"description":null}`,
			want:    Error{Kind: MemberType, Detail: "description"},
		},
		{
			name:    "null source",
			content: setWith(`null`),
			want:    Error{Kind: MemberType, Path: "/sets/base/sources", Detail: "0"},
		},
		{
			name:    "null definitions",
			content: `{"$defs":null}`,
			want:    Error{Kind: MemberType, Detail: "$defs"},
		},
	}
}

func structureCases() []refusalCase {
	return []refusalCase{
		{
			name:    "schema of the token files",
			content: `{"$schema":"https://www.designtokens.org/schemas/2025.10/format.json"}`,
			want: Error{
				Kind:   Schema,
				Detail: "https://www.designtokens.org/schemas/2025.10/format.json",
			},
		},
		{
			name:    "no version",
			content: `{"resolutionOrder":[]}`,
			want:    Error{Kind: MissingMember, Detail: "version"},
		},
		{
			name:    "another version",
			content: `{"version":"2025.11","resolutionOrder":[]}`,
			want:    Error{Kind: Version, Detail: "2025.11"},
		},
		{
			name:    "no order",
			content: `{"version":"2025.10"}`,
			want:    Error{Kind: MissingMember, Detail: "resolutionOrder"},
		},
		{
			name:    "empty order",
			content: `{"version":"2025.10","resolutionOrder":[]}`,
			want:    Error{Kind: EmptyOrder},
		},
		{
			name:    "set with no sources",
			content: documentWith(`"base":{}`, ``, `{"$ref":"#/sets/base"}`),
			want:    Error{Kind: MissingMember, Path: "/sets/base", Detail: "sources"},
		},
		{
			name:    "modifier with no contexts",
			content: modifierWith(``),
			want:    Error{Kind: MissingMember, Path: "/modifiers/theme", Detail: "contexts"},
		},
		{
			name:    "modifier with zero contexts",
			content: modifierWith(`"contexts":{}`),
			want:    Error{Kind: ContextCount, Path: "/modifiers/theme", Detail: "0"},
		},
		{
			name:    "modifier with one context",
			content: modifierWith(`"contexts":{"dark":[]}`),
			want:    Error{Kind: ContextCount, Path: "/modifiers/theme", Detail: "1"},
		},
		{
			name:    "context with an empty name",
			content: modifierWith(`"contexts":{"":[],"dark":[]}`),
			want:    Error{Kind: InvalidName, Path: "/modifiers/theme/contexts"},
		},
		{
			name:    "default outside the contexts",
			content: modifierWith(`"contexts":{"dark":[],"light":[]},"default":"Dark"`),
			want:    Error{Kind: DefaultOutside, Path: "/modifiers/theme", Detail: "Dark"},
		},
		{
			name:    "empty default",
			content: modifierWith(`"contexts":{"dark":[],"light":[]},"default":""`),
			want:    Error{Kind: DefaultOutside, Path: "/modifiers/theme"},
		},
	}
}

func referenceCases() []refusalCase {
	return []refusalCase{
		{
			name:    "set naming a modifier",
			content: setWith(`{"$ref":"#/modifiers/theme"}`),
			want: Error{
				Kind: ModifierReference, Path: "/sets/base/sources/0", Detail: "#/modifiers/theme",
			},
		},
		{
			name:    "context naming a part of a modifier",
			content: contextWith(`{"$ref":"#/modifiers/theme/contexts/light"}`),
			want: Error{
				Kind:   ModifierReference,
				Path:   "/modifiers/theme/contexts/dark/0",
				Detail: "#/modifiers/theme/contexts/light",
			},
		},
		{
			name:    "source naming an item of the order",
			content: setWith(`{"$ref":"#/resolutionOrder/0"}`),
			want: Error{
				Kind: InvalidReference, Path: "/sets/base/sources/0", Detail: "#/resolutionOrder/0",
			},
		},
		{
			name:    "source naming a missing set",
			content: setWith(`{"$ref":"#/sets/missing"}`),
			want: Error{
				Kind: InvalidReference, Path: "/sets/base/sources/0", Detail: "#/sets/missing",
			},
		},
		{
			name:    "order naming a missing set",
			content: orderWith(`{"$ref":"#/sets/missing"}`),
			want: Error{
				Kind: InvalidReference, Path: "/resolutionOrder/0", Detail: "#/sets/missing",
			},
		},
		{
			name:    "order naming a missing modifier",
			content: orderWith(`{"$ref":"#/modifiers/base"}`),
			want: Error{
				Kind: InvalidReference, Path: "/resolutionOrder/0", Detail: "#/modifiers/base",
			},
		},
		{
			name:    "malformed pointer",
			content: orderWith(`{"$ref":"#sets/base"}`),
			want: Error{
				Kind:   InvalidReference,
				Path:   "/resolutionOrder/0",
				Detail: "#sets/base",
			},
		},
		{
			name: "address with no path in the order",
			content: documentWith(
				`"base":{"sources":[]}`, ``, `{"$ref":"#/sets/base"},{"$ref":"//"}`,
			),
			want: Error{Kind: InvalidReference, Path: "/resolutionOrder/1", Detail: "//"},
		},
		{
			name: "empty query in the order",
			content: documentWith(
				`"base":{"sources":[]}`, ``, `{"$ref":"#/sets/base"},{"$ref":"?"}`,
			),
			want: Error{Kind: InvalidReference, Path: "/resolutionOrder/1", Detail: "?"},
		},
		{
			name:    "reference that no address may be",
			content: setWith(`{"$ref":"%zz.json"}`),
			want: Error{
				Kind: InvalidReference, Path: "/sets/base/sources/0", Detail: "%zz.json",
			},
		},
		{
			name:    "empty reference",
			content: setWith(`{"$ref":""}`),
			want:    Error{Kind: InvalidReference, Path: "/sets/base/sources/0"},
		},
		{
			name:    "reference listed twice",
			content: orderWith(`{"$ref":"#/sets/base"},{"$ref":"#/sets/base"}`),
			want:    Error{Kind: DuplicateName, Path: "/resolutionOrder/1", Detail: "base"},
		},
		{
			name:    "set and modifier of one name",
			content: orderWith(`{"$ref":"#/sets/shared"},{"$ref":"#/modifiers/shared"}`),
			want:    Error{Kind: DuplicateName, Path: "/resolutionOrder/1", Detail: "shared"},
		},
	}
}

func escapeCases() []refusalCase {
	return []refusalCase{
		{
			name:    "path out of the folder",
			content: setWith(`{"$ref":"base.json"},{"$ref":"nested/../../outside.json"}`),
			want: Error{
				Kind:   Escape,
				Path:   "/sets/base/sources/1",
				Detail: "nested/../../outside.json",
			},
		},
		{
			name:    "absolute path",
			content: setWith(`{"$ref":"/base.json"}`),
			want:    Error{Kind: Escape, Path: "/sets/base/sources/0", Detail: "/base.json"},
		},
		{
			name:    "path out of the folder, percent-encoded",
			content: setWith(`{"$ref":"%2e%2e/outside.json"}`),
			want: Error{
				Kind: Escape, Path: "/sets/base/sources/0", Detail: "%2e%2e/outside.json",
			},
		},
		{
			name:    "path out of the folder in a context",
			content: contextWith(`{"$ref":"../outside.json"}`),
			want: Error{
				Kind:   Escape,
				Path:   "/modifiers/theme/contexts/dark/0",
				Detail: "../outside.json",
			},
		},
		{
			name:    "escape after an absent file",
			content: setWith(`{"$ref":"absent.json"},{"$ref":"../outside.json"}`),
			want:    Error{Kind: Escape, Path: "/sets/base/sources/1", Detail: "../outside.json"},
		},
	}
}

func unsupportedCases() []refusalCase {
	return slices.Concat(
		unsupportedSourceCases(),
		unsupportedOrderCases(),
		[]refusalCase{
			{
				name: "extensions of a set",
				content: documentWith(
					`"base":{"sources":[],"$extensions":{"com.example":null}}`,
					``,
					`{"$ref":"#/sets/base"}`,
				),
				want: Error{Kind: Unsupported, Path: "/sets/base", Detail: "$extensions"},
			},
			{
				name:    "extensions of a modifier",
				content: modifierWith(`"contexts":{"dark":[],"light":[]},"$extensions":{}`),
				want:    Error{Kind: Unsupported, Path: "/modifiers/theme", Detail: "$extensions"},
			},
		},
	)
}

func unsupportedSourceCases() []refusalCase {
	const (
		source  = "/sets/base/sources/0"
		context = "/modifiers/theme/contexts/dark/0"
	)

	return []refusalCase{
		{
			name:    "tokens in a set",
			content: setWith(`{"color":` + gray("0.5") + `}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "inline tokens"},
		},
		{
			name:    "tokens in a context",
			content: contextWith(`{"color":` + gray("0.5") + `}`),
			want:    Error{Kind: Unsupported, Path: context, Detail: "inline tokens"},
		},
		{
			name:    "members beside a reference",
			content: setWith(`{"$ref":"base.json","description":"More"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "members beside $ref"},
		},
		{
			name:    "set naming a set",
			content: setWith(`{"$ref":"#/sets/base"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "set reference"},
		},
		{
			name:    "context naming a set",
			content: contextWith(`{"$ref":"#/sets/base"}`),
			want:    Error{Kind: Unsupported, Path: context, Detail: "set reference"},
		},
		{
			name:    "remote address",
			content: setWith(`{"$ref":"https://example.com/base.json"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "address"},
		},
		{
			name:    "local address",
			content: setWith(`{"$ref":"file:/etc/passwd"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "address"},
		},
		{
			name:    "address with no scheme",
			content: setWith(`{"$ref":"//example.com/base.json"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "address"},
		},
		{
			name:    "address with a query",
			content: setWith(`{"$ref":"base.json?theme=dark"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "address"},
		},
		{
			name:    "part of a file",
			content: setWith(`{"$ref":"base.json#/base"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "fragment"},
		},
		{
			name:    "pointer to the whole document",
			content: setWith(`{"$ref":"#"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "pointer"},
		},
		{
			name:    "pointer to a part of a set",
			content: setWith(`{"$ref":"#/sets/base/sources/0"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "pointer"},
		},
		{
			name:    "pointer that only starts as a modifier",
			content: setWith(`{"$ref":"#/modifiersOf/theme"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "pointer"},
		},
		{
			name:    "name that a pointer escapes",
			content: setWith(`{"$ref":"#/sets/one~1two"}`),
			want:    Error{Kind: Unsupported, Path: source, Detail: "escaped pointer"},
		},
	}
}

func unsupportedOrderCases() []refusalCase {
	return []refusalCase{
		{
			name:    "set in the order",
			content: orderWith(`{"type":"set","name":"inline","sources":[]}`),
			want: Error{
				Kind: Unsupported, Path: "/resolutionOrder/0", Detail: "inline sets and modifiers",
			},
		},
		{
			name:    "file in the order",
			content: orderWith(`{"$ref":"base.json"}`),
			want: Error{
				Kind:   Unsupported,
				Path:   "/resolutionOrder/0",
				Detail: "file in the order",
			},
		},
		{
			name:    "two files in the order",
			content: orderWith(`{"$ref":"base.json"},{"$ref":"other.json"}`),
			want: Error{
				Kind: Unsupported, Path: "/resolutionOrder/0", Detail: "file in the order",
			},
		},
		{
			name:    "part of a modifier in the order",
			content: orderWith(`{"$ref":"#/modifiers/shared/contexts/dark"}`),
			want:    Error{Kind: Unsupported, Path: "/resolutionOrder/0", Detail: "pointer"},
		},
		{
			name:    "set after a modifier",
			content: orderWith(`{"$ref":"#/modifiers/shared"},{"$ref":"#/sets/base"}`),
			want: Error{
				Kind: Unsupported, Path: "/resolutionOrder/1", Detail: "set after a modifier",
			},
		},
		{
			name: "set the order does not name",
			content: documentWith(
				`"base":{"sources":[]},"unused":{"sources":[]}`,
				``,
				`{"$ref":"#/sets/base"}`,
			),
			want: Error{
				Kind: Unsupported, Path: "/sets/unused", Detail: "set outside the order",
			},
		},
		{
			name: "modifier the order does not name",
			content: documentWith(
				`"base":{"sources":[]}`,
				`"theme":{"contexts":{"dark":[],"light":[]}}`,
				`{"$ref":"#/sets/base"}`,
			),
			want: Error{
				Kind: Unsupported, Path: "/modifiers/theme", Detail: "modifier outside the order",
			},
		},
	}
}

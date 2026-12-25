# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The ninth list of written faults: for each test that alone.py still found seen whole by
another, once the runs that a panic cut were asked again. Written before any of them ran. Two such
tests have none, since each is the plain case of the test that covers it: the whole sheet and the
whole file of the views."""

from written import PRIMITIVE, T, signed
from written6 import AGAIN, VALUES, VIEWST, skip

DTCG, OPEN, RESOLVE = (
    f"internal/dtcg/{name}.go" for name in ("dtcg", "open", "resolve")
)
CHECK = "\terr := checkDeclaredOnce(document.sets)\n"
STRINGS = ("text", OPEN, '\t"slices"\n)', '\t"slices"\n\t"strings"\n)')


def sort(first, second):
    return [
        (
            "text",
            OPEN,
            CHECK,
            f"\tslices.SortFunc(document.modifiers, func(one, two modifier) int {{\n\t\treturn strings.Compare({first}.name, {second}.name)\n\t}})\n\n{CHECK}",
        ),
        STRINGS,
    ]


FAULTS = [
    (
        "Q56",
        "TestWriteKeepsAValueThatOneViewAloneChanges",
        "the last context is not compared with the default one",
        False,
        [
            (
                "text",
                VALUES,
                "\t\tfor _, shown := range contexts {\n\t\t\tif shown[name] != contexts[base][name] {",
                "\t\tnames := slices.Sorted(maps.Keys(contexts))\n\t\tfor _, context := range names[:len(names)-1] {\n\t\t\tif contexts[context][name] != contexts[base][name] {",
            )
        ],
    ),
    (
        "Q57",
        "TestChooseSharesNothingBetweenTwoInputs",
        "two choices share the list of their files",
        False,
        [
            (
                "text",
                DTCG,
                "files := slices.Clone(document.sets)",
                "files := document.sets",
            )
        ],
    ),
    (
        "Q58",
        "TestDeclaredReadsFilesFromTheFolderOfTheDocument",
        "the files are sought beside the module, not beside the document",
        False,
        [
            (
                "text",
                OPEN,
                "names = append(names, reader.locate(named.file))",
                "names = append(names, path.Clean(named.file))",
            ),
            ("text", OPEN, '\t"io/fs"\n', '\t"io/fs"\n\t"path"\n'),
        ],
    ),
    (
        "Q59",
        "TestLoadNamesStructureBeforeWhatIsUnsupported",
        "a modifier of one context waits its turn with what is unsupported",
        False,
        [
            (
                "text",
                "internal/dtcg/decode.go",
                "cmp.Compare(turn(left.Kind), turn(right.Kind))",
                "cmp.Compare(late(left.Kind), late(right.Kind))",
            ),
            (
                "text",
                "internal/dtcg/decode.go",
                "func decode(content []byte, target any) *Error {",
                "func late(kind Kind) int {\n\tif kind == ContextCount {\n\t\treturn turn(Unsupported)\n\t}\n\n\treturn turn(kind)\n}\n\nfunc decode(content []byte, target any) *Error {",
            ),
        ],
    ),
    (
        "Q60",
        "TestModifiersFollowTheOrderAndHoldTheirOwnContexts",
        "a modifier does not say its default",
        False,
        [("text", DTCG, "\t\t\tDefault:  declared.fallback,\n", "")],
    ),
    (
        "Q61",
        "TestResolveAppliesModifiersInOrder",
        "the modifiers apply by their names, the last first",
        False,
        sort("two", "one"),
    ),
    (
        "Q62",
        "TestResolveAppliesModifiersInOrder",
        "the modifiers apply by their names",
        False,
        sort("one", "two"),
    ),
    (
        "Q63",
        "TestResolveFollowsAliasesAfterTheMerge",
        "a name that leads to another name is refused",
        False,
        [
            (
                "text",
                RESOLVE,
                "current = link{file: next.file, path: current.target, target: next.token.Alias}",
                "return declaredToken{}, &Error{Kind: MissingTarget, File: next.file, Path: current.target, Detail: next.token.Alias}",
            )
        ],
    ),
    (
        "Q64",
        "TestResolveGivesTheSameTokensTwice",
        "the tokens of a choice are kept, and shared",
        False,
        [
            (
                "text",
                DTCG,
                "\tfiles, err := document.choose(input)\n",
                '\tkey := fmt.Sprintf("%p %v", document, input)\n\tif known, found := kept.Load(key); found {\n\t\treturn known.([]Token), nil\n\t}\n\n\tfiles, err := document.choose(input)\n',
            ),
            (
                "text",
                DTCG,
                "\t\ttokens = append(tokens, token)\n\t}\n\n\treturn tokens, nil",
                "\t\ttokens = append(tokens, token)\n\t}\n\n\tkept.Store(key, tokens)\n\n\treturn tokens, nil",
            ),
            (
                "text",
                DTCG,
                "// Document is a resolver document",
                "var kept sync.Map\n\n// Document is a resolver document",
            ),
            (
                "text",
                DTCG,
                '\t"io/fs"\n\t"os"\n\t"slices"\n',
                '\t"fmt"\n\t"io/fs"\n\t"os"\n\t"slices"\n\t"sync"\n',
            ),
        ],
    ),
    (
        "Q65",
        "TestResolveKeepsTheExtensionsOfEachToken",
        "a token takes the extensions of the one it names",
        False,
        [
            (
                "text",
                RESOLVE,
                "\ttoken.Value = named.token.Value\n",
                "\ttoken.Value = named.token.Value\n\tif token.Extensions == nil {\n\t\ttoken.Extensions = named.token.Extensions\n\t}\n",
            )
        ],
    ),
    (
        "Q66",
        "TestResolveLaysLastFileOfContextOnTop",
        "a context gives its first file alone",
        False,
        [
            (
                "text",
                DTCG,
                "files = append(files, chosen...)",
                "files = append(files, chosen[:min(1, len(chosen))]...)",
            )
        ],
    ),
    (
        "Q67",
        "TestResolveReplacesWholeTokenInContext",
        "a token of a context keeps the description it covers",
        False,
        [
            (
                "text",
                RESOLVE,
                "\t\tmaps.Copy(merged, file.tokens)\n",
                '\t\tfor path, token := range file.tokens {\n\t\t\tif token.token.Description == "" {\n\t\t\t\ttoken.token.Description = merged[path].token.Description\n\t\t\t}\n\n\t\t\tmerged[path] = token\n\t\t}\n',
            ),
            ("text", RESOLVE, '\t"maps"\n', ""),
        ],
    ),
    (
        "Q68",
        "TestResolveTakesDeclaredDefault",
        "the default of a modifier is not taken",
        False,
        [
            (
                "text",
                DTCG,
                "\t\t\tcontext = declared.fallback\n",
                '\t\t\tcontext = ""\n',
            )
        ],
    ),
    (
        "Q69",
        "TestChromaticStepsKeepToTheBrand",
        "a red is more vivid than Signal Violet; signed in each table",
        True,
        [
            (
                "json",
                PRIMITIVE,
                ["primitive", "chromatic", "27", "47", "$value", "components"],
                [0.47, 0.18, 27],
            ),
            signed(
                '"primitive.chromatic.27.47":  {Lightness: 0.47, Chroma: 0.1, Hue: 27}',
                '"primitive.chromatic.27.47":  {Lightness: 0.47, Chroma: 0.18, Hue: 27}',
            ),
            skip(VIEWST, "TestSignedColorsHaveTheirSignedHex"),
            *AGAIN,
        ],
    ),
]

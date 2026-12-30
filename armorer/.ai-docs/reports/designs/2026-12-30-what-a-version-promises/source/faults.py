# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE = pathlib.Path(__file__).resolve().parent
CODE = ["./internal/dtcg", "./internal/css", "./internal/views", "./internal/roles"]
CODE += ["./cmd/generate"]
SCHEMA = ["./tokens", "-run", "Schema|Views"]
FAULTS = [
    (
        "reader takes any $deprecated",
        "internal/dtcg/tokens.go",
        "if node.has(memberDeprecated) && !node.isOldName() {",
        "if false && !node.isOldName() {",
    ),
    (
        "no alias asked",
        "internal/dtcg/tokens.go",
        "return isAlias && strings",
        "return (isAlias || true) && strings",
    ),
    (
        "words not read",
        "internal/dtcg/tokens.go",
        (
            "return isAlias && strings.Contains(words, \"{\"+strings.TrimSuffix(targe"
            "t, \".\"+memberRoot)+\"}\")"
        ),
        "_ = strings.Contains(words, target)\n\treturn isAlias",
    ),
    (
        "words without braces",
        "internal/dtcg/tokens.go",
        "\"{\"+strings.TrimSuffix(target, \".\"+memberRoot)+\"}\"",
        "strings.TrimSuffix(target, \".\"+memberRoot)",
    ),
    (
        "opening brace alone",
        "internal/dtcg/tokens.go",
        "\".\"+memberRoot)+\"}\"",
        "\".\"+memberRoot)",
    ),
    (
        "closing brace alone",
        "internal/dtcg/tokens.go",
        "\"{\"+strings.TrimSuffix(target",
        "strings.TrimSuffix(target",
    ),
    (
        "root kept in words",
        "internal/dtcg/tokens.go",
        "strings.TrimSuffix(target, \".\"+memberRoot)",
        "strings.TrimSuffix(target, \"\")",
    ),
    (
        "words not kept",
        "internal/dtcg/read.go",
        "declared.token.Deprecated, _ = readString(node.members[memberDeprecated])",
        "",
    ),
    (
        "alias of an old name",
        "internal/dtcg/resolve.go",
        "if next.token.Deprecated != \"\" {",
        "if false {",
    ),
    (
        "roles list old names",
        "cmd/generate/main.go",
        "file == rolesName && token.Deprecated != \"\"",
        "false",
    ),
    (
        "every file drops old names",
        "cmd/generate/main.go",
        "file == rolesName && token.Deprecated != \"\"",
        "token.Deprecated != \"\"",
    ),
    (
        "views: no member",
        "internal/views/views.go",
        "if len(deprecated) > 0 {",
        "if len(deprecated) > 9 {",
    ),
    (
        "views: always a member",
        "internal/views/views.go",
        "if len(deprecated) > 0 {",
        "if len(deprecated) >= 0 {",
    ),
    (
        "views: every token old",
        "internal/views/views.go",
        "\t\t\tif token.Deprecated != \"\" {",
        "\t\t\tif true {",
    ),
    (
        "views: root in the name",
        "internal/views/views.go",
        "deprecated[strings.TrimSuffix(token.Path, root)]",
        "deprecated[token.Path]",
    ),
    (
        "views: no form for an old name",
        "internal/views/views.go",
        "\t\tif token.Deprecated != \"\" {\n\t\t\ttokens[",
        "\t\tif false {\n\t\t\ttokens[",
    ),
    (
        "views: root of the old",
        "internal/views/views.go",
        "tokens[strings.TrimSuffix(token.Path, root)] = tokens",
        "tokens[token.Path] = tokens",
    ),
    (
        "views: root of the new",
        "internal/views/views.go",
        "= tokens[strings.TrimSuffix(token.Alias, root)]",
        "= tokens[token.Alias]",
    ),
    (
        "main: no check",
        "cmd/generate/main.go",
        "\terr = checkOldNames(permutations)\n\tif err != nil {",
        "\terr = checkOldNames(permutations)\n\tif err != nil && false {",
    ),
    (
        "main: absent target asked too",
        "cmd/generate/main.go",
        "if isThere && standing[old]",
        "if (isThere || true) && standing[old]",
    ),
    (
        "main: only presence",
        "cmd/generate/main.go",
        "if isThere && standing[old] != named[old] {",
        "if _, here := standing[old]; isThere && !here {",
    ),
    (
        "css: old names stay tokens",
        "internal/css/old.go",
        "if token.Deprecated == \"\" {",
        "if true {",
    ),
    (
        "css: styles as properties",
        "internal/css/old.go",
        "isStyle {",
        "isStyle && false {",
    ),
    (
        "css: same property twice",
        "internal/css/old.go",
        "from != into && ",
        "",
    ),
    (
        "css: once for each view",
        "internal/css/old.go",
        " && !slices.Contains(old[into], from)",
        "",
    ),
    (
        "css: unsorted",
        "internal/css/old.go",
        "\t\tslices.Sort(old[into])\n",
        "",
    ),
    (
        "css: collision with its own",
        "internal/css/css.go",
        "if token.Deprecated != \"\" {",
        "if false {",
    ),
    (
        "css: collisions unchecked",
        "internal/css/old.go",
        "\t\terr := checkProperties(permutation.Tokens, paths)\n\t\tif err != nil {",
        "\t\terr := checkProperties(permutation.Tokens, paths)\n\t\tif err != nil && false {",
    ),
    (
        "css: reads unchecked",
        "internal/css/old.go",
        "if len(old[name]) > 0 {",
        "if false {",
    ),
    (
        "css: ground may be old",
        "internal/css/css.go",
        "append(styles.inks(), property(sheet.Ground), property(sheet.Ink))",
        "append(styles.inks(), property(sheet.Ink))",
    ),
    (
        "css: ink may be old",
        "internal/css/css.go",
        "append(styles.inks(), property(sheet.Ground), property(sheet.Ink))",
        "append(styles.inks(), property(sheet.Ground))",
    ),
    (
        "css: ink of a style may be old",
        "internal/css/css.go",
        "append(styles.inks(), property(sheet.Ground), property(sheet.Ink))",
        "[]string{property(sheet.Ground), property(sheet.Ink)}",
    ),
    (
        "css: no old class",
        "internal/css/css.go",
        "own.Rules[index].Selector = old.selector(written.Selector)",
        "",
    ),
    (
        "css: no old length",
        "internal/css/css.go",
        "own.Rules[index].Values = old.beside(written.Values)",
        "",
    ),
    (
        "css: no old role on the root",
        "internal/css/css.go",
        "old.beside(contexts[sheet.Default].declarations())",
        "contexts[sheet.Default].declarations()",
    ),
    (
        "css: no old role on paper",
        "internal/css/css.go",
        "old.beside(printed)",
        "printed",
    ),
    (
        "css: no old role in a section",
        "internal/css/css.go",
        "sections[index].Roles = old.beside(own.Roles)",
        "sections[index].Roles = own.Roles",
    ),
    (
        "schema: no member",
        "tokens/armorer.views.schema.json",
        "\"deprecated\": {",
        "\"deprecatet\": {",
    ),
    (
        "schema: any name",
        "tokens/armorer.views.schema.json",
        "\"^(color|type)(\\\\.[a-z0-9]+)+$\": {\n          \"minLength\"",
        "\"^.\": {\n          \"minLength\"",
    ),
    (
        "schema: empty words",
        "tokens/armorer.views.schema.json",
        "\"minLength\": 1,\n          \"type\"",
        "\"type\"",
    ),
    (
        "schema: words not a text",
        "tokens/armorer.views.schema.json",
        "\"minLength\": 1,\n          \"type\": \"string\"\n",
        "\"minLength\": 1\n",
    ),
    (
        "schema: empty member",
        "tokens/armorer.views.schema.json",
        "\"minProperties\": 1,\n      \"patternProperties\": {\n        \"^(color|type)",
        "\"patternProperties\": {\n        \"^(color|type)",
    ),
    (
        "schema: a list",
        "tokens/armorer.views.schema.json",
        "      },\n      \"type\": \"object\"\n    },\n    \"description\": {",
        "      }\n    },\n    \"description\": {",
    ),
    (
        "schema: required",
        "tokens/armorer.views.schema.json",
        "  \"required\": [\n    \"$schema\",\n    \"description\",\n    \"views\"\n  ]",
        (
            "  \"required\": [\n"
            "    \"$schema\",\n"
            "    \"deprecated\",\n"
            "    \"description\",\n"
            "    \"views\"\n"
            "  ]"
        ),
    ),
]


def failed(folder, tests):
    ran = subprocess.run(
        ["go", "test", "-buildvcs=false", "-timeout", "60s", *tests],
        cwd=folder, capture_output=True, text=True, check=False,
    )
    named = sorted(set(re.findall(r"^--- FAIL: (\w+)", ran.stdout, re.M)))
    if ran.returncode and not named:
        return ["NO TEST NAMED, " + (ran.stdout + ran.stderr)[-300:]]
    return named


def seed(scratch, index):
    name, file, before, after = FAULTS[index]
    folder = scratch / f"fault-{index}"
    shutil.rmtree(folder, ignore_errors=True)
    shutil.copytree(scratch / "draft", folder)
    text = (folder / file).read_text()
    if text.count(before) != 1:
        return f"{index} {name}: NOT SEEDED"
    (folder / file).write_text(text.replace(before, after))
    named = failed(folder, SCHEMA if file.startswith("tokens/") else CODE)
    shutil.rmtree(folder)
    return f"{index} {name}: {', '.join(named) or 'SURVIVES'}"


def main():
    module, scratch = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    first, last = (int(name) for name in sys.argv[3:5])
    draft = scratch / "draft"
    shutil.rmtree(draft, ignore_errors=True)
    shutil.copytree(module, draft, ignore=shutil.ignore_patterns(".*", "node_modules"))
    with (SOURCE / "draft.diff").open() as patch:
        subprocess.run(
            ["git", "apply", "--unidiff-zero", "-"], cwd=draft, stdin=patch, check=True
        )
    already = failed(draft, CODE) + failed(draft, SCHEMA)
    if already:
        sys.exit(f"red with no fault: {', '.join(already)}")
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        for line in pool.map(lambda index: seed(scratch, index), range(first, last)):
            print(line, flush=True)


main()

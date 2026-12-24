# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import subprocess, shutil, sys, json, re
from concurrent.futures import ThreadPoolExecutor

BASE, SRC, T = sys.argv[1:]


def sub(p, a, b, n=1):
    def f(d):
        q = d + "/" + p
        s = open(q).read()
        assert a in s, (p, a[:60])
        open(q, "w").write(s.replace(a, b, n))

    return f


def js(p, fn):
    def f(d):
        q = d + "/" + p
        o = json.load(open(q))
        fn(o)
        open(q, "w").write(json.dumps(o, indent=2, ensure_ascii=False) + "\n")

    return f


SH = "tokens/medium/sheet.tokens.json"
RE = "tokens/armorer.resolver.json"
TM = "internal/css/sheet.css.tmpl"
GO = "internal/css/css.go"
MA = "cmd/generate/main.go"
st = lambda o: o["color"]["state"]


def setv(n, k, v):
    return js(SH, lambda o: st(o)[n].__setitem__(k, v))


block = open(SRC + "/" + TM).read()
i = block.index("  @media print {\n    :root\n")
j = block.index("  :root,\n  [data-{{ .Theme }}],")
B = block[i:j]
F = {
    "error left out": js(SH, lambda o: st(o).pop("error")),
    "info left out": js(SH, lambda o: st(o).pop("info")),
    "warning from a primitive": setv(
        "warning", "$value", "{primitive.neutral.20}"
    ),
    "success from the secondary ink": setv(
        "success", "$value", "{color.text.secondary}"
    ),
    "error description taken away": js(
        SH, lambda o: st(o)["error"].pop("$description")
    ),
    "a fifth role on the sheet": js(
        SH,
        lambda o: (
            st(o)
            and o["color"].__setitem__(
                "focus",
                {
                    "ring": {
                        "$description": "x",
                        "$value": "{color.text.primary}",
                    }
                },
            )
        ),
    ),
    "sheet names no file": js(
        RE,
        lambda o: o["modifiers"]["medium"]["contexts"].__setitem__("sheet", []),
    ),
    "medium before context": js(
        RE, lambda o: o["resolutionOrder"].insert(2, o["resolutionOrder"].pop())
    ),
    "sheet by default": js(
        RE, lambda o: o["modifiers"]["medium"].__setitem__("default", "sheet")
    ),
    "no default medium": js(
        RE, lambda o: o["modifiers"]["medium"].pop("default")
    ),
    "medium with no description": js(
        RE, lambda o: o["modifiers"]["medium"].pop("description")
    ),
    "a third medium": js(
        RE,
        lambda o: o["modifiers"]["medium"]["contexts"].__setitem__("slide", []),
    ),
    "schema of contrast without medium": js(
        "tokens/contrast.schema.json",
        lambda o: o["properties"]["rules"]["items"]["properties"]["when"][
            "items"
        ]["properties"].pop("medium"),
    ),
    "block taken away": sub(TM, B, ""),
    "block for the screen": sub(
        TM, "  @media print {\n    :root\n", "  @media screen {\n    :root\n"
    ),
    "block for all media": sub(
        TM, "  @media print {\n    :root\n", "  @media all {\n    :root\n"
    ),
    "no :root": sub(
        TM,
        "    :root\n{{- range .Sections }},\n    [",
        "{{- range .Sections }}\n    [",
    ),
    "no section": sub(
        TM,
        '    :root\n{{- range .Sections }},\n    [data-{{ $.Context }}="{{ .Context }}"]\n{{- end }} {',
        "    :root {",
    ),
    "block in the layer of the theme": lambda d: (
        sub(TM, B, "")(d),
        sub(
            TM,
            "{{- range .Sections }}\n\n  [data",
            B.rstrip() + "\n{{- range .Sections }}\n\n  [data",
        )(d),
    ),
    "block before the section": lambda d: (
        sub(TM, B, "")(d),
        sub(
            TM,
            "@layer {{ .Layer }}.{{ .Context }} {\n",
            "@layer {{ .Layer }}.{{ .Context }} {\n" + B,
        )(d),
    ),
    "block !important": sub(
        TM,
        "      {{ .Name }}: {{ .Value }};",
        "      {{ .Name }}: {{ .Value }} !important;",
    ),
    "paper is the screen": sub(MA, 'Paper:  "sheet"', 'Paper:  "wide"'),
    "paper misnamed": sub(MA, 'Paper:  "sheet"', 'Paper:  "paper"'),
    "the name of the source not compared": sub(
        GO, " && shown[name].Alias == screen[name].Alias", ""
    ),
    "the color not compared": sub(
        GO, "sameColor(shown[name], screen[name]) && ", ""
    ),
    "a source out of the sheet taken": sub(
        GO,
        "if _, found := shown[origin]; !found {",
        "if _, found := shown[origin]; !found && false {",
    ),
    "other roles in one view taken": sub(
        GO,
        "if !slices.Equal(roles, printed[0]) {",
        "if !slices.Equal(roles, printed[0]) && false {",
    ),
    "contexts of paper not compared": sub(
        GO,
        "if !slices.Equal(contexts, slices.Sorted(maps.Keys(screen))) {",
        "if false {",
    ),
    "tokens of paper not compared": sub(
        GO, "if !slices.Equal(names, screen.names()) {", "if false {"
    ),
    "paper not checked": sub(
        GO,
        "[]string{sheet.Screen, sheet.Paper} {\n\t\terr",
        "[]string{sheet.Screen} {\n\t\terr",
    ),
    "medium not checked": sub(
        GO, "medium != sheet.Screen && medium != sheet.Paper", "false"
    ),
    "the root kept in a name": sub(
        GO, 'strings.TrimSuffix(path, root), "."', 'path, "."'
    ),
    "medium first": js(
        RE, lambda o: o["resolutionOrder"].insert(1, o["resolutionOrder"].pop())
    ),
    "no change taken": sub(GO, "if len(roles) == 0 {", "if false {"),
    "readme without warning": sub("README.md", "`--color-state-warning`, ", ""),
    "readme without the bullet": sub(
        "README.md", "- The four states, ", "- States, "
    ),
    "readme with one more": sub(
        "README.md",
        "- The four states, ",
        "- The four states, `--color-focus-ring`, ",
    ),
    "changelog without medium": sub(
        "CHANGELOG.md", "- The choice `medium`", "- The choice"
    ),
    "every section": sub(
        TM,
        '    :root\n{{- range .Sections }},\n    [data-{{ $.Context }}="{{ .Context }}"]\n{{- end }} {',
        "    :root,\n    [data-{{ .Context }}] {",
    ),
    "outside any layer": lambda d: (
        sub(TM, B, "")(d),
        open(d + "/" + TM, "a").write("\n" + B),
    ),
    "own: the words of the sheet reversed": setv(
        "error", "$description", "The error on a sheet, in its own red."
    ),
    "own: the words of medium reversed": js(
        RE,
        lambda o: o["modifiers"]["medium"].__setitem__(
            "description",
            "What the view is read on: a slide, where every state keeps its color.",
        ),
    ),
    "own: error through info": setv("error", "$value", "{color.state.info}"),
    "own: the enum of the schema without sheet": js(
        "tokens/contrast.schema.json",
        lambda o: o["properties"]["rules"]["items"]["properties"]["when"][
            "items"
        ]["properties"]["medium"].__setitem__("enum", ["wide"]),
    ),
    "own: the default of any modifier": sub(
        MA, "if modifier.Name == name {", "if true {"
    ),
    "own: the rule under no forced colours": sub(
        TM,
        "  @media print {\n    :root\n",
        "  @media print and (forced-colors: none) {\n    :root\n",
    ),
    "own: the rule on each theme": sub(
        TM,
        "    :root\n{{- range .Sections }},\n    [",
        "    :root,\n    [data-{{ .Theme }}]\n{{- range .Sections }},\n    [",
    ),
    "own: the readme says a state you set is lost": sub(
        "README.md", "prints as you set it", "prints in the ink"
    ),
    "own: the changelog says secondary": sub(
        "CHANGELOG.md",
        "ink of the text, `color.text.primary`",
        "ink of the text, `color.text.secondary`",
    ),
    "stale sheet": None,
    "control": lambda d: None,
}

F.pop("control")
F.pop("stale sheet")
CT = "tokens/contrast.schema.json"
F |= {
    "n: a missing default taken": sub(GO, 'sheet.Screen == "" || ', ""),
    "n: the paper as default taken": sub(
        GO, " || sheet.Screen == sheet.Paper {", " {"
    ),
    "n: the refusal of the default gone": sub(
        GO,
        'if sheet.Screen == "" || sheet.Screen == sheet.Paper {',
        "if false {",
    ),
    "n: the default refused after the medium": lambda d: move(d),
    "n: words of the default": sub(
        GO, "its default is %q, not a screen", "its default is %q, not a medium"
    ),
    "n: words of a medium misnamed": sub(
        GO, "%s %s: neither %s nor %s", "%s %s: not %s nor %s"
    ),
    "n: words of the three choices": sub(
        GO, "%v: not one %s, one %s and one %s", "%v: not one %s, %s and %s"
    ),
    "n: theme not asked": sub(
        GO,
        "[]string{sheet.Theme, sheet.Context, sheet.Medium}",
        "[]string{sheet.Context, sheet.Medium}",
    ),
    "n: context not asked": sub(
        GO,
        "[]string{sheet.Theme, sheet.Context, sheet.Medium}",
        "[]string{sheet.Theme, sheet.Medium}",
    ),
    "n: medium not asked": sub(
        GO,
        "[]string{sheet.Theme, sheet.Context, sheet.Medium}",
        "[]string{sheet.Theme, sheet.Context}",
    ),
    "n: a fourth choice taken": sub(GO, "len(input) != 3", "len(input) < 3"),
    "n: number of choices not asked": sub(GO, " || len(input) != 3", ""),
    "n: only the screen is a medium": sub(
        GO,
        "medium != sheet.Screen && medium != sheet.Paper",
        "medium != sheet.Screen",
    ),
    "n: only paper is a medium": sub(
        GO,
        "medium != sheet.Screen && medium != sheet.Paper",
        "medium != sheet.Paper",
    ),
    "n: medium not named in a refusal": sub(
        GO, 'fmt.Errorf("on %s: %w", medium, err)', 'fmt.Errorf("%w", err)'
    ),
    "n: screen not checked": sub(
        GO,
        "[]string{sheet.Screen, sheet.Paper} {\n\t\terr",
        "[]string{sheet.Paper} {\n\t\terr",
    ),
    "n: paper checked first": sub(
        GO,
        "[]string{sheet.Screen, sheet.Paper} {\n\t\terr",
        "[]string{sheet.Paper, sheet.Screen} {\n\t\terr",
    ),
    "n: light alone on paper": sub(
        GO,
        "for _, theme := range []string{light, dark} {\n\t\t\troles, err",
        "for _, theme := range []string{light} {\n\t\t\troles, err",
    ),
    "n: dark alone on paper": sub(
        GO,
        "for _, theme := range []string{light, dark} {\n\t\t\troles, err",
        "for _, theme := range []string{dark} {\n\t\t\troles, err",
    ),
    "n: only lightness compared": sub(
        GO,
        "return token.Color == other.Color",
        "return token.Color.Lightness == other.Color.Lightness",
    ),
    "n: every color the same": sub(
        GO, "return token.Color == other.Color", "return true"
    ),
    "n: words, no other role": sub(
        GO, "takes its color from no other role", "takes its color from no role"
    ),
    "n: words, no role changes": sub(
        GO, '"no role changes: %w"', '"nothing changes: %w"'
    ),
    "n: words, other tokens": sub(
        GO, "other tokens than on screen", "other tokens"
    ),
    "n: words, other contexts": sub(
        GO, "other contexts on paper than on screen", "other contexts on paper"
    ),
    "n: words, other roles": sub(GO, "changes other roles", "changes others"),
    "n: words of ErrPaper": sub(
        GO, "no form for it on paper", "no form on paper"
    ),
    "n: the color in place of its source": sub(
        GO, '"var(" + origin + ")"', "oklch(shown[name].Color)"
    ),
    "n: another name for medium": sub(
        MA, 'mediumName  = "medium"', 'mediumName  = "media"'
    ),
    "n: the screen written by hand": sub(
        MA, "Screen: defaultOf(document, mediumName)", 'Screen: "wide"'
    ),
    "n: the screen from the context": sub(
        MA,
        "Screen: defaultOf(document, mediumName)",
        "Screen: defaultOf(document, contextName)",
    ),
    "n: enum without wide": sub(
        CT, '"sheet",\n                    "wide"', '"sheet"'
    ),
    "n: enum with slide": sub(
        CT,
        '"sheet",\n                    "wide"',
        '"sheet",\n                    "slide",\n                    "wide"',
    ),
    "n: enum without words": sub(
        CT, '"description": "What the view is read on.",\n', ""
    ),
    "n: sheet with no type": js(SH, lambda o: o["color"].pop("$type")),
    "n: sheet with no schema": js(SH, lambda o: o.pop("$schema")),
    "n: warning with no words": js(
        SH, lambda o: st(o)["warning"].pop("$description")
    ),
    "n: error in the ink for titles": setv(
        "error", "$value", "{color.text.display}"
    ),
    "n: info in the ink of actions, the same color": setv(
        "info", "$value", "{color.action.primary}"
    ),
    "n: a sixth color word on the sheet": setv(
        "info", "$description", "Information on a sheet, in blue."
    ),
    "n: another file for the sheet": js(
        RE,
        lambda o: o["modifiers"]["medium"]["contexts"].__setitem__(
            "sheet", [{"$ref": "context/brand.tokens.json"}]
        ),
    ),
    "n: wide names the sheet too": js(
        RE,
        lambda o: o["modifiers"]["medium"]["contexts"].__setitem__(
            "wide", [{"$ref": "medium/sheet.tokens.json"}]
        ),
    ),
    "n: wide renamed": lambda d: (
        sub(RE, '"wide": []', '"window": []')(d),
        sub(RE, '"default": "wide"', '"default": "window"')(d),
    ),
    "n: sheet renamed": sub(RE, '"sheet": [', '"paper": ['),
    "n: readme, an edge still says it": sub(
        "README.md",
        "An edge alone no longer\n  says it",
        "An edge alone still\n  says it",
    ),
    "n: readme, another ink": sub(
        "README.md",
        "That ink is the `--color-text-primary`",
        "That ink is the `--color-text-secondary`",
    ),
    "n: readme, an ink that does not exist": sub(
        "README.md",
        "That ink is the `--color-text-primary`",
        "That ink is the `--color-text-ink`",
    ),
    "n: readme, print left out": sub(
        "README.md",
        "gives it to the states too, inside `@media print`",
        "gives it to the states too",
    ),
    "n: readme, another phrase": sub(
        "README.md", "print in the ink of the text", "print in colour"
    ),
    "stale sheet": None,
    "control": lambda d: None,
}


def move(d):
    q = d + "/" + GO
    s = open(q).read()
    a = s.index('\tif sheet.Screen == "" ||')
    b = s.index("\tif medium := input[sheet.Medium]")
    c = s.index("\treturn checkName(input[sheet.Context])")
    open(q, "w").write(s[:a] + s[b:c] + s[a:b] + s[c:])


F["n: words, other roles"] = sub(
    GO, "%s, %s changes other roles", "%s, %s changes others"
)
F["n: readme, the ink line gone"] = sub(
    "README.md", "- That ink is the", "- The ink is the"
)


def one(k):
    d = f"{T}/w{list(F).index(k)}"
    shutil.rmtree(d, ignore_errors=True)
    shutil.copytree(SRC, d)
    regen = ""
    if k == "stale sheet":
        shutil.copy(
            BASE + "/tokens/generated/armorer.css",
            d + "/tokens/generated/armorer.css",
        )
        r = subprocess.run(
            [
                "mise",
                "exec",
                "--",
                "sh",
                "-c",
                "go run ./cmd/generate tokens generated/armorer.css | cmp -s - tokens/generated/armorer.css",
            ],
            cwd=d,
        )
        regen = "generate:check " + ("sees it" if r.returncode else "blind")
    else:
        F[k](d)
        r = subprocess.run(
            [
                "mise",
                "exec",
                "--",
                "go",
                "run",
                "./cmd/generate",
                "tokens",
                "generated/armorer.css",
            ],
            cwd=d,
            capture_output=True,
            text=True,
        )
        if r.returncode:
            regen = (
                "generator refuses: " + r.stderr.strip().splitlines()[0][:150]
            )
        else:
            same = r.stdout == open(d + "/tokens/generated/armorer.css").read()
            regen = "sheet unchanged" if same else "sheet changed"
            open(d + "/tokens/generated/armorer.css", "w").write(r.stdout)
    r = subprocess.run(
        [
            "mise",
            "exec",
            "--",
            "go",
            "test",
            "./internal/css",
            "./cmd/generate",
            "./tokens",
        ],
        cwd=d,
        capture_output=True,
        text=True,
    )
    fails = sorted(set(re.findall(r"^--- FAIL: (\w+)", r.stdout, re.M)))
    if r.returncode and not fails:
        fails = [(r.stdout + r.stderr)[-200:]]
    shutil.rmtree(d, ignore_errors=True)
    return k, regen, fails


with ThreadPoolExecutor(8) as p:
    for k, g, f in p.map(one, F):
        print(f"{k:40} | {g} | {', '.join(f) or 'NO TEST'}", flush=True)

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


with ThreadPoolExecutor(6) as p:
    for k, g, f in p.map(one, F):
        print(f"{k:40} | {g} | {', '.join(f) or 'NO TEST'}", flush=True)

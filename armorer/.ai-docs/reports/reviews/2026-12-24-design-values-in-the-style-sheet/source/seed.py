# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed faults in the draft of the writer, one at a time, and say which test catches each.

Written by critic B. Beside this file it wants `values`, the default branch with values.diff
laid on it, and one folder above, `in`, a program that runs a command in a folder with the
pinned tools: in FOLDER COMMAND.
"""

import subprocess, shutil, os

C = os.path.dirname(os.path.abspath(__file__))
I = C + "/../in"
W = C + "/mut"
if os.path.exists(W):
    shutil.rmtree(W)
shutil.copytree(C + "/values", W, symlinks=True)
V = "internal/css/values.go"
S = "internal/css/css.go"
T = "internal/css/sheet.css.tmpl"
M = "cmd/generate/main.go"
F = [
    ("wrong op <=", V, "(width < ", "(width <= "),
    (
        "own compares to home only: all placed written to every context",
        V,
        "base[value.Name] == value.Value",
        "false",
    ),
    (
        "isPlaced only looks at current media (always first)",
        V,
        "for _, contexts := range held {\n\t\tfor _, shown",
        'for name2, contexts := range held {\n\t\tif name2 == "leaf" { continue }\n\t\tfor _, shown',
    ),
    (
        "isPlaced ignores screen",
        V,
        "for _, contexts := range held {\n\t\tfor _, shown",
        'for name2, contexts := range held {\n\t\tif name2 == "glass" { continue }\n\t\tfor _, shown',
    ),
    (
        "isPlaced ignores narrow",
        V,
        "for _, contexts := range held {\n\t\tfor _, shown",
        'for name2, contexts := range held {\n\t\tif name2 == "slit" { continue }\n\t\tfor _, shown',
    ),
    (
        "changed looks at default context only",
        V,
        "for context, shown := range held[medium] {",
        'for context, shown := range held[medium] {\n\t\tif context != "home" { continue }',
    ),
    (
        "changed looks at non-default only",
        V,
        "for context, shown := range held[medium] {",
        'for context, shown := range held[medium] {\n\t\tif context == "home" { continue }',
    ),
    (
        "changed looks at cave only",
        V,
        "for context, shown := range held[medium] {",
        'for context, shown := range held[medium] {\n\t\tif context != "cave" { continue }',
    ),
    (
        "width: check only screen",
        V,
        'if shown[name] == "" || shown[name] != width',
        'if medium == sheet.Screen && (shown[name] == "" || shown[name] != width)',
    ),
    (
        "width: empty allowed",
        V,
        'if shown[name] == "" || shown[name] != width',
        "if shown[name] != width",
    ),
    (
        "width: not checked in contexts",
        V,
        'if shown[name] == "" || shown[name] != width',
        'if context == "home" && (shown[name] == "" || shown[name] != width)',
    ),
    ("float precision 6", V, "'f', -1, 64", "'g', 6, 64"),
    ("float precision 3 decimals", V, "'f', -1, 64", "'f', 2, 64"),
    (
        "theme check only on screen",
        V,
        "if found && !maps.Equal(other, shown)",
        "if medium == sheet.Screen && found && !maps.Equal(other, shown)",
    ),
    (
        "theme check only home",
        V,
        "if found && !maps.Equal(other, shown)",
        "if context == sheet.Default && found && !maps.Equal(other, shown)",
    ),
    (
        "compare skips non-default ctx",
        V,
        "name := held[medium][context].differs(held[screen][base])",
        "if context != base { continue }\n\t\t\tname := held[medium][context].differs(held[screen][base])",
    ),
    (
        "compare skips screen",
        V,
        "name := held[medium][context].differs(held[screen][base])",
        "if medium == screen { continue }\n\t\t\tname := held[medium][context].differs(held[screen][base])",
    ),
    (
        "paper: order paper before narrow",
        V,
        "return []string{sheet.Screen, sheet.Narrow, sheet.Paper}",
        "return []string{sheet.Screen, sheet.Paper, sheet.Narrow}",
    ),
    (
        "narrow colours check on light only? removed",
        S,
        'sheet.Narrow != "" && !reflect',
        "false && !reflect",
    ),
    (
        "checkName dropped for values",
        V,
        "err := checkName(path)",
        'err := checkName("a")',
    ),
    (
        "trim root dropped",
        V,
        "strings.TrimSuffix(token.Path, root)",
        "token.Path",
    ),
    (
        "rootless values: property without trim",
        V,
        "path := strings.TrimSuffix(token.Path, root)\n\n\t\terr",
        "path := token.Path\n\n\t\terr",
    ),
    (
        "views lists the sheet's",
        M,
        "resolveRoles(dir, viewsName)",
        "resolveRoles(dir, sheetName)",
    ),
    (
        "sheet lists the views'",
        M,
        "resolveRoles(dir, sheetName)",
        "resolveRoles(dir, viewsName)",
    ),
    (
        "prefix->contains",
        M,
        "strings.HasPrefix(path, group)",
        "strings.Contains(path, group)",
    ),
    (
        "prefix trimmed (primitive w/o dot)",
        M,
        'primitivePrefix  = "primitive."',
        'primitivePrefix  = "prim"',
    ),
    (
        "isUndrawn drop slide",
        M,
        "[]string{coverName, slideName}, permutation",
        "[]string{coverName}, permutation",
    ),
    (
        "duplicate property unseen: last wins (as is)",
        V,
        "shown[property(path)] = text(token.Value)",
        'if shown[property(path)] == "" { shown[property(path)] = text(token.Value) }',
    ),
    ("strokestyle always dashed", V, "return string(value)", 'return "dashed"'),
    (
        "unit always px on paper? unit dropped",
        V,
        "+ string(value.Unit)",
        '+ "rem"',
    ),
    ("print rule lacks blank/closing", T, "  {{ . }} {", "  {{ . }}  {"),
    (
        "narrow default drawn w/out narrow",
        V,
        'if sheet.Narrow == "" {\n\t\treturn []string',
        "if false {\n\t\treturn []string",
    ),
]
for n, f, a, b in F:
    p = W + "/" + f
    o = open(C + "/values/" + f).read()
    if a not in o:
        print("NOMATCH", n)
        continue
    open(p, "w").write(o.replace(a, b, 1))
    r = subprocess.run(
        [I, W, "go", "test", "./internal/css", "./cmd/generate", "./tokens"],
        capture_output=True,
        text=True,
    )
    out = r.stdout + r.stderr
    st = (
        "SURVIVES"
        if r.returncode == 0
        else (
            "BUILD"
            if "build failed" in out
            else "caught "
            + ",".join(
                sorted(
                    {
                        l.split()[2]
                        for l in out.splitlines()
                        if l.startswith("--- FAIL")
                    }
                )
            )
        )
    )
    print(st, "|", n)
    if st == "BUILD":
        print(out[:300])
    open(p, "w").write(o)

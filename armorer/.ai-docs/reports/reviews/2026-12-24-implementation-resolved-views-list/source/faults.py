# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in copies of the armorer folder, and say which tests fail.

python3 -I faults.py FOLDER, the armorer folder of a scratch copy with the draft applied and
its files generated. The pinned go is the first on PATH.
"""

import json, os, queue, re, shutil, subprocess, sys, tempfile, threading

base = os.path.abspath(sys.argv[1])
env = dict(os.environ)

S = "tokens/armorer.views.schema.json"
W = "internal/views/views.go"
C = "cmd/generate/main.go"
R = "README.md"
M = [
    (
        "writer: no refusal of an input twice",
        W,
        "return maps.Equal(shown.Input, permutation.Input)",
        "return maps.Equal(shown.Input, permutation.Input) && false",
    ),
    (
        "writer: refuses two inputs with one mode",
        W,
        "return maps.Equal(shown.Input, permutation.Input)",
        'return maps.Equal(shown.Input, permutation.Input) || shown.Input["mode"] == permutation.Input["mode"]',
    ),
    (
        "writer: a length is skipped",
        W,
        'return nil, fmt.Errorf("%s in %v holds %w", name, permutation.Input, ErrColor)',
        "continue",
    ),
    (
        "writer: a color out of sRGB is skipped",
        W,
        'return nil, fmt.Errorf("%s in %v: %w", name, permutation.Input, ErrGamut)',
        "continue",
    ),
    (
        "writer: $root kept",
        W,
        'strings.TrimSuffix(token.Path, ".$root")',
        'strings.TrimSuffix(token.Path, ".$roots")',
    ),
    ("writer: srgb as space", W, 'ColorSpace: "oklch"', 'ColorSpace: "srgb"'),
    (
        "writer: hue and chroma swapped",
        W,
        "exact.Chroma, exact.Hue",
        "exact.Hue, exact.Chroma",
    ),
    ("writer: input named choice", W, 'json:"input"', 'json:"choice"'),
    ("writer: tokens named colors", W, 'json:"tokens"', 'json:"colors"'),
    ("writer: one tab of indent", W, 'WithIndent("  ")', 'WithIndent("\\t")'),
    ("writer: no end of line", W, "append(value, '\\n')", "value"),
    (
        "writer: no order",
        W,
        "jsontext.SpaceAfterColon(true)",
        "jsontext.SpaceAfterColon(true), jsontext.ReorderRawObjects(false)",
    ),
    (
        "writer: last view lost",
        W,
        '"views": views,',
        '"views": views[:len(views)-1],',
    ),
    (
        "command: medium dropped from the input",
        C,
        "	file := views.File{",
        "	for index := range permutations {\n\t\tdelete(permutations[index].Input, mediumName)\n\t}\n\n	file := views.File{",
    ),
    (
        "command: only the screen",
        C,
        "	file := views.File{",
        '	permutations = slices.DeleteFunc(permutations, func(one dtcg.Permutation) bool { return one.Input[mediumName] == "sheet" })\n\n	file := views.File{',
    ),
    (
        "command: views in reverse",
        C,
        "	file := views.File{",
        "	slices.Reverse(permutations)\n\n	file := views.File{",
    ),
    (
        "command: the first view twice under another name",
        C,
        "	file := views.File{",
        '	permutations = append(permutations, dtcg.Permutation{Input: dtcg.Input{themeName: "dark", contextName: "brand", mediumName: "print"}, Tokens: permutations[0].Tokens})\n\n	file := views.File{',
    ),
    (
        "command: another schema",
        C,
        "../armorer.views.schema.json",
        "armorer.views.schema.json",
    ),
    (
        "command: another description",
        C,
        "from the tokens: never",
        "from tokens: never",
    ),
]
M += [
    (
        "writer: message of a length without its view",
        W,
        '%s in %v holds %w", name, permutation.Input, ErrColor',
        '%s holds %w", name, ErrColor',
    ),
    (
        "writer: message of the gamut without its view",
        W,
        '%s in %v: %w", name, permutation.Input, ErrGamut',
        '%s: %w", name, ErrGamut',
    ),
    (
        "writer: message of twice without its view",
        W,
        '"%v: %w", permutation.Input, ErrTwice',
        '"%w", ErrTwice',
    ),
    (
        "writer: a wrong value named gamut",
        W,
        "permutation.Input, ErrColor)",
        "permutation.Input, ErrGamut)",
    ),
    ("writer: words of ErrTwice", W, '"given twice"', '"given two times"'),
    (
        "writer: words of ErrColor",
        W,
        '"a value that is no color"',
        '"no color"',
    ),
]


def sch(n, f):
    M.append(("schema: " + n, S, f, None))


V = lambda s: s["properties"]["views"]
I = lambda s: V(s)["items"]["properties"]["input"]
T = lambda s: V(s)["items"]["properties"]["tokens"]
K = lambda s: s["definitions"]["color"]["properties"]


def dele(g, k):
    return lambda s: g(s).pop(k)


def setv(g, k, v):
    return lambda s: g(s).__setitem__(k, v)


top = lambda s: s
it = lambda s: V(s)["items"]
for g, n, ks in (
    (top, "file", ["additionalProperties", "required", "type"]),
    (V, "views", ["minItems", "uniqueItems", "type"]),
    (it, "view", ["additionalProperties", "required", "type"]),
    (I, "input", ["additionalProperties", "required", "type"]),
    (
        T,
        "tokens",
        ["minProperties", "propertyNames", "additionalProperties", "type"],
    ),
    (
        lambda s: s["definitions"]["color"],
        "color",
        ["additionalProperties", "required", "type"],
    ),
):
    for k in ks:
        sch(f"{n} without {k}", dele(g, k))
sch("a number of views", setv(V, "maxItems", 11))
for c, vs in (
    ("theme", ["dark", "light"]),
    ("context", ["brand", "evidence", "product"]),
    ("medium", ["cover", "sheet", "slide", "wide"]),
):
    sch(
        f"{c} takes any text",
        dele(lambda s, c=c: I(s)["properties"][c], "enum"),
    )
    sch(
        f"{c} takes narrow too",
        lambda s, c=c: I(s)["properties"][c]["enum"].append("narrow"),
    )
    sch(f"{c} not required", lambda s, c=c: I(s)["required"].remove(c))
sch("input not required", lambda s: it(s)["required"].remove("input"))
sch("tokens not required", lambda s: it(s)["required"].remove("tokens"))
sch(
    "a chroma of 0.5 at most",
    lambda s: K(s)["components"]["items"][1].__setitem__("maximum", 0.5),
)
sch(
    "names of four parts",
    lambda s: T(s)["propertyNames"].__setitem__(
        "pattern", "^color(\\.[a-z0-9]+){1,4}$"
    ),
)
sch(
    "radians",
    lambda s: K(s)["components"]["items"][2].__setitem__(
        "description", "The hue, in radians."
    ),
)
sch(
    "from white to black",
    lambda s: K(s)["components"]["items"][0].__setitem__(
        "description", "The lightness, from white to black."
    ),
)
for g, c, a, b in (
    (I, "theme", "always light", "always dark"),
    (I, "theme", " On a sheet, always light.", ""),
    (
        I,
        "theme",
        "reader, then the preference of the system",
        "system, then the preference of the reader",
    ),
    (I, "theme", "then light", "then dark"),
    (I, "context", "evidence", "product"),
    (I, "context", " or carries the brand", ""),
    (I, "context", "is a product or ", ""),
    (I, "medium", "take sheet", "take wide"),
    (I, "medium", "slide takes slide", "slide takes wide"),
    (I, "medium", ", its PDF too", ""),
    (I, "medium", "a page that is printed or ", ""),
    (I, "medium", " and a cover takes cover", ""),
):

    def f(s, g=g, c=c, a=a, b=b):
        d = g(s)["properties"][c]
        assert a in d["description"]
        d["description"] = d["description"].replace(a, b, 1)

    sch(f"words of {c}: {a!r} to {b!r}", f)
for a, b in (
    ("always light", "always dark"),
    (" On a sheet, always light.", ""),
    ("then light", "then dark"),
    ("Take evidence", "Take product"),
    ("take sheet", "take wide"),
    (", its PDF too", ""),
    (" and a cover takes cover", ""),
    ("A slide takes slide", "A slide takes wide"),
    ("a page that is printed or ", ""),
    ("cover takes cover, their PDF too", "cover takes cover"),
    ("whole `input`, never", "`input`, or"),
    ("take those, and none of the\n  file", "take the\n  file"),
    ("in their dark form", "in their light form"),
    ("| `components` |", "| `values` |"),
    ("| `hex` |", "| `HEX` |"),
    ("in OKLCH: lightness, chroma", "in OKLCH: chroma, lightness"),
    (
        '"context": "product", "medium": "wide"',
        '"context": "product", "medium": "window"',
    ),
    ("`color.state.error` in the view", "`color.state.errors` in the view"),
    ("`#EABFB9`", "`#EABFB8`"),
    ("](tokens/context/)", "](tokens/contexts/)"),
    ("](tokens/armorer.views.schema.json)", "](tokens/views.schema.json)"),
    ("](CHANGELOG.md)", "](CHANGES.md)"),
    ("](#on-paper)", "](#in-print)"),
    ("may differ tomorrow", "are one"),
    ("It may still\n  change", "It will not\n  change"),
):
    M.append((f"README: {a!r} to {b!r}"[:100], R, ("sec", a), b))
canvases = "[]string{coverName, paperName, slideName}"
M += [
    ("filter: " + n, C, a, b)
    for n, a, b in (
        (
            "no measure stays on a cover",
            canvases,
            "[]string{paperName, slideName}",
        ),
        ("on a sheet", canvases, "[]string{coverName, slideName}"),
        ("on a slide", canvases, "[]string{coverName, paperName}"),
        (
            "measures left out in a window too",
            canvases,
            '[]string{coverName, paperName, slideName, "wide"}',
        ),
        (
            "measures left out on every medium",
            "isMeasure && isCanvas",
            "isMeasure && (isCanvas || true)",
        ),
        (
            "all of a canvas left out",
            "isMeasure && isCanvas",
            "isCanvas && (isMeasure || true)",
        ),
        (
            "the layout stays",
            'strings.HasPrefix(path, "layout.") || strings',
            "strings",
        ),
        ("the marks stay", ' || strings.HasPrefix(path, "mark.")', ""),
        (
            "every name with mark left out",
            'strings.HasPrefix(path, "mark.")',
            'strings.Contains(path, "mark.")',
        ),
        (
            "every name with layout left out",
            'strings.HasPrefix(path, "layout.")',
            'strings.HasPrefix(path, "l")',
        ),
        (
            "the primitives stay",
            "strings.HasPrefix(path, primitivePrefix) || ",
            "",
        ),
        (
            "every name that starts with p left out",
            'primitivePrefix  = "primitive."',
            'primitivePrefix  = "p"',
        ),
        (
            "almost the name of the primitives left out",
            'primitivePrefix  = "primitive."',
            'primitivePrefix  = "primitive"',
        ),
        (
            "the sheet draws a slide",
            "[]string{coverName, slideName}",
            "[]string{coverName}",
        ),
        (
            "the sheet draws a cover",
            "[]string{coverName, slideName}",
            "[]string{slideName}",
        ),
        (
            "the views lose the canvases",
            "	file := views.File{",
            "	permutations = slices.DeleteFunc(permutations, isUndrawn)\n\n	file := views.File{",
        ),
        (
            "an error of the roles dropped",
            '		return nil, nil, fmt.Errorf("resolve the tokens: %w", err)',
            "		return document, permutations, nil",
        ),
        (
            "an error of the document dropped",
            'return nil, nil, fmt.Errorf("load the tokens: %w", err)',
            "return document, nil, nil",
        ),
        (
            "an error of the views unnamed",
            'fmt.Errorf("write the views: %w", err)',
            "err",
        ),
    )
]
M += [
    (
        "trial 1: what is no color leaves a canvas in silence",
        C,
        "	return strings.HasPrefix(path, primitivePrefix)",
        '	if slices.Contains([]string{coverName, slideName}, medium) {\n\t\treturn !strings.HasPrefix(path, "color.")\n\t}\n\n	return strings.HasPrefix(path, primitivePrefix)',
    ),
    (
        "trial 4: the space of the HEX too",
        S,
        "The space of the components.",
        "The space of the components and of the HEX.",
    ),
    (
        "trial 5: a hyphen in a name",
        S,
        "^color(\\\\.[a-z0-9]+)+$",
        "^color(\\\\.[a-z0-9-]+)+$",
    ),
    (
        "trial 6: a canvas in the colors of a sheet",
        "tokens/armorer.resolver.json",
        "in the colours of a window",
        "in the colours of a sheet",
    ),
    (
        "trial 7: the exact color is the HEX",
        R,
        ("sec", "| `hex` | The same colour"),
        "| `hex` | The exact colour",
    ),
    (
        "trial 7: the components are the rounded color",
        R,
        ("sec", "| `components` | The exact colour"),
        "| `components` | The same colour",
    ),
    (
        "trial 8: another theme and its HEX",
        R,
        ("sec", '"theme": "dark"}`, `#EABFB9`'),
        '"theme": "light"}`, `#8A423B`',
    ),
    (
        "trial 9: another folder",
        R,
        ("sec", "[`tokens/theme/`](tokens/theme/)"),
        "[`tokens/medium/`](tokens/medium/)",
    ),
]
EDITS = [
    (R, "where the reader forces", "where the reader does not force"),
    (R, "Two views that are equal today\nmay differ tomorrow.", ""),
    (R, "holds here too", "does not hold here"),
    (
        R,
        "Some roles are for one size or weight of text alone",
        "Every role is for any size and weight of text",
    ),
    (R, "context and medium, the `input`", "and context, the `input`"),
    (R, "On a sheet, take those of the file.", ""),
    (
        R,
        "The file holds the colours alone, today.",
        "The file holds every token.",
    ),
    (
        S,
        "by its whole input, never by its place in the list",
        "by its place in the list",
    ),
    (
        S,
        "One view for each choice of theme, context and medium.",
        "One view for each theme.",
    ),
    (S, "The color of each role, by its name.", "The color of each primitive."),
    (S, "The exact color", "The rounded color"),
    (S, "Today the colors alone", "Every token"),
    (
        "tokens/armorer.resolver.json",
        "On a sheet, always light",
        "On a sheet, the theme of the reader",
    ),
]
for p, a, b in EDITS:
    x = open(base + "/" + p, encoding="utf-8").read()
    if x.count(a) == 1:
        M.append(
            (f"words of {os.path.basename(p)}: {a!r} to {b!r}"[:120], p, a, b)
        )
    else:
        print("not in this draft:", a)
q = queue.Queue()
[q.put(m) for m in enumerate(M)]
out = {}


def work(k):
    d = tempfile.mkdtemp(prefix="faults-")
    shutil.copytree(base, d + "/armorer")
    os.mkdir(d + "/tmp")
    e = dict(env, TMPDIR=d + "/tmp")
    while True:
        try:
            n, (name, p, a, b) = q.get_nowait()
        except queue.Empty:
            shutil.rmtree(d)
            return
        f = f"{d}/armorer/{p}"
        old = open(f, encoding="utf-8").read()
        if callable(a):
            s = json.loads(old)
            a(s)
            new = json.dumps(s, indent=2) + "\n"
        elif isinstance(a, tuple):
            i = old.index("## Colours outside a web page")
            sec = old[i:]
            assert sec.count(a[1]) == 1, (name, sec.count(a[1]))
            new = old[:i] + sec.replace(a[1], b)
        else:
            assert old.count(a) == 1, (name, old.count(a))
            new = old.replace(a, b)
        assert new != old, name
        open(f, "w", encoding="utf-8").write(new)
        cwd = f"{d}/armorer"
        stale = None
        if p in (W, C):
            g = subprocess.run(
                [
                    "go",
                    "run",
                    "-buildvcs=false",
                    "./cmd/generate",
                    "tokens",
                    "generated/armorer.views.json",
                ],
                cwd=cwd,
                env=e,
                capture_output=True,
                text=True,
                stdin=subprocess.DEVNULL,
            )
            jf = cwd + "/tokens/generated/armorer.views.json"
            keep = open(jf).read()
            if g.returncode == 0:
                open(jf, "w").write(g.stdout)
                stale = keep
            elif (
                "undefined" in g.stderr
                or "imported and not used" in g.stderr
                or "declared and not used" in g.stderr
            ):
                out[n] = (name, "DOES NOT BUILD " + g.stderr[-200:])
                open(f, "w").write(old)
                continue
        r = subprocess.run(
            [
                "go",
                "test",
                "-buildvcs=false",
                "-skip",
                "TestBrowser",
                "./cmd/generate",
                "./internal/views",
                "./tokens",
            ],
            cwd=cwd,
            env=e,
            capture_output=True,
            text=True,
            stdin=subprocess.DEVNULL,
        )
        fails = sorted(
            {
                l.split()[2]
                for l in r.stdout.splitlines()
                if l.startswith("--- FAIL")
            }
        )
        out[n] = (
            name,
            ", ".join(fails)
            if fails
            else (
                "SURVIVED"
                if r.returncode == 0
                else "OTHER " + (r.stdout + r.stderr)[-300:]
            ),
        )
        open(f, "w", encoding="utf-8").write(old)
        if stale is not None:
            open(jf, "w").write(stale)


b = subprocess.run(
    [
        "go",
        "test",
        "-buildvcs=false",
        "-skip",
        "TestBrowser",
        "./cmd/generate",
        "./internal/views",
        "./tokens",
    ],
    cwd=base,
    env=env,
    capture_output=True,
    text=True,
    stdin=subprocess.DEVNULL,
)
assert b.returncode == 0, b.stdout[-1500:] + b.stderr[-500:]
ts = [threading.Thread(target=work, args=(k,)) for k in range(8)]
[t.start() for t in ts]
[t.join() for t in ts]
for n in sorted(out):
    print(f"{out[n][0]:<70.70} | {out[n][1]}")
print(
    len(M), "faults", sum("SURVIVED" in v[1] for v in out.values()), "survived"
)

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a copy of armorer/, and say which tests fail.

mise exec -- /usr/bin/python3 -I <this file> . [START OF A NAME ...], from armorer/.
The first 58 are those of the design, with their text brought to the code as built.
"""

import json, os, re, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

SRC = sys.argv[1]


def j(p, f):
    def go(r):
        q = r + "/" + p
        d = json.load(open(q))
        f(d)
        json.dump(d, open(q, "w"), indent=2)

    return go


def t(p, a, b, n=1):
    def go(r):
        q = r + "/" + p
        s = open(q).read()
        assert a in s, (p, a)
        open(q, "w").write(s.replace(a, b, n))

    return go


def both(*fs):
    def go(r):
        for f in fs:
            f(r)

    return go


L = "tokens/medium/%s.tokens.json"
F = {}


def value(m, g, *path, v=1):
    def f(d):
        n = d[g]
        for k in path:
            n = n[k]
        n["$value"]["value"] += v

    return j(L % m, f)


for m in ("slide", "cover", "sheet"):
    for g, *p in (
        ("layout", "canvas", "width"),
        ("layout", "canvas", "height"),
        ("layout", "margin"),
        ("layout", "thing"),
        ("mark", "node"),
        ("mark", "ring"),
        ("mark", "tie"),
    ):
        F[f"value {m} {g}.{'.'.join(p)} +1"] = value(m, g, *p)


def drop(m):
    return j(L % m, lambda d: d["mark"].pop("ring"))


F["cover forgets mark.ring"] = drop("cover")
F["node of the slide and its row both 36"] = both(
    value("slide", "mark", "node", v=12),
    t("tokens/tokens_test.go", '"mark.node": 24', '"mark.node": 36'),
)
F["margin of the sheet and its row both 60"] = both(
    value("sheet", "layout", "margin", v=10),
    t("tokens/tokens_test.go", '"layout.margin": 50', '"layout.margin": 60'),
)
F["tie of the cover and its row both 4"] = both(
    value("cover", "mark", "tie", v=1),
    t("tokens/tokens_test.go", '"mark.tie": 3', '"mark.tie": 4'),
)
F["height of the slide and its row both 1200"] = both(
    j(
        L % "slide",
        lambda d: d["layout"]["canvas"]["height"]["$value"].update(value=1200),
    ),
    t(
        "tokens/tokens_test.go",
        '"layout.canvas.height": 1080',
        '"layout.canvas.height": 1200',
    ),
)
F["ring of the slide and its row both 13"] = both(
    value("slide", "mark", "ring", v=10),
    t("tokens/tokens_test.go", '"mark.ring": 3', '"mark.ring": 13'),
)
F["unit rem"] = j(
    L % "slide", lambda d: d["mark"]["tie"]["$value"].update(unit="rem")
)
F["unit left out"] = j(
    L % "slide", lambda d: d["mark"]["tie"]["$value"].pop("unit")
)
F["value left out"] = j(
    L % "slide", lambda d: d["mark"]["tie"]["$value"].pop("value")
)
F["value empty"] = j(
    L % "slide", lambda d: d["mark"]["tie"].update({"$value": {}})
)
F["type left out"] = j(L % "slide", lambda d: d["mark"].pop("$type"))
F["type is color"] = j(
    L % "slide", lambda d: d["mark"].update({"$type": "color"})
)
F["description left out"] = j(
    L % "slide", lambda d: d["mark"]["tie"].pop("$description")
)
F["description of the cover drifts"] = j(
    L % "cover",
    lambda d: d["mark"]["tie"].update({"$description": "Another thing."}),
)
F["empty file"] = lambda r: open(r + "/" + L % "slide", "w").write("{}")
F["file of no bytes"] = lambda r: open(r + "/" + L % "slide", "w").close()
F["file gone"] = lambda r: os.remove(r + "/" + L % "slide")
F["file not named by the document"] = j(
    "tokens/armorer.resolver.json",
    lambda d: d["modifiers"]["medium"]["contexts"].update(slide=[]),
)
F["cover takes the file of the slide"] = j(
    "tokens/armorer.resolver.json",
    lambda d: d["modifiers"]["medium"]["contexts"].update(
        cover=[{"$ref": "medium/slide.tokens.json"}]
    ),
)
F["the measures in every window"] = j(
    "tokens/armorer.resolver.json",
    lambda d: d["modifiers"]["medium"]["contexts"].update(
        wide=[{"$ref": "medium/slide.tokens.json"}]
    ),
)
F["no slide"] = both(
    j(
        "tokens/armorer.resolver.json",
        lambda d: d["modifiers"]["medium"]["contexts"].pop("slide"),
    ),
    lambda r: os.remove(r + "/" + L % "slide"),
)
F["a medium of another name"] = j(
    "tokens/armorer.resolver.json",
    lambda d: d["modifiers"]["medium"]["contexts"].update(narrow=[]),
)
F["a second file of the sheet with the same node"] = both(
    lambda r: json.dump(
        {
            "$schema": "https://www.designtokens.org/schemas/2025.10/format.json",
            "mark": {
                "$type": "dimension",
                "node": {
                    "$description": "The node that closes a claim that holds, its ring included.",
                    "$value": {"unit": "px", "value": 12},
                },
            },
        },
        open(r + "/tokens/medium/sheet.mark.layout.tokens.json", "w"),
    ),
    j(
        "tokens/armorer.resolver.json",
        lambda d: d["modifiers"]["medium"]["contexts"]["sheet"].append(
            {"$ref": "medium/sheet.mark.layout.tokens.json"}
        ),
    ),
)
F["a colour in the file of the slide"] = j(
    L % "slide",
    lambda d: d.update(
        color={
            "$type": "color",
            "state": {
                "error": {"$description": "x", "$value": "{color.text.primary}"}
            },
        }
    ),
)
F["an eighth measure"] = j(
    L % "slide",
    lambda d: d["layout"].update(
        gutter={"$description": "x", "$value": {"unit": "px", "value": 72}}
    ),
)
F["changelog without mark.tie"] = t(
    "CHANGELOG.md", "`mark.ring`, `mark.tie`", "`mark.ring`"
)
F["changelog with a name that is none"] = t(
    "CHANGELOG.md", "`mark.tie`", "`mark.tie`, `mark.step`"
)
F["schema of the pairs without cover"] = t(
    "tokens/contrast.schema.json", '"cover",', ""
)
F["generator keeps cover and slide"] = t(
    "cmd/generate/main.go", '[]string{"cover", "slide"}', "[]string{}"
)
F["generator keeps the measures"] = t(
    "cmd/generate/main.go",
    "isMeasure && medium == paperName",
    'isMeasure && medium == "none"',
)
F["refusal without the view"] = t(
    "internal/dtcg/permutations.go",
    'fmt.Errorf("%v: %w", input, err)',
    'fmt.Errorf("%w", err)',
)
F["the height left out of a cover"] = j(
    L % "cover", lambda d: d["layout"]["canvas"].pop("height")
)
F["generator keeps mark"] = t(
    "cmd/generate/main.go", ' || strings.HasPrefix(path, "mark.")', ""
)
F["css takes a token with no colour, generator keeps the measures"] = both(
    t(
        "cmd/generate/main.go",
        "isMeasure && medium == paperName",
        'isMeasure && medium == "none"',
    ),
    t("internal/css/css.go", "if !isColor {", "if !isColor && false {"),
)
F["css takes a token with no colour"] = t(
    "internal/css/css.go", "if !isColor {", "if !isColor && false {"
)
F["description of the sheet empty"] = j(
    L % "sheet", lambda d: d["mark"]["tie"].update({"$description": ""})
)
F["the slide paints the states, its row too"] = both(
    j(
        L % "slide",
        lambda d: d.update(
            color={
                "$type": "color",
                "state": {
                    "error": {
                        "$description": "x",
                        "$value": "{color.text.primary}",
                    }
                },
            }
        ),
    ),
    t(
        "tokens/tokens_test.go",
        """	for path, pixels := range signed""",
        """	if shown.medium == "slide" {
		tokens["color.state.error"] = dtcg.Token{Path: "color.state.error", Alias: "color.text.primary", Value: tokens["color.text.primary"].Value}
	}

	for path, pixels := range signed""",
    ),
)


def run(item):
    i, (name, f) = item
    r = os.path.join(tempfile.mkdtemp(), str(i))
    shutil.copytree(
        SRC,
        r,
        ignore=shutil.ignore_patterns(
            ".ai-docs", ".claude", ".agents", ".codex", "fonts"
        ),
    )
    try:
        f(r)
        o = subprocess.run(
            [
                "go",
                "test",
                "./internal/css",
                "./internal/dtcg",
                "./internal/contrast",
                "./cmd/...",
                "./tokens",
            ],
            cwd=r,
            capture_output=True,
            text=True,
        )
        hit = sorted(set(re.findall(r"^--- FAIL: (\w+)", o.stdout, re.M)))
        if o.returncode and not hit:
            hit = ["?? " + (o.stdout + o.stderr)[-300:]]
    finally:
        shutil.rmtree(os.path.dirname(r), ignore_errors=True)
    return name, hit


G = "cmd/generate/main.go"


def g(name, a, b):
    F["G " + name] = t(G, a, b)


g("cover drawn", '[]string{"cover", "slide"}', '[]string{"slide"}')
g("slide drawn", '[]string{"cover", "slide"}', '[]string{"cover"}')
g(
    "sheet undrawn",
    '[]string{"cover", "slide"}',
    '[]string{"cover", "sheet", "slide"}',
)
g(
    "wide undrawn",
    '[]string{"cover", "slide"}',
    '[]string{"cover", "slide", "wide"}',
)
g(
    "narrow undrawn",
    '[]string{"cover", "slide"}',
    '[]string{"cover", "narrow", "slide"}',
)
g("no layout", 'strings.HasPrefix(path, "layout.") || ', "")
g("layouts", '"layout."', '"layouts."')
g("marks", '"mark."', '"marks."')
g("primitive kept", '"primitive."', '"primitives."')
g(
    "measures dropped everywhere",
    "isMeasure && medium == paperName",
    "isMeasure",
)
g("measures dropped but on paper", "medium == paperName", "medium != paperName")
g(
    "paper alone drops all",
    "isMeasure && medium == paperName",
    "(isMeasure || medium == paperName)",
)
g("paper is wide", 'paperName    = "sheet"', 'paperName    = "wide"')
g(
    "any group left out on paper",
    'isMeasure := strings.HasPrefix(path, "layout.") || strings.HasPrefix(path, "mark.")',
    'isMeasure := !strings.HasPrefix(path, "color.")',
)
g(
    "a size left out too",
    'strings.HasPrefix(path, "layout.") || ',
    'strings.HasPrefix(path, "layout.") || strings.HasPrefix(path, "size.") || ',
)
P = "internal/dtcg/permutations.go"
F["P no cause"] = t(P, '"%v: %w"', '"%v: %v"')
F["P cause first"] = t(
    P, 'fmt.Errorf("%v: %w", input, err)', 'fmt.Errorf("%w: %v", err, input)'
)
F["P no space"] = t(P, '"%v: %w"', '"%v:%w"')
F["P tokens beside the refusal"] = t(
    P, "return nil, fmt", "return permutations, fmt"
)
C = "tokens/contrast.schema.json"
F["C no slide"] = t(C, '"slide",', "")
F["C narrow"] = t(C, '"cover",', '"cover", "narrow",')
R = "tokens/armorer.resolver.json"


def ctx(f):
    return j(R, lambda d: f(d["modifiers"]["medium"]["contexts"]))


F["R cover empty"] = ctx(lambda c: c.update(cover=[]))
F["R sheet empty"] = ctx(lambda c: c.update(sheet=[]))
F["R slide and cover swapped"] = ctx(
    lambda c: c.update(cover=c["slide"], slide=c["cover"])
)
F["R default slide"] = j(
    R, lambda d: d["modifiers"]["medium"].update(default="slide")
)
F["R medium with no description"] = j(
    R, lambda d: d["modifiers"]["medium"].pop("description")
)
F["R a file twice for a cover"] = ctx(
    lambda c: c["cover"].append(c["cover"][0])
)
F["R the slide before the cover"] = ctx(
    lambda c: c["cover"].insert(0, c["slide"][0])
)
F["R the file of a slide has another name"] = both(
    lambda r: os.rename(
        r + "/tokens/medium/slide.tokens.json",
        r + "/tokens/medium/deck.tokens.json",
    ),
    t(R, "medium/slide.tokens.json", "medium/deck.tokens.json"),
)
NAMES = (
    ("layout", "canvas", "width"),
    ("layout", "canvas", "height"),
    ("layout", "margin"),
    ("layout", "thing"),
    ("mark", "node"),
    ("mark", "ring"),
    ("mark", "tie"),
)


def node(d, p):
    for k in p:
        d = d[k]
    return d


def shared(m, p):
    def go(r):
        q = r + "/" + L % m
        d = json.load(open(q))
        tok = node(d, p)
        node(d, p[:-1]).pop(p[-1])
        if not node(d, p[:-1]):
            node(d, p[:-2]).pop(p[-2])
        json.dump(d, open(q, "w"))
        prim = r + "/tokens/primitive.tokens.json"
        e = json.load(open(prim))
        cur = e
        for k in p[:-1]:
            cur = cur.setdefault(k, {})
        e[p[0]]["$type"] = "dimension"
        cur[p[-1]] = tok
        json.dump(e, open(prim, "w"))

    return go


for m in ("slide", "cover", "sheet"):
    for p in NAMES:
        n = ".".join(p)
        F[f"D {m} {n} -1"] = value(m, *p, v=-1)
        F[f"D {m} {n} +0.5"] = value(m, *p, v=0.5)
        F[f"D {m} {n} comes from a file of every medium"] = shared(m, p)
        F[f"D {m} {n} drifts in words"] = j(
            L % m,
            lambda d, p=p: node(d, p).update(
                {"$description": "Another thing."}
            ),
        )
        F[f"D {m} {n} is gone"] = j(
            L % m, lambda d, p=p: node(d, p[:-1]).pop(p[-1])
        )
F["D the cover paints a state"] = j(
    L % "cover",
    lambda d: d.update(
        color={
            "$type": "color",
            "state": {
                "info": {"$description": "x", "$value": "{color.state.error}"}
            },
        }
    ),
)
F["D a new colour role on the slide alone"] = j(
    L % "slide",
    lambda d: d.update(
        color={
            "$type": "color",
            "state": {
                "idle": {"$description": "x", "$value": "{color.text.primary}"}
            },
        }
    ),
)
F["D a word names a measure that is none"] = both(
    *[
        j(
            L % m,
            lambda d: d["mark"]["tie"].update(
                {"$description": "As wide as layout.gutter."}
            ),
        )
        for m in ("slide", "cover", "sheet")
    ]
)
F["D a word names a mark that is none"] = both(
    *[
        j(
            L % m,
            lambda d: d["mark"]["tie"].update(
                {"$description": "As wide as mark.step."}
            ),
        )
        for m in ("slide", "cover", "sheet")
    ]
)
F["D a group typed token by token"] = j(
    L % "slide",
    lambda d: (
        d["mark"].pop("$type"),
        [
            d["mark"][k].update({"$type": "dimension"})
            for k in ("node", "ring", "tie")
        ],
    ),
)
F["D no $schema"] = j(L % "cover", lambda d: d.pop("$schema"))
F["D a primitive in the file of a slide"] = j(
    L % "slide",
    lambda d: d.update(
        primitive={
            "$type": "color",
            "brand": {
                "other": {
                    "$description": "x",
                    "$value": {
                        "colorSpace": "oklch",
                        "components": [0.5, 0, 0],
                    },
                }
            },
        }
    ),
)
F["D a measure in a theme"] = both(
    *[
        j(
            "tokens/theme/%s.tokens.json" % m,
            lambda d: d.update(
                layout={
                    "$type": "dimension",
                    "margin": {
                        "$description": "x",
                        "$value": {"unit": "px", "value": 1},
                    },
                }
            ),
        )
        for m in ("light", "dark")
    ]
)
H = "CHANGELOG.md"
for n in (
    "theme",
    "light",
    "dark",
    "context",
    "evidence",
    "product",
    "brand",
    "medium",
    "wide",
    "sheet",
    "slide",
    "cover",
):
    F[f"H {n} not named"] = t(H, "`" + n + "`", n)
for p in NAMES:
    n = ".".join(p)
    F[f"H {n} not named"] = t(H, "`" + n + "`", n)
    F[f"H {n} removed too"] = t(
        H, "\n### Changed\n", f"\n### Removed\n\n- `{n}`.\n\n### Changed\n"
    )
F["H speaks of a measure that never stood"] = t(
    H, "\n### Changed\n\n", "\n### Changed\n\n- `layout.gutter` is wider.\n"
)
F["T no cover among the views"] = t(
    "tokens/tokens_test.go",
    '"wide", "sheet", "slide", "cover"}',
    '"wide", "sheet", "slide"}',
)
F["T no brand among the views"] = t(
    "tokens/tokens_test.go",
    '"evidence", "product", "brand"} {\n\t\t\t\tshown',
    '"evidence", "product"} {\n\t\t\t\tshown',
)
F["D the width of A4 and its row 795"] = both(
    value("sheet", "layout", "canvas", "width"),
    t(
        "tokens/tokens_test.go",
        '"layout.canvas.width": 794',
        '"layout.canvas.width": 795',
    ),
)
F["D the height of A4 and its row 1122"] = both(
    value("sheet", "layout", "canvas", "height", v=-1),
    t(
        "tokens/tokens_test.go",
        '"layout.canvas.height": 1123',
        '"layout.canvas.height": 1122',
    ),
)
F["D the height of a cover and its row 631"] = both(
    value("cover", "layout", "canvas", "height"),
    t(
        "tokens/tokens_test.go",
        '"layout.canvas.height": 630',
        '"layout.canvas.height": 631',
    ),
)
g(
    "M1 layout left out of a window",
    """	isMeasure := strings.HasPrefix(path, "layout.") || strings.HasPrefix(path, "mark.")

	return strings.HasPrefix(path, "primitive.") || isMeasure && medium == paperName""",
    """	return strings.HasPrefix(path, "primitive.") || strings.HasPrefix(path, "layout.") ||
		strings.HasPrefix(path, "mark.") && medium == paperName""",
)
g("M2 layout without its dot", '"layout."', '"layout"')
g("M2 mark without its dot", '"mark."', '"mark"')
F["M3 the changelog forgets that the sheet has no measure"] = t(
    H, " The style sheet does not hold them yet:", ":"
)
F["M4 the values of two choices swapped"] = both(
    t(
        H,
        "`theme`: `light` or `dark`",
        "`theme`: `evidence`, `product` or `brand`",
    ),
    t(
        H,
        "`context`: `evidence`, `product` or `brand`",
        "`context`: `light` or `dark`",
    ),
)
F["M5 the old name of the document"] = t(
    R, '"name": "Armorer"', '"name": "Armorer colour"'
)
g("M6 paper is all that is not wide", "medium == paperName", 'medium != "wide"')
F["control: nothing changes"] = t("cmd/generate/main.go", "\n", "\n")

F["N a measure named after a medium, its row and its line too"] = both(
    j(L % "slide", lambda d: d["mark"].update(sheet=d["mark"].pop("tie"))),
    t(
        "tokens/tokens_test.go",
        '"mark.ring": 3, "mark.tie": 2',
        '"mark.ring": 3, "mark.sheet": 2',
    ),
    t(H, "`mark.tie`", "`mark.tie`, `mark.sheet`"),
)
D = "tokens/theme/dark.tokens.json"
LI = "tokens/theme/light.tokens.json"
for f in (
    "tokens/primitive.tokens.json",
    LI,
    D,
    "tokens/context/brand.tokens.json",
    "tokens/medium/sheet.tokens.json",
):
    F["O no type in " + f] = j(
        f,
        lambda d: next(
            v for k, v in d.items() if k in ("color", "primitive")
        ).pop("$type"),
    )
F["O a role in the primitives"] = j(
    "tokens/primitive.tokens.json",
    lambda d: d.update(
        color={
            "$type": "color",
            "text": {
                "other": {
                    "$description": "x",
                    "$value": "{primitive.brand.void}",
                }
            },
        }
    ),
)
F["O a primitive in Brand"] = j(
    "tokens/context/brand.tokens.json",
    lambda d: d.update(
        primitive={
            "$type": "color",
            "brand": {
                "other": {
                    "$description": "x",
                    "$value": {
                        "colorSpace": "oklch",
                        "components": [0.5, 0, 0],
                    },
                }
            },
        }
    ),
)
F["O a role of a hue"] = both(
    *[
        j(
            f,
            lambda d: d["color"]["text"].update(
                violet=d["color"]["text"]["display"]
            ),
        )
        for f in (LI, D)
    ]
)
F["O no words"] = j(
    LI, lambda d: d["color"]["text"]["display"].pop("$description")
)
F["O outside sRGB"] = j(
    "tokens/primitive.tokens.json",
    lambda d: d["primitive"]["chromatic"]["27"]["47"]["$value"].update(
        components=[0.47, 0.3, 27]
    ),
)
F["O a word names a role that is none"] = both(
    *[
        j(
            f,
            lambda d: d["color"]["text"]["display"].update(
                {"$description": "As color.text.other."}
            ),
        )
        for f in (LI, D)
    ]
)
F["O a role with no line"] = t(H, "`color.text.display`,", "")
F["O a line with no role"] = t(
    H, "`color.text.display`,", "`color.text.display`, `color.text.other`,"
)
F["O a role with no pair"] = j(
    "tokens/contrast.json",
    lambda d: d.update(
        rules=[r for r in d["rules"] if r["token"] != "color.text.placeholder"]
    ),
)
F["O a medium misnamed in the schema"] = t(C, '"wide"', '"wides"')
only = sys.argv[2:]
items = [
    (i, x)
    for i, x in enumerate(F.items())
    if not only or any(x[0].startswith(o) for o in only)
]
with ThreadPoolExecutor(6) as p:
    miss = 0
    for n, h in p.map(run, items):
        miss += not h
        print(
            "caught" if h else "MISSED",
            n,
            "->",
            ", ".join(h[:3] or ["nothing"])
            + (f" and {len(h) - 3} more" if len(h) > 3 else ""),
        )
print(len(items), "faults,", miss, "missed")

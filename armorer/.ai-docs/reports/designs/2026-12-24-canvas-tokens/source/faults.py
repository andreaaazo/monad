# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a copy of the prototype, and say which tests fail.

python3 faults.py FOLDER [NAME ...], where FOLDER is the armorer folder with the three diffs applied.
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
    "cmd/generate/main.go", '"layout.", "mark.", ', ""
)
F["refusal without the view"] = t(
    "internal/dtcg/permutations.go",
    'fmt.Errorf("%v: %w", input, err)',
    'fmt.Errorf("%w", err)',
)
F["the height left out of a cover"] = j(
    L % "cover", lambda d: d["layout"]["canvas"].pop("height")
)
F["generator keeps mark"] = t("cmd/generate/main.go", '"mark.", ', "")
F["css takes a token with no colour, generator keeps the measures"] = both(
    t("cmd/generate/main.go", '"layout.", "mark.", ', ""),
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
                "mise",
                "exec",
                "--",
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


only = sys.argv[2:]
items = [
    (i, x)
    for i, x in enumerate(F.items())
    if not only or any(o in x[0] for o in only)
]
with ThreadPoolExecutor(4) as p:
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

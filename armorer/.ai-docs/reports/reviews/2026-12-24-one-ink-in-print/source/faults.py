# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os, pathlib, re, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

src, scratch = (pathlib.Path(path).resolve() for path in sys.argv[1:])
scratch.mkdir(parents=True, exist_ok=True)


def rep(p, a, b):
    def f(r):
        t = (r / p).read_text()
        assert t.count(a) == 1, (p, a, t.count(a))
        (r / p).write_text(t.replace(a, b))

    return f


def move(r):
    p = r / "tokens/generated/armorer.css"
    t = p.read_text()
    x = re.search(r"  @media print \{\n    :root,\n.*?\n  \}\n\n", t, re.S)[0]
    p.write_text(t.replace(x, "") + "\n@layer paper {\n" + x.rstrip() + "\n}\n")


weak = rep(
    "tokens/testdata/browser/page.js",
    '    `${asked.get("order")} @layer app { ${text} }`,\n  ].flatMap((written)',
    "    text,\n  ].flatMap((written)",
)
S = {
    "control": [],
    "4: the layered half gone": [weak],
    "4: and the print rule out of its layer": [weak, move],
    "7: colour printers alone": [
        rep(
            "README.md",
            "  @media print {\n    .part",
            "  @media print and (color) {\n    .part",
        )
    ],
    "1: no ground kept": [
        rep(
            "README.md",
            "      print-color-adjust: exact;\n      --color",
            "      --color",
        )
    ],
    "3: the rule out of every layer": [
        rep(
            "README.md",
            "@layer armorer.paper {\n  @media print {\n    .part",
            "@media all {\n  @media print {\n    .part",
        )
    ],
    "3: the PDF out of every layer": [
        rep(
            "tokens/sheet_test.go",
            "return `@layer armorer.paper {",
            "return `@media all {",
        )
    ],
}


def run(item):
    n, fs = item
    d = pathlib.Path(tempfile.mkdtemp(dir=scratch)) / "armorer"
    shutil.copytree(src, d, ignore=shutil.ignore_patterns(".ai-docs"))
    for f in fs:
        f(d)
    o = subprocess.run(
        ["mise", "exec", "--", "go", "test", "-count=1", "./tokens"],
        cwd=d,
        env=os.environ | {"MISE_TRUSTED_CONFIG_PATHS": str(scratch)},
        capture_output=True,
        text=True,
    )
    shutil.rmtree(d.parent)
    return n, sorted(
        set(re.findall(r"^--- FAIL: (\w+)", o.stdout, re.M))
    ) or o.stdout.strip()[:60]


with ThreadPoolExecutor(6) as p:
    for n, r in p.map(run, S.items()):
        print(n, "->", r)

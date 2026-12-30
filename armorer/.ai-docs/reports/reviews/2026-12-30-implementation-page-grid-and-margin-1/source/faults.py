# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <copy> <n>.diff <out> list | <part>/<parts>

<copy> is a copy of the repository at the commit of increment <n>, which this program changes, and
<n>.diff is `git diff -U0 <its parent> <commit> -- armorer`. It lists from the diff each number, each
name and each condition that the commit added outside the tests, and makes a near one of each; <n>.hand,
beside the diff, adds those chosen by hand, as lines taken away. It plants one at a time, writes the style
sheet again, and adds to <out> the tests that fail, or NONE. It stops by itself after 85 seconds, with
the code 3: start it again, on a clean copy, and it goes on. It wants the Go of mise.toml in PATH.
"""

import pathlib
import re
import subprocess
import sys
import time

start = time.time()
copy, diff, out, what = (
    pathlib.Path(sys.argv[1]),
    pathlib.Path(sys.argv[2]).read_text(),
    sys.argv[3],
    sys.argv[4],
)
faults = []
file = None
line = 0
for row in diff.splitlines():
    if row.startswith("+++ "):
        file = row[6:]
        continue
    m = re.match(r"@@ -\S+ \+(\d+)", row)
    if m:
        line = int(m[1])
        continue
    if (
        row.startswith("---")
        or row.startswith("diff ")
        or row.startswith("index")
    ):
        continue
    if row.startswith("+"):
        if not (
            file.endswith("_test.go")
            or "testdata" in file
            or "generated" in file
            or ".ai-docs" in file
        ):
            text = row[1:]
            seen = set()
            for t in re.finditer(r"\d+(?:\.\d+)?", text):
                v = t[0]
                for new in (
                    [str(int(v) + 1), str(int(v) - 1)]
                    if "." not in v
                    else [f"{float(v) + 0.125:g}", f"{float(v) - 0.125:g}"]
                ):
                    faults.append((file, line, t.start(), t.end(), new))
            for t in re.finditer(
                r'`[^`]+`|"[^"]+"|--[a-z-]+|\bpage\.\w+|\bwindow\.\w+|!?=|&&|\|\||\bmargin-[a-z-]+',
                text,
            ):
                if file.endswith(".md") and t[0] in ("=", "!="):
                    continue
                if t[0] == "=" or t[0] == "!=":
                    continue
                word = t[0]
                body = re.search(r"[A-Za-z][\w.: -]*", word)
                if not body:
                    continue
                a = t.start() + body.start()
                b = t.start() + body.end()
                if (a, b) in seen:
                    continue
                seen.add((a, b))
                faults.append(
                    (
                        file,
                        line,
                        a,
                        b,
                        body[0][:-1] if len(body[0]) > 2 else body[0] + "x",
                    )
                )
        line += 1
HAND = pathlib.Path(sys.argv[2]).with_suffix(".hand")
if HAND.exists():
    for name, file, old, new in eval(HAND.read_text()):
        faults.append((file, name, old, new, None))
if what == "list":
    for n, (f, l, a, b, new) in enumerate(faults):
        if new is None:
            assert (copy / f).read_text().count(a) == 1, (
                l,
                (copy / f).read_text().count(a),
            )
            print(n, f, l)
            continue
        t = (copy / f).read_text().splitlines()[l - 1]
        print(
            n,
            f,
            l,
            repr(t[max(0, a - 25) : a])
            + "["
            + t[a:b]
            + "→"
            + new
            + "]"
            + repr(t[b : b + 15]),
        )
    sys.exit()
part, parts = map(int, what.split("/"))
arm = copy / "armorer"
sheet = arm / "tokens/generated/armorer.css"


def run(*c, s=60):
    r = subprocess.run(
        ["timeout", str(s), *c], cwd=arm, capture_output=True, text=True
    )
    return r.returncode, r.stdout, r.stdout + r.stderr


done = set()
p = pathlib.Path(out)
if p.exists():
    done = {int(l.split()[0]) for l in p.read_text().splitlines()}
for n, (f, l, a, b, new) in enumerate(faults):
    if n % parts != part - 1 or n in done:
        continue
    if time.time() - start > 85:
        print("more")
        sys.exit(3)
    path = copy / f
    kept = path.read_text()
    ks = sheet.read_text()
    rows = kept.split("\n")
    if new is None:
        t = l
        path.write_text(kept.replace(a, b))
        a = b = 0
        where = l
    else:
        t = rows[l - 1]
        rows[l - 1] = t[:a] + new + t[b:]
        path.write_text("\n".join(rows))
        where = f"{l} {t[max(0, a - 20) : a]!r}[{t[a:b]}→{new}]"
    red = []
    if f.endswith(".json") or f.endswith(".go"):
        c, css, said = run(
            "go", "run", "./cmd/generate", "tokens", "generated/armorer.css"
        )
        if c == 0:
            sheet.write_text(css)
        else:
            red.append("GEN:" + (said.strip().splitlines() or ["?"])[0][:80])
    quick = "TestBrowser|TestAClaim|TestAPairInAFlex|TestATableOfSix|TestAValueOfYourOwn|TestThePageToCopyHolds|TestThePageToCopyIsAsWide"
    pk = ["./tokens/", "./docs/"] + (
        [] if f.endswith(".md") else ["./internal/css/", "./cmd/generate/"]
    )
    find = lambda said: (
        re.findall(r"^--- FAIL: (\w+)", said, re.M)
        + re.findall(r"^FAIL\s+\S+ \[build failed\]", said, re.M)
    )
    words = "TestTheWebPage|TestThePageToCopy[KG]|TestThePageOfA|TestAWebPage|TestChangelog|TestTheWords|TestTheGuide|TestReadme|TestTheRules|TestTheTokensOf|TestARule|TestNoContext|TestPages"
    if not red and f.endswith(".md"):
        _, _, said = run(
            "go",
            "test",
            "-count=1",
            "-timeout=50s",
            "-run=" + words,
            "./tokens/",
            "./docs/",
        )
        red += find(said)
    if not red:
        _, _, said = run(
            "go", "test", "-count=1", "-timeout=50s", "-skip=" + quick, *pk
        )
        red += find(said)
    if not red:
        _, _, said = run(
            "go",
            "test",
            "-count=1",
            "-timeout=50s",
            "-run=" + quick,
            "./tokens/",
        )
        red += find(said)
    with open(out, "a") as o:
        o.write(
            f"{n} {f.split('armorer/')[1]}:{where}: {', '.join(dict.fromkeys(red)) or 'NONE'}\n"
        )
    path.write_text(kept)
    sheet.write_text(ks)

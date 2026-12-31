# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import os
import pathlib
import re
import shutil
import subprocess
import sys

NEAR = {
    "data.plot-small.height": ("data.row.height", "data.plot.height"),
    "color.action.destructive": (
        "color.action.destructive.pressed",
        "color.action.primary",
    ),
    "layout.claim": ("layout.thing", "layout.margin"),
    "motion.line.thickness": ("motion.line.width", "motion.line.clearance"),
    "edge.focus-gap": ("edge.gap", "edge.attention"),
    "type.nameplate": ("type.name", "type.title"),
}
NEAR |= {
    new.replace(".", "-"): tuple(name.replace(".", "-") for name in names)
    for new, names in NEAR.items()
}
KEYS = {
    '"plot-small": {': '"row": {',
    '"claim": {': '"thing": {',
    '"thickness": {': '"width": {',
    '"focus-gap": {': '"gap": {',
    '"nameplate": {': '"name": {',
}
SECTION = "\n## What a version promises\n"
LINK = "(../README.md#what-a-version-promises)"
WORDS = {
    "docs/web.md": [(LINK, "(../README.md)")],
    "docs/program.md": [(LINK, "(../README.md)")],
    "README.md": [
        ("\nEverything else may change in any version: ", "\nThe rest may change: "),
        ("## What a version promises", "## What a version keeps"),
        ("`cmd/` and `internal/`;", "`cmd/`, `assets/` and `internal/`;"),
        ("- The addresses ", "- The addresses `fonts/fonts.json`, "),
        ("- The addresses ", "- The addresses `fonts/barlow/Barlow-Medium.woff2`, "),
        ("and of a result, as", "of a result and of `tokens/contrast.json`, as"),
        ("- The choices `theme`,", "- The choices `density`, `theme`,"),
        ("`motion`, and their values.", "`motion`,\n  and `density`."),
        ("`armorer.theme` and", "`armorer.theme`, `armorer.paper` and"),
        ("`armorer.context`; `tok", "`armorer.context`, `data-context`; `tok"),
        ("`armorer.context`; `tok", "`armorer.context`, `medium`; `tok"),
        ("`data-context`, and the", "`data-context`, `data-run`, and the"),
        ("`color.text.display` cannot either", "`color.text.display` can"),
        ("change only with a break", "change in any version"),
        ("results/result.schema.json`\n  and `fonts/fonts.css`.", "results/`."),
    ],
    "tokens/generated/armorer.css": [
        ("@layer armorer.theme,", "@layer armorer.state, armorer.theme,"),
        ("[data-context", "[data-density"),
    ],
}
PLACES = ["CHANGELOG.md", "README.md", "tokens/contrast.json"]
PLACES += [f"docs/{name}.html" for name in ("cover", "sheet", "slide")]
PLACES += [
    f"docs/{name}.md"
    for name in "cover motion program sheet slide space type web".split()
]
PACKAGES = {"docs": "docs", "tokens": "tokens", "generate": "cmd/generate"}
LONG = {"TestOfficialSchemasTakeTheEdgeAndRefuseEachFault"}


def of_names(repo, base):
    for place in PLACES:
        text = (repo / place).read_text()
        for new, others in NEAR.items():
            whole = r"(?<![\w.-])(?:\.|--)?(" + re.escape(new) + r")(?![\w-]|\.[a-z])"
            for found in re.finditer(whole, text):
                line = text.count("\n", 0, found.start()) + 1
                history = place == "CHANGELOG.md" and " is now " in "".join(
                    text.splitlines(True)[line - 2 : line]
                )
                if not history:
                    yield from ((place, found.start(1), new, old) for old in others)
    for path in sorted((repo / "tokens").rglob("*.tokens.json")):
        place = str(path.relative_to(repo))
        before = git(repo, "show", f"{base}:./{place}")
        text = path.read_text()
        for new, old in KEYS.items():
            if before.count(old) > text.count(old):
                yield from (
                    (place, found.start(), new, old)
                    for found in re.finditer(re.escape(new), text)
                )


def of_promise(repo, _):
    text = (repo / "README.md").read_text()
    start = text.index(SECTION)
    end = text.index("\n## ", start + len(SECTION))
    for found in re.finditer(r"`[^`]+`", text[start:end]):
        name = found.group()
        yield "README.md", start + found.start(), name, name[:-1] + "q`"
        yield "README.md", start + found.start(), name, "nothing"
    for place, changes in WORDS.items():
        text = (repo / place).read_text()
        for old, new in changes:
            yield place, text.index(old, start if place == "README.md" else 0), old, new


def git(repo, *words):
    done = subprocess.run(["git", *words], cwd=repo, capture_output=True, text=True)
    return done.stdout


def tried(scratch, package, *flags, **setting):
    done = subprocess.run(
        [scratch / f"{package}.test", "-test.timeout=60s", *flags],
        cwd=scratch / "armorer" / PACKAGES[package],
        env=os.environ | setting,
        capture_output=True,
        text=True,
    )
    named = re.findall(r"^--- FAIL: (\S+)", done.stdout, re.M)
    return named or ["no test, but it stopped"] * (done.returncode != 0)


def main(kind, repo, scratch, base, go, part):
    repo, scratch = pathlib.Path(repo).resolve(), pathlib.Path(scratch).resolve()
    shutil.rmtree(scratch, ignore_errors=True)
    skipped = shutil.ignore_patterns(".ai-docs", ".git")
    shutil.copytree(repo, scratch / "armorer", ignore=skipped, symlinks=True)
    for beside in ("monados", "tools"):
        (scratch / beside).symlink_to(repo.parent / beside)
    slow = {}
    for package, folder in PACKAGES.items():
        built = [go, "test", "-c", "-o", scratch / f"{package}.test", f"./{folder}"]
        subprocess.run(built, cwd=scratch / "armorer", check=True)
        if tried(scratch, package):
            sys.exit(f"{package} is red with no fault")
        in_browser = set(tried(scratch, package, PATH="/nowhere")) | LONG
        slow[package] = "^(" + "|".join(sorted(in_browser)) + ")$"
    index, count = map(int, part.split("/"))
    faults = list({"names": of_names, "promise": of_promise}[kind](repo, base))
    print(len(faults), "faults,", len(faults[index::count]), "here", flush=True)
    for place, at, old, new in faults[index::count]:
        path = scratch / "armorer" / place
        text = path.read_text()
        path.write_text(text[:at] + new + text[at + len(old) :])
        killers = []
        for flag in ("-test.skip", "-test.run"):
            for package in PACKAGES:
                if not killers:
                    killers = tried(scratch, package, f"{flag}={slow[package]}")
        path.write_text(text)
        line = text.count("\n", 0, at) + 1
        said = [killers[0] if killers else "SURVIVED", f"{place}:{line}", old, new]
        print(*(" ".join(word.split()) for word in said), sep=" | ", flush=True)


main(*sys.argv[1:])

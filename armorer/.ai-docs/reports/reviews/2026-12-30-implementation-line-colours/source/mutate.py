# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: mutate.py <the folder armorer> <the commit before the change> <a scratch folder> <shard>/<shards> [a word]...

Lists from what changed since that commit each value, ground, name and sentence that it adds, changes
one of them alone in a copy of armorer, runs the tests of tokens and docs that open no browser, but for
one, the quick ones first, and prints the ones that fail in the first group that sees it, or
"survives". It wants the Go of mise.toml in PATH.
"""

import json
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, BASE = pathlib.Path(sys.argv[1]).resolve(), sys.argv[2]
SCRATCH = pathlib.Path(sys.argv[3]).resolve()
SHARD, SHARDS = map(int, sys.argv[4].split("/"))
PAIRS, GAPS = "tokens/contrast.json", "tokens/constraints.json"
THEMES = {
    "light": "tokens/theme/light.tokens.json",
    "dark": "tokens/theme/dark.tokens.json",
}
GENERATED = ["armorer.css", "armorer.views.json", "roles.md"]
FRONT = "color.border.layer.front"
QUICK = "SignedOnes|Grammar|InBothThemes|Changelog|Descriptions|Readme|Reader|Gaps|Pairs|Seeded"
STAGES = [
    [
        f"-run={QUICK}",
        "-skip=TestThePageOfTheReadme|WhereATitleIsLarger",
        "./tokens/",
        "./docs/",
    ],
    ["./docs/"],
    ["-skip=TestBrowser|TestThePageOfTheReadmeHolds", "./tokens/"],
]


def before(file):
    """Return a file as the last commit has it."""
    return subprocess.run(
        ["git", "show", f"{BASE}:./{file}"],
        cwd=SOURCE,
        capture_output=True,
        text=True,
        check=True,
    ).stdout


def data(file, change):
    """Return the edit that parses a JSON file, changes it and writes it again."""

    def edit(root):
        path = root / file
        held = json.loads(path.read_text())
        change(held)
        path.write_text(json.dumps(held, indent=2, ensure_ascii=False) + "\n")

    return edit


def text(old, new, *files):
    """Return the edit that replaces the first place of a text in each file."""

    def edit(root):
        for file in files:
            path = root / file
            kept = path.read_text()
            assert old in kept, (file, old)
            path.write_text(kept.replace(old, new, 1))

    return edit


def rules():
    """Yield the faults of the pairs that the change adds or touches."""
    old = json.loads(before(PAIRS))["rules"]
    new = json.loads((SOURCE / PAIRS).read_text())["rules"]
    bare = [{k: v for k, v in rule.items() if k != "why"} for rule in old]
    for at, rule in enumerate(new):
        if {k: v for k, v in rule.items() if k != "why"} in bare:
            continue
        name = f"{rule['token']} {rule['use']}"
        yield (
            f"pair {name}: left out",
            data(PAIRS, lambda d, i=at: d["rules"].pop(i)),
        )
        for place, ground in enumerate(rule["on"]):
            yield (
                f"pair {name}: not on {ground}",
                data(
                    PAIRS, lambda d, i=at, p=place: d["rules"][i]["on"].pop(p)
                ),
            )
        yield (
            f"pair {name}: on one ground more",
            data(
                PAIRS,
                lambda d, i=at: d["rules"][i]["on"].append(
                    "color.action.destructive.$root"
                ),
            ),
        )
        yield (
            f"pair {name}: of another ink",
            data(
                PAIRS,
                lambda d, i=at: d["rules"][i].update(token="color.focus.ring"),
            ),
        )


def gaps():
    """Yield the faults of the gap that the change adds."""
    held = json.loads((SOURCE / GAPS).read_text())["fainter"]
    old = json.loads(before(GAPS))["fainter"]
    at = next(i for i, gap in enumerate(held) if gap not in old)
    yield "gap: left out", data(GAPS, lambda d: d["fainter"].pop(at))
    for least in (0, 34, 34.9, 35.1, 36, 38):
        yield (
            f"gap: {least}",
            data(GAPS, lambda d, v=least: d["fainter"][at].update(least=v)),
        )
    yield (
        "gap: on raised",
        data(
            GAPS, lambda d: d["fainter"][at].update(on="color.surface.raised")
        ),
    )
    yield (
        "gap: swapped",
        data(GAPS, lambda d: d["fainter"][at]["tokens"].reverse()),
    )
    for place, token in (
        (0, "color.border.control.hover"),
        (1, "color.border.structure"),
    ):
        yield (
            f"gap: {token} in place {place}",
            data(
                GAPS,
                lambda d, p=place, t=token: d["fainter"][at][
                    "tokens"
                ].__setitem__(p, t),
            ),
        )


def values():
    """Yield the role with each step beside its own, in each theme, and the grammar of its name."""
    for theme, steps in {
        "light": ("19", "24", "60"),
        "dark": ("93", "96", "70"),
    }.items():
        for step in steps:

            def edit(held, to=step):
                held["color"]["border"]["layer"]["front"]["$value"] = (
                    f"{{primitive.neutral.{to}}}"
                )

            yield f"value: front {step} in {theme}", data(THEMES[theme], edit)
        yield (
            f"value: no front in {theme}",
            data(THEMES[theme], lambda d: d["color"]["border"].pop("layer")),
        )
    tests = "tokens/tokens_test.go"
    yield (
        "grammar: no front",
        text("(front|hover|pressed)", "(hover|pressed)", tests),
    )
    yield "grammar: any word", text("(front|hover|pressed)", "[a-z]+", tests)
    yield (
        "grammar: front of front",
        text(
            r"\.(front|hover|pressed))?|", r"\.(front|hover|pressed))*|", tests
        ),
    )


def words(held, path=()):
    """Yield each description of a theme with its path."""
    for key, value in held.items():
        if key == "$description":
            yield ".".join(path), value
        elif isinstance(value, dict):
            yield from words(value, (*path, key))


def sentences():
    """Yield each changed description turned in one theme, then each name in it broken in both."""
    new = dict(words(json.loads((SOURCE / THEMES["light"]).read_text())))
    old = dict(words(json.loads(before(THEMES["light"]))))
    for role, said in new.items():
        if old.get(role) == said:
            continue
        for theme, file in THEMES.items():
            yield (
                f"words of {role}: other in {theme}",
                text(said, said[:-1] + ", or not.", file),
            )
        for name in sorted(
            set(re.findall(r"\b(?:edge|color|space)\.[a-z.]+[a-z]", said))
        ):
            yield (
                f"words of {role}: {name} misspelt",
                text(said, said.replace(name, name + "x"), *THEMES.values()),
            )


def names():
    """Yield each name of a role or of a length that a line added to a page holds, misspelt."""
    for file in ("README.md", "CHANGELOG.md", "docs/colour.md"):
        old = set(before(file).splitlines())
        for line in (SOURCE / file).read_text().splitlines():
            if line in old:
                continue
            for name in re.findall(
                r"`((?:--|color\.|edge\.|\.)[a-z.-]*[a-z])`", line
            ):
                yield (
                    f"{file}: {name} misspelt, in “{line.strip()[:40]}”",
                    text(
                        line, line.replace(f"`{name}`", f"`{name}x`", 1), file
                    ),
                )


def judge(at, name, edit):
    """Return the tests that fail on a fault."""
    root = SCRATCH / f"mutant-{at}"
    root.mkdir(parents=True)
    for beside in SOURCE.parent.iterdir():
        if beside.name not in (SOURCE.name, ".git"):
            (root / beside.name).symlink_to(beside)
    copy = root / SOURCE.name
    shutil.copytree(SOURCE, copy, ignore=shutil.ignore_patterns(".*"))
    if edit:
        edit(copy)
    shown = ""
    for file in GENERATED if name.startswith(("value", "words")) else []:
        made = subprocess.run(
            [
                "go",
                "run",
                "-buildvcs=false",
                "./cmd/generate",
                "tokens",
                f"generated/{file}",
            ],
            cwd=copy,
            capture_output=True,
            text=True,
            check=False,
        )
        if made.returncode:
            shown = "the generator: " + made.stderr.strip()[-160:]
            break
        (copy / "tokens/generated" / file).write_text(made.stdout)
    for stage in STAGES if not shown else []:
        run = subprocess.run(
            [
                "go",
                "test",
                "-buildvcs=false",
                "-count=1",
                "-timeout=60s",
                *stage,
            ],
            cwd=copy,
            capture_output=True,
            text=True,
            check=False,
        )
        if run.returncode:
            failed = sorted(
                set(re.findall(r"^--- FAIL: (\S+)", run.stdout, re.MULTILINE))
            )
            shown = ", ".join(failed) or (run.stdout + run.stderr)[-300:]
            break
    shutil.rmtree(root)
    return f"{name} | {shown or 'survives'}"


if before(GAPS) == (SOURCE / GAPS).read_text():
    sys.exit(f"{GAPS} is the same at {BASE}: name the commit before the change")
FAULTS = [("none", None), *rules(), *gaps(), *values(), *sentences(), *names()]
if __name__ == "__main__":
    for at, (name, edit) in enumerate(FAULTS):
        if at % SHARDS == SHARD and (
            len(sys.argv) == 5 or any(w in name for w in sys.argv[5:])
        ):
            print(judge(at, name, edit), flush=True)

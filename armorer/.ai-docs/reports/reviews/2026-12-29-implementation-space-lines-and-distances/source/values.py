# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: values.py <the folder armorer> <a scratch folder> <base commit> [first last]

Lists each value, word and name that the change writes in the tokens, in README.md and in
CHANGELOG.md, by comparing them with the base. Changes each alone in a copy, a number to one a
little less, a little more and one more, and prints the tests that fail: for a value,
the signed table first, and the others only when it is green. The browser is left out.
"""

import json
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
BASE = sys.argv[3]
FIRST, LAST = (
    (int(a) for a in sys.argv[4:6]) if len(sys.argv) > 4 else (0, None)
)
MEDIA = [f"medium/{m}" for m in ("narrow", "sheet", "slide", "cover")]
TOKENS = ["space", "mark", "type", *MEDIA, "theme/light", "theme/dark"]
WORD = re.compile(
    r"--(?:edge|space|mark|target)-[a-z-]+|`(?:edge|space|mark|target|type|color|page)\.[a-z.*-]+`"
    r"|\b(?:quarter|half|rest)\b|\d+ pixels"
)
READERS = {
    "README.md": ["Readme|TestThe"],
    "CHANGELOG.md": ["Changelog|TestThe"],
    "words": ["MeanTheSame|Descriptions"],
    "values": [
        "SignedOnes",
        "AreCountedInLines$|ARow|ALine|RoleNames|EachFile|Schema",
    ],
}


def before(name):
    asked = ["git", "show", f"{BASE}:./{name}"]
    return subprocess.run(
        asked, cwd=SOURCE, capture_output=True, text=True, check=True
    ).stdout


def leaves(part, path=()):
    pairs = part.items() if isinstance(part, dict) else enumerate(part)
    for key, value in pairs:
        if isinstance(value, dict | list):
            yield from leaves(value, (*path, key))
        else:
            yield (*path, key), value


def near(path, value):
    if isinstance(value, int | float):
        return [round(value * 0.96, 4), round(value * 1.04, 4), value + 1]
    if path[-1] == "unit":
        return ["px" if value == "rem" else "rem"]
    if path[-1] == "$description":
        return [value + " Mostly."]
    return (
        [None]
        if "media" in path or path[-1] == "$type"
        else ["dotted", "solid"]
    )


def in_tokens():
    for name in (f"tokens/{t}.tokens.json" for t in TOKENS):
        text = (SOURCE / name).read_text()
        old = dict(leaves(json.loads(before(name))))
        for path, value in leaves(json.loads(text)):
            if path in old and old[path] == value:
                continue
            for new in near(path, value):
                tree = json.loads(text)
                part = tree
                for key in path[:-1]:
                    part = part[key]
                if new is None:
                    del part[path[-1]]
                else:
                    part[path[-1]] = new
                said = "other words" if path[-1] == "$description" else new
                kind = "words" if path[-1] == "$description" else "values"
                written = json.dumps(tree, ensure_ascii=False, indent=2) + "\n"
                yield (
                    name,
                    kind,
                    f"{'/'.join(map(str, path))} -> {said}",
                    written,
                )


def in_texts():
    for name in ("README.md", "CHANGELOG.md"):
        text = (SOURCE / name).read_text()
        old = set(before(name).splitlines())
        start = 0
        for at, line in enumerate(text.splitlines(), 1):
            for found in WORD.finditer(line) if line not in old else ():
                new = other(found[0])
                here = start + found.start()
                written = text[:here] + new + text[here + len(found[0]) :]
                yield name, name, f"{at}: {found[0]} -> {new}", written
            start += len(line) + 1


def other(word):
    if word.startswith("--"):
        return (
            "--edge-current" if word == "--edge-pressed" else "--edge-pressed"
        )
    if word.startswith("`"):
        return (
            "`edge.current`" if word == "`edge.pressed`" else "`edge.pressed`"
        )
    return "7 pixels" if word.endswith("pixels") else "third"


def judge(at, name, kind, what, written):
    root = SCRATCH / str(at)
    root.mkdir(parents=True)
    for beside in SOURCE.parent.iterdir():
        if beside.name not in (SOURCE.name, ".git"):
            (root / beside.name).symlink_to(beside)
    copy = root / SOURCE.name
    copy.mkdir()
    for part in SOURCE.iterdir():
        if part.name == "tokens":
            shutil.copytree(part, copy / part.name)
        elif part.name in READERS:
            shutil.copy(part, copy)
        elif not part.name.startswith("."):
            (copy / part.name).symlink_to(part)
    (copy / name).write_text(written)
    for tests in READERS[kind]:
        shown = subprocess.run(
            [
                SCRATCH / "tokens.test",
                f"-test.run={tests}",
                "-test.skip=Browser",
            ],
            cwd=copy / "tokens",
            capture_output=True,
            text=True,
            check=False,
        )
        failed = sorted(
            set(re.findall(r"^--- FAIL: (\S+)", shown.stdout, re.MULTILINE))
        )
        if shown.returncode:
            break
    shutil.rmtree(root)
    said = ", ".join(failed) or (
        "survives" if shown.returncode == 0 else shown.stdout[-300:]
    )
    return f"{name} {what}: {said}"


SCRATCH.mkdir(parents=True, exist_ok=True)
subprocess.run(
    [
        "go",
        "test",
        "-c",
        "-buildvcs=false",
        "-o",
        SCRATCH / "tokens.test",
        "./tokens/",
    ],
    cwd=SOURCE,
    check=True,
)
for at, one in list(enumerate([*in_tokens(), *in_texts()]))[FIRST:LAST]:
    print(judge(at, *one), flush=True)

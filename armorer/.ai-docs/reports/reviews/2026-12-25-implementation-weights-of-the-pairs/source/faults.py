# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change alone each part of the rules of the pairs that was written, and name the test that sees it.

faults.py OLD TOKENS SCRATCH TESTS: OLD is contrast.json before the change, TOKENS the folder of
the tokens with the change on it, SCRATCH a new folder, and TESTS the program that "go test -c"
builds from TOKENS. A rule that OLD does not hold is one that was written. The tests that read the
pairs run first; a fault that none of them sees runs on all the others, but for the browser ones.
"""

import json
import re
import shutil
import subprocess
import sys
from collections.abc import Iterator
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from queue import Queue

Rule = dict[str, object]
Fault = tuple[str, list[Rule]]

WORKERS = 4
READERS = "Pair|SeededFaults|ContrastSchema"
NEAR = {
    "size": [17, 19, 21, 24],
    "token": ["color.text.primary", "color.text.gone"],
    "use": ["body", "nontext", "spot", "text"],
    "weight": [400, 500, 600, 700],
    "why": ["", "Other words."],
}


def faults(rules: list[Rule], old: list[Rule]) -> Iterator[Fault]:
    """Give each fault, as its name and the rules with it."""
    for place, rule in enumerate(rules):
        if rule in old:
            continue
        for name, instead in changes(rule):
            yield (
                f"{rule['token']} at {rule['weight']}: {name}",
                rules[:place] + instead + rules[place + 1 :],
            )


def changes(rule: Rule) -> Iterator[Fault]:
    """Give each small change of one rule, as its name and what stands in its place."""
    grounds = list(rule["on"])
    yield "gone", []
    yield "twice", [rule, rule]
    for ground in grounds:
        yield (
            f"no {ground}",
            [{**rule, "on": [other for other in grounds if other != ground]}],
        )
    yield "a ground more", [{**rule, "on": [*grounds, "color.mark.ring"]}]
    for member, values in NEAR.items():
        yield (
            f"no {member}",
            [{name: held for name, held in rule.items() if name != member}],
        )
        for value in values:
            if value != rule[member]:
                yield f"{member} {value!r}", [{**rule, member: value}]


def failed(tests: Path, folder: Path, *choice: str) -> list[str]:
    """Run some tests on a folder, and give the names of those that fail."""
    ran = subprocess.run(
        [tests, *choice, "-test.parallel=2"],
        cwd=folder,
        capture_output=True,
        text=True,
        check=False,
    )
    names = re.findall(r"^--- FAIL: (\w+)", ran.stdout, re.MULTILINE)
    if ran.returncode and not names:
        message = f"the tests do not run: {(ran.stdout + ran.stderr)[:400]}"
        raise RuntimeError(message)
    return sorted(names)


def main() -> int:
    """Seed each fault alone, each worker in a copy of its own."""
    old, tokens, scratch, tests = (
        Path(name).resolve() for name in sys.argv[1:]
    )
    held = json.loads((tokens / "contrast.json").read_text())
    folders: Queue[Path] = Queue()
    for worker in range(WORKERS):
        folder = scratch / str(worker) / tokens.name
        shutil.copytree(tokens, folder)
        for text in ("README.md", "CHANGELOG.md"):
            shutil.copy(tokens.parent / text, folder.parent)
        folders.put(folder)

    def seed(fault: Fault) -> tuple[str, list[str]]:
        name, rules = fault
        folder = folders.get()
        (folder / "contrast.json").write_text(
            json.dumps({**held, "rules": rules})
        )
        names = failed(tests, folder, f"-test.run={READERS}") or failed(
            tests, folder, f"-test.skip={READERS}|Browser"
        )
        folders.put(folder)
        return name, names

    if names := failed(tests, folders.queue[0], "-test.skip=Browser"):
        message = f"the unchanged copy fails: {names}"
        raise RuntimeError(message)
    listed = list(faults(held["rules"], json.loads(old.read_text())["rules"]))
    with ThreadPoolExecutor(WORKERS) as pool:
        results = list(pool.map(seed, listed))
    for name, names in results:
        print(
            f"{'caught' if names else 'MISSED'} | {name} | {', '.join(names)}"
        )
    missed = sum(not names for _, names in results)
    print(f"{len(results) - missed} caught, {missed} missed, of {len(results)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

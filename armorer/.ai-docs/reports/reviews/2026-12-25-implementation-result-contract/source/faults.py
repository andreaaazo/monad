# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change each value of the schema of a result alone, and say which tests of results/ see it.

faults.py <armorer> <an empty folder> <go> [<a file of names>]

The list is made from the schema itself: each rule taken out, each number one step narrower and
one wider, each word of a list or of a pattern taken out, each range of characters taken out,
each reference turned to its neighbour, each description changed. Then what is added: a value in
each closed list, a member in each record, a least length, and a word that ends at a space alone.
With a file of names, it tries those alone.
"""

import concurrent.futures
import copy
import json
import os
import pathlib
import re
import subprocess
import sys

TOGETHER = 3
STEP = 8
NAMED = 4
NAMES = {"properties", "definitions"}
NEIGHBOUR = {"claims": "judges", "judges": "claims", "quoted": "judges"}


def spots(node: object, path: tuple = (), *, names: bool = False) -> list:
    """Give each place of the schema, with whether it is a list of names."""
    found = [(path, node, names)]
    if isinstance(node, dict):
        for key, inner in node.items():
            inside = not names and key in NAMES
            found += spots(inner, (*path, key), names=inside)
    elif isinstance(node, list):
        for place, inner in enumerate(node):
            found += spots(inner, (*path, place))
    return found


def laid(schema: dict, path: tuple, value: object) -> dict:
    """Give a copy of the schema with one place changed, or taken out."""
    whole = copy.deepcopy(schema)
    node = whole
    for key in path[:-1]:
        node = node[key]
    if value is None:
        del node[path[-1]]
    else:
        node[path[-1]] = value
    return whole


def pieces(pattern: str) -> list:
    """Give the pattern with one piece less: a word, a range, an end."""
    less = []
    for word in re.finditer(r"(?<=[(|])(?:\[[A-Z][a-z]\])+(?=[|)])", pattern):
        start, end = word.span()
        without = (
            pattern[:start] + pattern[end + 1 :]
            if pattern[end] == "|"
            else pattern[: start - 1] + pattern[end:]
        )
        less.append((re.sub(r"\[.(.)\]", r"\1", word[0]), without))
    for place, group in enumerate(re.finditer(r"\[\^([^\]]*)\]", pattern)):
        for one in re.finditer(r"\\w|.-.|.", group[1], re.DOTALL):
            start = group.start(1) + one.start()
            less.append(
                (
                    f"{ascii(one[0])} of set {place + 1}",
                    pattern[:start] + pattern[start + len(one[0]) :],
                )
            )
    for edge, wider in (
        (r"\(\^\|\[\^\\w[^\]]*\]\)", "(^|\\s)"),
        (r"\(\[\^\\w[^\]]*\]\|\$\)", "(\\s|$)"),
    ):
        for place, one in enumerate(re.finditer(edge, pattern)):
            start, end = one.span()
            less.append(
                (
                    f"{wider} {place + 1} a space alone",
                    pattern[:start] + wider + pattern[end:],
                )
            )
    if pattern.startswith("^"):
        less.append(("no start", pattern[1:]))
    if pattern.endswith("$"):
        less.append(("no end", pattern[:-1]))
    return less


def near(path: tuple, value: object) -> list:
    """Give the near values of one value, each with its words."""
    if isinstance(value, bool):
        return [(str(not value).lower(), not value)]
    if isinstance(value, (int, float)):
        if abs(value) < STEP and value == int(value):
            return [(f"{one:g}", one) for one in (value - 1, value + 1)]
        return [(f"{one:g}", one) for one in (value / 10, value * 10)]
    if not isinstance(value, str):
        return []
    last = path[-1]
    if last == "pattern":
        return pieces(value)
    if last == "$ref" and value.split("/")[-1] in NEIGHBOUR:
        beside = "#/definitions/" + NEIGHBOUR[value.split("/")[-1]]
        return [("its neighbour", beside)]
    if last in ("description", "title"):
        return [("other words", "zz")]
    return [("zz", "zz")] if last == "const" or "enum" in path else []


def more(path: tuple, value: object) -> list:
    """Give what an edit may add to one place: a value, a member, a least length."""
    if path[-1] == "enum":
        return [("one more value", [*value, "zzz"])]
    if path[-1] == "properties" and len(path) > 1:
        return [
            (
                "one more member",
                {**value, "zzz": {"description": "zz", "type": "string"}},
            )
        ]
    if (
        isinstance(value, dict)
        and value.get("type") == "array"
        and "minItems" not in value
    ):
        return [("one at least", {**value, "minItems": 1})]
    return []


def faults(schema: dict) -> list:
    """Give each fault: its name, and the schema that holds it."""
    found = []
    for path, value, names in spots(schema):
        if not path:
            continue
        name = "/".join(str(key).replace("$", "") for key in path)
        found.append((f"{name}: taken out", laid(schema, path, None)))
        changed = more(path, value) + ([] if names else near(path, value))
        found += [
            (f"{name}: {words}", laid(schema, path, one))
            for words, one in changed
        ]
    return found


def tried(fault: tuple, armorer: pathlib.Path, folder: pathlib.Path) -> str:
    """Run the tests on one broken schema, and name each that fails."""
    number, name, schema = fault
    place = folder / str(number) / "results"
    place.mkdir(parents=True)
    (place / "testdata").symlink_to(armorer / "results/testdata")
    for beside in ("README.md", "CHANGELOG.md"):
        (place.parent / beside).symlink_to(armorer / beside)
    (place / "result.schema.json").write_text(json.dumps(schema))
    done = subprocess.run(
        [folder / "results.test", "-test.timeout=60s"],
        cwd=place,
        env=dict(os.environ, GOMAXPROCS="2"),
        capture_output=True,
        text=True,
        check=False,
    )
    said = done.stdout + done.stderr
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.MULTILINE)))
    seen = ", ".join(failed) or ("a crash" if done.returncode else "MISSED")
    return f"{name}: {seen}"


def main() -> None:
    """Try each fault, after the schema as it is."""
    armorer = pathlib.Path(sys.argv[1]).resolve()
    folder = pathlib.Path(sys.argv[2]).resolve()
    subprocess.run(
        [sys.argv[3], "test", "-c", "-o", folder / "results.test", "./results"],
        cwd=armorer,
        check=True,
    )
    schema = json.loads((armorer / "results/result.schema.json").read_text())
    if not tried((0, "no fault", schema), armorer, folder).endswith("MISSED"):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    numbered = [(place, *one) for place, one in enumerate(faults(schema), 1)]
    if len(sys.argv) > NAMED:
        names = pathlib.Path(sys.argv[NAMED]).read_text().splitlines()
        numbered = [one for one in numbered if one[1] in names]
    with concurrent.futures.ThreadPoolExecutor(TOGETHER) as pool:
        for said in pool.map(lambda one: tried(one, armorer, folder), numbered):
            print(said)


if __name__ == "__main__":
    main()

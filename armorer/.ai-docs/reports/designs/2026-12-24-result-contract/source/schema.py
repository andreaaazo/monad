# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Take each rule out of the schema, one at a time, and say which ones no test misses.

schema.py <armorer with the first diff> <an empty folder> <go>
"""

import concurrent.futures
import copy
import json
import pathlib
import shutil
import subprocess
import sys

RULES = {
    "additionalProperties",
    "anyOf",
    "const",
    "dependencies",
    "enum",
    "exclusiveMinimum",
    "items",
    "maximum",
    "maxItems",
    "minimum",
    "minItems",
    "oneOf",
    "pattern",
    "required",
    "type",
}


def without(whole: dict) -> list[tuple[str, dict]]:
    found = []

    def walk(node, path) -> None:
        if isinstance(node, list):
            for place, inner in enumerate(node):
                walk(inner, [*path, place])
        if not isinstance(node, dict):
            return
        for name in node:
            if name in RULES and path[-1:] != ["properties"]:
                changed = copy.deepcopy(whole)
                there = changed
                for step in path:
                    there = there[step]
                del there[name]
                found.append(("/".join(map(str, [*path, name])), changed))
            walk(node[name], [*path, name])

    walk(whole, [])
    return found


def main() -> None:
    whole, scratch, go = (
        pathlib.Path(sys.argv[1]),
        pathlib.Path(sys.argv[2]),
        sys.argv[3],
    )
    schema = json.loads((whole / "results/result.schema.json").read_text())
    program = scratch / "result.test"
    subprocess.run(
        [go, "test", "-vet=off", "-c", "-o", program, "./internal/result"],
        cwd=whole,
        check=True,
    )

    def fails(numbered) -> bool:
        number, (_, changed) = numbered
        package = scratch / str(number) / "internal/result"
        shutil.copytree(
            whole / "internal/result/testdata", package / "testdata"
        )
        results = scratch / str(number) / "results"
        results.mkdir()
        (results / "result.schema.json").write_text(json.dumps(changed))
        ran = subprocess.run(
            [program, "-test.run=TestAgree"],
            cwd=package,
            capture_output=True,
            check=False,
        )
        return ran.returncode != 0

    faults = [("nothing", schema), *without(schema)]
    with concurrent.futures.ThreadPoolExecutor(12) as workers:
        seen = list(workers.map(fails, enumerate(faults)))
    print(
        f"{len(faults) - 1} rules taken out one at a time, {sum(seen)} seen. No test fails without:\n"
    )
    print(
        "\n".join(
            name
            for (name, _), failed in zip(faults, seen, strict=True)
            if not failed
        )
    )


main()

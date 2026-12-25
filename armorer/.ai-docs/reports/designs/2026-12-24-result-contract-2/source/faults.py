# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Break the drafts one value at a time, and say which tests fail, and on how many seeds.

faults.py <armorer with the ten diffs, or the first ones> <an empty folder> <go> [a pattern of the tests to run]
"""

import concurrent.futures
import json
import os
import pathlib
import re
import subprocess
import sys

ALONE = 5
GENERAL = "FuzzEveryWordIsTrue"


def tried(
    fault: dict, armorer: pathlib.Path, folder: pathlib.Path, go: str, run: list
) -> str:
    """Lay one broken file over the drafts, and name each test that fails."""
    path = armorer / "internal/result" / fault["file"]
    text = path.read_text() if path.is_file() else ""
    if fault["from"] and text.count(fault["from"]) != 1:
        return "ABSENT"
    place = folder / re.sub(r"\W+", "-", fault["name"])
    place.mkdir()
    (place / "broken.go").write_text(
        text.replace(fault["from"], fault["to"]) if fault["from"] else text
    )
    (place / "overlay.json").write_text(
        json.dumps({"Replace": {str(path): str(place / "broken.go")}})
    )
    done = subprocess.run(
        [
            go,
            "test",
            "-count=1",
            "-timeout=50s",
            "-overlay",
            place / "overlay.json",
            *run,
        ]
        + ["./internal/result", "./results"],
        cwd=armorer,
        capture_output=True,
        text=True,
        env=dict(os.environ, GOMAXPROCS="4"),
        check=False,
    )
    said = done.stdout + done.stderr
    if "[build failed]" in said:
        return "DOES NOT BUILD"
    failed = {
        re.sub(r"/.*", "", line.split()[2])
        for line in said.splitlines()
        if line.startswith("--- FAIL")
    }
    seeds = len(set(re.findall(r"--- FAIL: FuzzEveryWordIsTrue/(\S+)", said)))
    if seeds:
        failed.remove(GENERAL)
        failed.add(f"{GENERAL} ({seeds} seeds)")
    if "test timed out" in said:
        failed.add("no end in 50 s")
    return ", ".join(sorted(failed)) or (
        "a crash" if done.returncode else "MISSED"
    )


def main() -> None:
    """Try each fault of faults.json."""
    armorer, folder, go = (
        pathlib.Path(sys.argv[1]).resolve(),
        pathlib.Path(sys.argv[2]).resolve(),
        sys.argv[3],
    )
    run = ["-run", sys.argv[4]] if len(sys.argv) > 4 else []
    whole = {"name": "no fault", "file": "read.go", "from": "", "to": ""}
    if tried(whole, armorer, folder, go, run) != "MISSED":
        sys.exit("The drafts fail with no fault: nothing here would prove one.")
    faults = json.loads(
        pathlib.Path(__file__).with_name("faults.json").read_text()
    )
    with concurrent.futures.ThreadPoolExecutor(ALONE) as pool:
        for fault, said in zip(
            faults,
            pool.map(lambda one: tried(one, armorer, folder, go, run), faults),
            strict=True,
        ):
            print(f"{fault['name']}: {said}")


if __name__ == "__main__":
    main()

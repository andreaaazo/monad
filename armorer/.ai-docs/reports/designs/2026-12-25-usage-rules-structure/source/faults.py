# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a scratch copy of Armorer that holds the drafts, and name the tests that fail."""

import json
import re
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
TEST = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -timeout 60s ./docs/"


def main():
    root = Path(sys.argv[1]).resolve()
    if ".claude" in root.parts and "worktrees" in root.parts:
        sys.exit("give a scratch copy, never a worktree")
    for what, name, old, new in json.loads((HERE / "faults.json").read_text()):
        file = root / name
        kept = file.read_text()
        if kept.count(old) != 1:
            sys.exit(f"not seeded: {what}, found {kept.count(old)} times")
        file.write_text(kept.replace(old, new))
        run = subprocess.run(
            TEST.split(), cwd=root, capture_output=True, text=True, check=False
        )
        file.write_text(kept)
        failed = sorted(set(re.findall(r"--- FAIL: (\w+)", run.stdout)))
        held = "held by nothing" if run.returncode == 0 else run.stderr[-300:]
        print(f"{what} | {', '.join(failed) or held}")


if __name__ == "__main__":
    main()

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests that a pinned tool is asked three times, and never built here."""

import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

PINNED = Path(__file__).resolve().parent / "pinned.bash"
SCRIPT = """#!/usr/bin/env bash
source "${BASH_SOURCE[0]%/*}/pinned.bash" || exit 69
use_pinned 'jq^bin' 'path:/a flake'
printf '%s\\n' "${pinned}"
"""
NIX = """#!/usr/bin/env bash
printf '%s\\0' "$@" >"${WORK}/asked"
echo >>"${WORK}/calls"
(($(wc -l <"${WORK}/calls") > SILENT)) || { echo 'no answer' >&2; exit 1; }
echo /the/jq
"""
ASKED = [
    "--extra-experimental-features",
    "nix-command flakes",
    "--flake-registry",
    "",
    "build",
    "--max-jobs",
    "0",
    "--no-link",
    "--no-warn-dirty",
    "--print-out-paths",
    "--inputs-from",
    "path:/a flake",
    "nixpkgs#jq^bin",
]


class UsingAPinnedTool(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.lock = self.work / "flake.lock"
        self.lock.touch()
        for name, text in (("scripts/tool", SCRIPT), ("bin/nix", NIX)):
            file = self.work / name
            file.parent.mkdir()
            file.write_text(text)
            file.chmod(0o755)
        shutil.copy(PINNED, self.work / "scripts")

    def ends(
        self, status: int, silent: int = 0, path: str = os.environ["PATH"]
    ) -> tuple[str, list[str], int]:
        ended = subprocess.run(
            [self.work / "scripts/tool"],
            capture_output=True,
            check=False,
            env={
                "PATH": f"{self.work}/bin:{path}",
                "SILENT": str(silent),
                "WORK": str(self.work),
            },
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        calls = self.work / "calls"
        asked = len(calls.read_text()) if calls.exists() else 0
        return ended.stdout, ended.stderr.splitlines(), asked

    def test_a_tool_that_is_there_is_asked_once(self) -> None:
        self.assertEqual(self.ends(0), ("/the/jq\n", [], 1))
        asked = (self.work / "asked").read_text().split("\0")[:-1]
        self.assertEqual(asked, ASKED)

    def test_a_silent_site_is_asked_three_times(self) -> None:
        said = [
            line
            for number in (1, 2)
            for line in (
                "no answer",
                f"tool: try {number} of 3: nix did not fetch jq^bin",
            )
        ]
        self.assertEqual(self.ends(0, silent=2), ("/the/jq\n", said, 3))

    def test_a_tool_that_never_comes_names_the_script_and_the_lock(
        self,
    ) -> None:
        got, said, asked = self.ends(69, silent=9)
        self.assertEqual((got, asked), ("", 3))
        self.assertEqual(
            said[-1],
            f"tool: error: nix cannot fetch the jq pinned by: {self.lock}",
        )

    def test_with_no_nix_it_says_where_to_find_it(self) -> None:
        (self.work / "bin/nix").unlink()
        (self.work / "bin/bash").symlink_to(str(shutil.which("bash")))
        why = "tool: error: nix executable not found in PATH; see https://"
        got, said, asked = self.ends(69, path=str(self.work / "bin"))
        self.assertEqual((got, asked, len(said)), ("", 0, 1))
        self.assertTrue(said[0].startswith(why), said)

    def test_with_no_lock_to_read_nix_is_not_asked(self) -> None:
        why = f"tool: error: readable lock file not found: {self.lock}"
        for change in (lambda: self.lock.chmod(0), self.lock.unlink):
            change()
            self.assertEqual(self.ends(78), ("", [why], 0))


if __name__ == "__main__":
    unittest.main()

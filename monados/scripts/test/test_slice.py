# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

MODULE = Path(__file__).resolve().parents[2]
ENTRIES = (
    "",
    '{"boot": "1", "disks": "1"}',
    '{"boot": "2", "disks": "1"}',
    '{"boot": "2", "disks": "2", "home": "1"}',
)
FILES = ("flake.lock", "scripts/test/slice", "tests/changed.nix")
NIX = """#!/usr/bin/env bash
if [[ " $* " == *' build '* ]]; then
  echo "${WORK}"
  exit
fi
for word; do
  case ${word} in
    "git+file://${WORK}/repo?dir=monados&rev="*'&shallow=1#test-slice.entries')
      commit=${word#*rev=}
      found=$(git -C "${WORK}/repo" show "${commit%%&*}:monados/entries.json")
      ;;
    "path:${WORK}/repo/monados#test-slice.entries")
      found=$(cat "${WORK}/repo/monados/entries.json")
      ;;
  esac
done
[[ -n ${found} ]] || exit 1
exec nix-instantiate --eval --strict --json --argstr found "${found}" \\
  --expr "{ found }: (${*: -1}) (builtins.mapAttrs
    (_: drvPath: { inherit drvPath; }) (builtins.fromJSON found))"
"""


class SliceTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.module = self.work / "repo/monados"
        for name in FILES:
            file = self.module / name
            file.parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(MODULE / name, file)
        programs = self.work / "bin"
        programs.mkdir()
        nix = programs / "nix"
        nix.write_text(NIX)
        nix.chmod(0o755)
        (programs / "nix-instantiate").symlink_to(
            str(shutil.which("nix-instantiate"))
        )
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_AUTHOR_EMAIL": "a@b",
            "GIT_AUTHOR_NAME": "a",
            "GIT_COMMITTER_EMAIL": "a@b",
            "GIT_COMMITTER_NAME": "a",
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": f"{programs}:{os.environ['PATH']}",
            "WORK": str(self.work),
            "XDG_CONFIG_HOME": "/dev/null",
        }
        self.git("init", "--quiet")
        for entries in ENTRIES:
            (self.module / "entries.json").write_text(entries)
            self.git("add", ".")
            self.git("commit", "--quiet", "--message", "entries")

    def git(self, *arguments: str) -> None:
        subprocess.run(
            [str(shutil.which("git")), "-C", self.work / "repo", *arguments],
            check=True,
            env=self.environment,
        )

    def ends(self, status: int, commit: str) -> str:
        ended = subprocess.run(
            [self.module / "scripts/test/slice", "--list", "--since", commit],
            capture_output=True,
            check=False,
            env=self.environment,
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout

    def changed(self, commit: str) -> set[str]:
        name, _, found = self.ends(0, commit).partition("=")
        self.assertEqual(name, "slices")
        slices = {one["slice"]: one["changed"] for one in json.loads(found)}
        self.assertEqual(set(slices), {"boot", "disks", "home"})
        return {slice_ for slice_, changed in slices.items() if changed}

    def test_it_compares_the_commit_it_is_given(self) -> None:
        self.assertEqual(self.changed("HEAD"), set())
        self.assertEqual(self.changed("HEAD^"), {"disks", "home"})
        self.assertEqual(self.changed("HEAD~2"), {"boot", "disks", "home"})

    def test_what_it_cannot_compare_is_no_answer(self) -> None:
        self.assertEqual(self.ends(65, "HEAD~3"), "")
        self.assertEqual(self.ends(64, "gone"), "")

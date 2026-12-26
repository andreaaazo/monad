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
HOSTS = (
    '{"r2d2": "1"}',
    '{"r2d2": "1"}',
    '{"r2d2": "1"}',
    '{"r2d2": "2"}',
    '{"r2d2": "2", "vader": "1"}',
)
SLICES = (
    "",
    '{"boot": "1", "disks": "1"}',
    '{"boot": "2", "disks": "1"}',
    '{"boot": "2", "disks": "2", "home": "1"}',
    '{"boot": "2", "disks": "2", "home": "1"}',
)
FILES = ("flake.lock", "scripts/test/changed", "tests/changed.nix")
NIX = """#!/usr/bin/env bash
if [[ " $* " == *' build '* ]]; then
  echo "${WORK}"
  exit
fi
for word; do
  if [[ ${word} =~ ^path:(/.*)#test-(host|slice)\\.entries$ ]]; then
    found=$(<"${BASH_REMATCH[1]}/${BASH_REMATCH[2]}.json")
  fi
done
[[ -n ${found} ]] || exit 1
exec nix-instantiate --eval --strict --json --argstr found "${found}" \\
  --expr "{ found }: (${*: -1}) (builtins.mapAttrs
    (_: drvPath: { inherit drvPath; }) (builtins.fromJSON found))"
"""


class ChangedTest(unittest.TestCase):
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
        for hosts, slices in zip(HOSTS, SLICES, strict=True):
            self.write(hosts, slices)
            self.git("add", ".")
            self.git("commit", "--quiet", "--message", "entries")

    def write(self, hosts: str, slices: str) -> None:
        (self.module / "host.json").write_text(hosts)
        (self.module / "slice.json").write_text(slices)

    def git(self, *arguments: str) -> None:
        subprocess.run(
            [str(shutil.which("git")), "-C", self.work / "repo", *arguments],
            check=True,
            env=self.environment,
        )

    def ends(self, status: int, commit: str) -> str:
        ended = subprocess.run(
            [self.module / "scripts/test/changed", commit],
            capture_output=True,
            check=False,
            env=self.environment,
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout

    def changed(self, commit: str) -> dict[str, dict[str, bool]]:
        lines = (line.partition("=") for line in self.ends(0, commit).split())
        return {
            name: {one[name[:-1]]: one["changed"] for one in json.loads(found)}
            for name, _, found in lines
        }

    def test_it_compares_the_commit_it_is_given(self) -> None:
        hosts = {"r2d2": False, "vader": False}
        slices = {"boot": False, "disks": False, "home": False}
        self.assertEqual(
            self.changed("HEAD"), {"hosts": hosts, "slices": slices}
        )
        self.assertEqual(
            self.changed("HEAD^"),
            {"hosts": hosts | {"vader": True}, "slices": slices},
        )
        self.assertEqual(
            self.changed("HEAD~2"),
            {
                "hosts": {"r2d2": True, "vader": True},
                "slices": slices | {"disks": True, "home": True},
            },
        )

    def test_it_reads_what_is_not_committed(self) -> None:
        self.write('{"r2d2": "3"}', '{"boot": "2"}')
        self.assertEqual(
            self.changed("HEAD"),
            {"hosts": {"r2d2": True}, "slices": {"boot": False}},
        )

    def test_what_it_cannot_compare_is_no_answer(self) -> None:
        self.assertEqual(self.ends(65, "HEAD~4"), "")
        self.assertEqual(self.ends(64, "gone"), "")
        self.write("", SLICES[-1])
        self.assertEqual(self.ends(70, "HEAD"), "")
        self.write(HOSTS[-1], "")
        self.assertEqual(self.ends(70, "HEAD"), "")

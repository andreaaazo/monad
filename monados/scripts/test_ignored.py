# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests that Git keeps a real machine or person out of the repository."""

import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

MODULE = Path(__file__).resolve().parents[1]
RULES = ".gitignore"
FOLDERS = ("hosts", "people")
REAL = {
    "hosts/attic/facter.json",
    "hosts/attic/host.nix",
    "hosts/attic/key.pub",
    "hosts/attic.nix",
    "people/alice.nix",
    "people/alice/owner.pub",
    "people/alice/person.nix",
    "people/alice/wifi.sops.json",
}


class IgnoredTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.repo = Path(folder.name).resolve()
        self.invented = self.files(MODULE)
        self.git(self.repo, "init", "--quiet")
        shutil.copy(MODULE / RULES, self.repo)
        for name in self.invented | REAL:
            file = self.repo / name
            file.parent.mkdir(exist_ok=True, parents=True)
            file.touch()

    def git(self, folder: Path, *arguments: str, status: int = 0) -> str:
        kept = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        }
        ended = subprocess.run(
            [str(shutil.which("git")), "-C", folder, *arguments],
            capture_output=True,
            check=False,
            env=kept
            | {
                "GIT_CONFIG_GLOBAL": "/dev/null",
                "GIT_CONFIG_SYSTEM": "/dev/null",
                "LC_ALL": "C",
                "XDG_CONFIG_HOME": "/dev/null",
            },
            text=True,
        )
        self.assertEqual(status, ended.returncode, ended.stderr)
        return ended.stdout + ended.stderr

    def files(self, folder: Path) -> set[str]:
        return set(self.git(folder, "ls-files", "--", *FOLDERS).splitlines())

    def test_only_the_invented_files_enter_with_all_the_others(self) -> None:
        self.git(self.repo, "add", "--all")
        self.assertTrue(self.invented)
        self.assertEqual(self.invented, self.files(self.repo))

    def test_a_real_file_is_refused_by_its_name(self) -> None:
        for name in REAL:
            with self.subTest(name):
                said = self.git(self.repo, "add", "--", name, status=1)
                self.assertIn("ignored by one of your .gitignore files", said)

    def test_a_folder_from_the_template_stays_out_whole(self) -> None:
        started = self.repo / "mine"
        shutil.copytree(MODULE / "template", started)
        for name in REAL:
            file = started / name
            file.parent.mkdir(exist_ok=True, parents=True)
            file.touch()
        self.git(self.repo, "add", "--all")
        self.assertEqual("", self.git(self.repo, "ls-files", "--", "mine"))

    def test_each_exception_is_a_folder_of_invented_files(self) -> None:
        rules = (MODULE / RULES).read_text("utf-8").splitlines()
        self.assertEqual(
            sorted({f"!/{Path(name).parent}/" for name in self.invented}),
            sorted(rule for rule in rules if rule.startswith("!")),
        )


if __name__ == "__main__":
    unittest.main()

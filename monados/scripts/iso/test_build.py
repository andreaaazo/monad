# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import re
import shutil
import subprocess
import unittest
from pathlib import Path

REPOSITORY = Path(__file__).resolve().parents[3]
ADDRESS = re.compile(r"git\+file:[^\"'\s]*")
AS_AN_ARCHIVE = r"[?&]exportIgnore=1(?:[&#]|$)"
READERS = {
    "flake/check",
    "iso/build",
    "secrets/owner",
    "secrets/sync",
    "test/iso",
    "test/unit",
}


class ArchiveTest(unittest.TestCase):
    def git(self, *arguments: str, told: str = "") -> list[str]:
        git = shutil.which("git")
        self.assertIsNotNone(git)
        environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "XDG_CONFIG_HOME": "/dev/null",
        }
        listed = subprocess.run(
            [str(git), "-C", REPOSITORY, *arguments],
            capture_output=True,
            check=True,
            env=environment,
            input=told,
            text=True,
        )
        return listed.stdout.split("\0")[:-1]

    def test_every_script_reads_what_the_archive_of_github_holds(self) -> None:
        scripts = "monados/scripts/"
        addresses = {
            name.removeprefix(scripts): ADDRESS.findall(
                (REPOSITORY / name).read_text()
            )
            for name in self.git("ls-files", "-z", scripts)
            if not Path(name).name.startswith("test_")
        }
        self.assertEqual(
            {name for name, found in addresses.items() if found}, READERS
        )
        for name, found in addresses.items():
            for address in found:
                with self.subTest(script=name):
                    self.assertRegex(address, AS_AN_ARCHIVE)

    def test_a_folder_that_leaves_the_archive_leaves_it_whole(self) -> None:
        for mark in self.git("ls-files", "-z", ":(glob)**/.gitattributes"):
            folder = Path(mark).parent
            if "export-ignore" not in (REPOSITORY / mark).read_text():
                continue
            files = self.git("ls-files", "-z", f":(literal){folder}")
            said = self.git(
                "check-attr",
                "-z",
                "--stdin",
                "export-ignore",
                told="\0".join(files) + "\0",
            )
            with self.subTest(folder=folder):
                self.assertEqual({*said[2::3]}, {"set"})


if __name__ == "__main__":
    unittest.main()

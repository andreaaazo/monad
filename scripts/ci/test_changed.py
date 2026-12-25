# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPT = Path(__file__).resolve().parent / "changed"
HISTORY = "results/wifi.jsonl"


class Changed(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.repo = Path(folder.name)
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_AUTHOR_EMAIL": "a@b",
            "GIT_AUTHOR_NAME": "a",
            "GIT_CEILING_DIRECTORIES": str(self.repo.parent),
            "GIT_COMMITTER_EMAIL": "a@b",
            "GIT_COMMITTER_NAME": "a",
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "XDG_CONFIG_HOME": "/dev/null",
        }
        self.history = self.repo / HISTORY
        self.history.parent.mkdir()
        self.history.write_text("one\n")

    def git(self, *arguments: str) -> None:
        git = shutil.which("git")
        self.assertIsNotNone(git)
        subprocess.run(
            [str(git), "-C", self.repo, *arguments],
            check=True,
            env=self.environment,
        )

    def commit(self) -> None:
        self.git("init", "--quiet")
        self.git("add", ".")
        self.git("commit", "--quiet", "--message", "history")

    def says(self, status: int, file: str = HISTORY) -> str:
        ended = subprocess.run(
            [SCRIPT, file],
            capture_output=True,
            check=False,
            cwd=self.repo,
            env=self.environment,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout

    def test_a_history_with_a_new_entry_changed(self) -> None:
        self.commit()
        self.history.write_text("one\ntwo\n")
        self.assertEqual(self.says(0), "changed=true\n")
        self.git("add", ".")
        self.assertEqual(self.says(0), "changed=true\n")

    def test_a_history_as_it_was_did_not_change(self) -> None:
        self.commit()
        (self.repo / "another").write_text("new\n")
        self.git("add", ".")
        self.assertEqual(self.says(0), "changed=false\n")

    def test_what_it_cannot_compare_is_no_answer(self) -> None:
        self.assertEqual(self.says(69), "")
        self.commit()
        self.assertEqual(self.says(66, "results/gone.jsonl"), "")


if __name__ == "__main__":
    unittest.main()

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

CHECK = Path(__file__).resolve().parent / "check"
ENV = {
    **{k: v for k, v in os.environ.items() if not k.startswith("GIT_")},
    "GIT_AUTHOR_EMAIL": "a@b",
    "GIT_AUTHOR_NAME": "a",
    "GIT_COMMITTER_EMAIL": "a@b",
    "GIT_COMMITTER_NAME": "a",
    "GIT_CONFIG_GLOBAL": "/dev/null",
    "GIT_CONFIG_SYSTEM": "/dev/null",
    "XDG_CONFIG_HOME": "/dev/null",
}


class Check(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.module = Path(folder.name) / "monados"
        self.kept = self.module / "benchmarks/results/wifi.jsonl"
        self.kept.parent.mkdir(parents=True)
        self.check = self.module / "scripts/history/check"
        self.check.parent.mkdir(parents=True)
        shutil.copy(CHECK, self.check)
        for name in ("frame.bash", "since.bash"):
            shutil.copy(CHECK.parents[1] / name, self.module / "scripts")
        self.kept.write_text("one\ntwo\nthree\n")
        self.git("init", "--quiet")
        self.git("add", ".")
        self.git("commit", "--quiet", "--message", "history")

    def git(self, *arguments: str) -> None:
        git = shutil.which("git")
        self.assertIsNotNone(git)
        subprocess.run(
            [str(git), "-C", self.module, *arguments], check=True, env=ENV
        )

    def status(self, since: str = "HEAD") -> int:
        return subprocess.run(
            [self.check, "--since", since],
            check=False,
            env=ENV,
            stderr=subprocess.PIPE,
        ).returncode

    def test_a_new_entry_passes_at_the_end_or_put_back_between(self) -> None:
        for text in ("one\ntwo\nthree\nfour\n", "one\nhalf\ntwo\nthree\n"):
            with self.subTest(text):
                self.kept.write_text(text)
                self.assertEqual(self.status(), 0)

    def test_an_entry_gone_replaced_changed_or_moved_fails(self) -> None:
        for text in (
            "one\ntwo\n",
            "one\ntwo\nfour\n",
            "one\ntwo\nthree!\n",
            "two\none\nthree\n",
            "",
        ):
            with self.subTest(text):
                self.kept.write_text(text)
                self.assertEqual(self.status(), 1)

    def test_a_history_deleted_or_renamed_fails(self) -> None:
        self.kept.rename(self.kept.with_name("radio.jsonl"))
        self.git("add", ".")
        self.assertEqual(self.status(), 1)

    def test_an_entry_that_came_after_the_work_left_is_not_lost(self) -> None:
        self.git("branch", "work")
        self.kept.write_text("one\ntwo\nthree\nfour\n")
        self.git("commit", "--all", "--quiet", "--message", "main")
        self.git("branch", "later")
        self.git("switch", "--quiet", "work")
        self.assertEqual(self.status("later"), 0)
        self.kept.write_text("one\ntwo\nfive\n")
        self.assertEqual(self.status("later"), 1)

    def test_a_commit_that_is_not_here_is_an_error(self) -> None:
        self.assertEqual(self.status("0" * 40), 69)


if __name__ == "__main__":
    unittest.main()

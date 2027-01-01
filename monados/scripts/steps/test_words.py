# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

import words

HERE = Path(__file__).resolve().parent

GO = "installer/program/internal/installation/repair.go"
STEP = "installer/vm-test/server.py"
SAID = 'say("This ISO has no files of it: those on its disks are used.")\n'
NEW = 'say("This ISO has no files of it: those of its version are used.")\n'
WAITS = 'hear(machine, "those on its disks are used", BUILD)\n'
LOST = [(f"{STEP}:1", "those on its disks are used")]


class Taken(unittest.TestCase):
    def test_a_sentence_that_a_step_still_waits_for_is_named(self) -> None:
        joined = 'say("files: those on its "+\n\t"disks are used." + end)\n'
        pattern = (
            """run("sed 's/^a: .* those on its disks are used[.]/b/'")\n"""
        )
        formatted = "run(f\"{GREP} 'those on its disks are used' {LOG}\")\n"
        for said in (SAID, joined):
            for waits in (WAITS, pattern, formatted):
                with self.subTest(said=said, waits=waits):
                    self.assertEqual(
                        words.taken(
                            {GO: said, STEP: waits}, {GO: NEW, STEP: waits}
                        ),
                        LOST,
                    )

    def test_a_sentence_with_a_name_in_front_is_named_too(self) -> None:
        step = {STEP: 'CAME = "lap came into your folder, let in by desk. "\n'}
        before = step | {GO: 'name + " came into your folder, let"'}
        now = step | {GO: 'name + " is in your folder, let"'}
        self.assertEqual(
            words.taken(before, now),
            [(f"{STEP}:1", "came into your folder")],
        )
        self.assertEqual(words.taken(before, before), [])

    def test_a_sign_or_a_number_cuts_a_sentence(self) -> None:
        for said, lost in (
            (
                "leave it in, then plug in the other one",
                "then plug in the other one",
            ),
            ("waiting up to 90 seconds for it", ""),
            ("services, clock, space: no fault", ""),
        ):
            with self.subTest(said):
                step = {STEP: f'hear(machine, "{said}")\n'}
                before = {GO: f'say("{said}")\n'} | step
                self.assertEqual(
                    words.taken(before, {GO: ""} | step),
                    [(f"{STEP}:1", lost)] if lost else [],
                )

    def test_what_is_still_said_or_no_more_waited_for_is_no_fault(self) -> None:
        after = WAITS.replace("on its disks", "of its version")
        before = {GO: SAID, STEP: WAITS}
        for now in (
            before,
            {GO: NEW, STEP: after},
            {GO: NEW, "modules/boot/mirror.nix": SAID, STEP: WAITS},
        ):
            with self.subTest(now=now):
                self.assertEqual(words.taken(before, now), [])

    def test_words_of_others_and_of_the_test_alone_are_no_fault(self) -> None:
        for before, step in (
            ({GO: NEW}, WAITS),
            ({GO: SAID}, 'message = "those on its disks are used"\n'),
            ({GO: f"// {SAID}"}, WAITS),
            ({"installer/program/repair_test.go": SAID}, WAITS),
            (
                {GO: 'run("git config get user.email")\n'},
                'run("git config get user.email")\n',
            ),
        ):
            with self.subTest(before=before, step=step):
                self.assertEqual(
                    words.taken({**before, STEP: step}, {GO: "", STEP: step}),
                    [],
                )


class Since(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.module = Path(folder.name).resolve() / "monados"
        self.words = self.module / "scripts/steps/words"
        self.words.parent.mkdir(parents=True)
        for file in (HERE / "words", HERE / "words.py"):
            shutil.copy(file, self.words.parent)
        for name in ("frame.bash", "since.bash"):
            shutil.copy(HERE.parent / name, self.module / "scripts")
        mise = self.module.parent / "bin/mise"
        mise.parent.mkdir()
        mise.write_text(f"#!/bin/sh\necho '{sys.executable}'\n", "utf-8")
        mise.chmod(0o755)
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
            "PATH": f"{mise.parent}:{os.environ['PATH']}",
            "XDG_CONFIG_HOME": "/dev/null",
        }
        self.git("init", "--quiet")
        self.commits({GO: SAID, STEP: WAITS})

    def git(self, *arguments: str) -> None:
        git = shutil.which("git")
        self.assertIsNotNone(git)
        subprocess.run(
            [str(git), "-C", self.module, *arguments],
            check=True,
            env=self.environment,
        )

    def commits(self, files: dict[str, str]) -> None:
        for name, text in files.items():
            (self.module / name).parent.mkdir(exist_ok=True, parents=True)
            (self.module / name).write_text(text, encoding="utf-8")
        self.git("add", ".")
        self.git("commit", "--quiet", "--message", "one")

    def says(self, since: str) -> tuple[int, str]:
        ended = subprocess.run(
            [self.words, "--since", since],
            capture_output=True,
            check=False,
            env=self.environment,
            text=True,
        )
        self.assertEqual(ended.stdout, "")
        return ended.returncode, ended.stderr

    def test_it_compares_with_where_the_work_left(self) -> None:
        self.git("branch", "work")
        self.commits({GO: NEW})
        status, said = self.says("HEAD^")
        self.assertEqual(status, 1)
        self.assertIn(f"and {STEP}:1 waits for it", said)
        self.assertEqual(self.says("HEAD"), (0, ""))
        self.git("branch", "main-of-now")
        self.git("checkout", "--quiet", "work")
        self.assertEqual(self.says("main-of-now"), (0, ""))

    def test_what_is_not_committed_counts(self) -> None:
        (self.module / GO).write_text(NEW, encoding="utf-8")
        self.assertEqual(self.says("HEAD")[0], 1)

    def test_a_sentence_moved_to_a_new_file_is_still_said(self) -> None:
        for name, text in ((GO, NEW), ("modules/boot/mirror.nix", SAID)):
            (self.module / name).parent.mkdir(exist_ok=True, parents=True)
            (self.module / name).write_text(text, encoding="utf-8")
        self.assertEqual(self.says("HEAD"), (0, ""))

    def test_no_sentence_waited_for_is_no_green(self) -> None:
        (self.module / STEP).unlink()
        status, said = self.says("HEAD")
        self.assertEqual(status, 1)
        self.assertIn("no test in a machine waits for a sentence", said)

    def test_the_steps_of_today_are_read(self) -> None:
        git = str(shutil.which("git"))
        today = words.of_today(git, str(HERE.parents[1]))
        steps = {place.split(":")[0] for place, _ in words.phrases(today)}
        self.assertIn("modules/disks/vm-test/server.py", steps)

    def test_a_commit_that_is_not_here_is_no_green(self) -> None:
        self.assertEqual(
            self.says("gone"), (69, "words: error: no such commit here: gone\n")
        )


if __name__ == "__main__":
    unittest.main()

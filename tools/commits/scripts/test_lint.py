# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import unittest
from itertools import starmap
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = Path(__file__).resolve().parent
ROOT = SCRIPTS.parents[2]
GUIDE = "https://github.com/andreaaazo/monad/blob/main/CONTRIBUTING.md#"
GIT = str(shutil.which("git"))
LONG = f"fix(repo): {'a' * 81}"
SIGNED = "gpgsig -----BEGIN SSH SIGNATURE-----\n -----END SSH SIGNATURE-----\n"
WHO = "A <a@example.com> 1700000000 +0000"
TAKEN = (("fix(repo): a", ""), ("feat(armorer)!: a b", "7"), (LONG, "1234"))
REFUSED = (
    ("Fix(repo): a", "", "type-case"),
    ("Merge branch 'a'", "", "type-empty"),
    ("fix(another): a", "", "scope-enum"),
    ("fix(repo): A", "", "subject-case"),
    ("fix(repo): a.", "", "subject-no-ending-punctuation"),
    ("fix: a", "", "scope-empty"),
    ("wish(repo): a", "", "type-enum"),
    (f"{LONG}a", "", "header-max-length-without-number"),
    (LONG, "12345678", "header-max-length"),
)


def lint(
    title: str, number: str = "", scripts: Path = SCRIPTS
) -> subprocess.Popen[str]:
    return subprocess.Popen(
        [scripts / "lint", "--title", title, "--number", number, "."],
        env=os.environ
        | {"MISE_TRUSTED_CONFIG_PATHS": f"{ROOT}:{scripts.parent}"},
        stderr=subprocess.STDOUT,
        stdout=subprocess.PIPE,
        text=True,
    )


class LintTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()

    def git(self, *words: str, given: str = "") -> str:
        return subprocess.run(
            [GIT, "-C", self.work, *words],
            capture_output=True,
            check=True,
            input=given,
            text=True,
        ).stdout.strip()

    def commit(
        self, message: str, parent: str = "", signature: str = ""
    ) -> str:
        tree = self.git("mktree")
        above = f"parent {parent}\n" if parent else ""
        made = self.git(
            *("hash-object", "-t", "commit", "-w", "--stdin"),
            given=f"tree {tree}\n{above}author {WHO}\ncommitter {WHO}\n"
            f"{signature}\n{message}\n",
        )
        self.git("update-ref", "HEAD", made)
        return made

    def history(self, *options: str, **settings: str) -> subprocess.Popen[str]:
        return subprocess.Popen(
            [SCRIPTS / "lint", *options, self.work],
            env=os.environ
            | {"MISE_TRUSTED_CONFIG_PATHS": str(ROOT)}
            | settings,
            stderr=subprocess.STDOUT,
            stdout=subprocess.PIPE,
            text=True,
        )

    def ends(self, status: int, run: subprocess.Popen[str]) -> str:
        said, _ = run.communicate(timeout=60)
        self.assertEqual(run.returncode, status, said)
        return said

    def test_a_good_title_passes_with_its_number_too(self) -> None:
        for run in list(starmap(lint, TAKEN)):
            self.ends(0, run)

    def test_each_wrong_title_is_refused_by_its_rule(self) -> None:
        for title, rule, run in [
            (title, rule, lint(title, number))
            for title, number, rule in REFUSED
        ]:
            with self.subTest(title):
                self.assertIn(f"[{rule}]", self.ends(3, run))

    def test_each_commit_without_a_signature_is_named(self) -> None:
        self.git("init", "--quiet")
        merged = self.commit("fix(repo): merged")
        self.git("update-ref", "refs/remotes/upstream/main", merged)
        self.ends(0, self.history())
        signed = self.commit("fix(repo): signed", merged, SIGNED)
        self.ends(0, self.history())
        first = self.commit("fix(repo): first\n\ngpgsig no", signed)
        self.commit("fix(repo): last", first)
        said = self.ends(65, self.history())
        for subject in ("first", "last"):
            self.assertRegex(said, rf"\n  [0-9a-f]+ fix\(repo\): {subject}\n")
        self.assertNotIn("merged", said)
        self.assertNotIn("signed\n", said)
        self.assertIn(f"{GUIDE}sign-your-commits", said)

    def test_only_the_main_of_the_repository_holds_what_is_merged(self) -> None:
        self.git("init", "--quiet")
        merged = self.commit("fix(repo): merged")
        self.git("update-ref", "refs/remotes/origin/main", merged)
        self.ends(0, self.history())
        pushed = self.commit("fix(repo): pushed", merged)
        self.git("update-ref", "refs/remotes/origin/fix/main", pushed)
        self.ends(65, self.history())
        self.git("update-ref", "refs/remotes/origin/main", pushed)
        self.git("update-ref", "refs/remotes/upstream/main", merged)
        self.ends(65, self.history())

    def test_only_the_messages_main_holds_are_judged(self) -> None:
        self.git("init", "--quiet")
        merged = self.commit("fix(repo): merged")
        self.git("update-ref", "refs/remotes/upstream/main", merged)
        self.assertNotIn("not judged", self.ends(0, self.history()))
        wrong = self.commit("Update README.md", merged, SIGNED)
        said = self.ends(0, self.history())
        self.assertIn("commits upstream/main does not hold: 1. The", said)
        self.assertIn("[type-empty]", self.ends(3, self.history("--all")))
        self.git("update-ref", "refs/remotes/upstream/main", wrong)
        self.commit("fix(repo): last", wrong, SIGNED)
        self.assertIn("[type-empty]", self.ends(3, self.history()))
        self.git("update-ref", "refs/remotes/upstream/main", merged)
        self.commit("fix(repo): another history")
        self.assertIn("no commit in common", self.ends(66, self.history()))

    def test_a_long_line_that_github_adds_is_not_judged(self) -> None:
        self.git("init", "--quiet")
        author = f"Co-authored-by: {'A' * 60} <{'a' * 60}@example.com>"
        self.commit(f"fix(repo): a (#7)\n\n{author}", signature=SIGNED)
        self.ends(0, self.history())
        self.commit(f"fix(repo): a (#7)\n\n{'a ' * 60}", signature=SIGNED)
        self.ends(0, self.history())

    def test_the_colours_of_the_machine_hide_no_commit(self) -> None:
        self.git("init", "--quiet")
        self.commit("fix(repo): unsigned")
        coloured = {
            "GIT_CONFIG_COUNT": "1",
            "GIT_CONFIG_KEY_0": "color.ui",
            "GIT_CONFIG_VALUE_0": "always",
        }
        self.ends(65, self.history(**coloured))

    def test_a_wrong_message_is_refused_with_its_signature(self) -> None:
        self.git("init", "--quiet")
        self.commit("Update README.md", signature=SIGNED)
        said = self.ends(3, self.history())
        self.assertIn("[type-empty]", said)
        self.assertIn(f"{GUIDE}names", said)

    def test_the_guide_has_the_sections_the_errors_name(self) -> None:
        guide = (ROOT / "CONTRIBUTING.md").read_text()
        for section in ("## Names\n", "### Sign Your Commits\n"):
            self.assertIn(f"\n{section}", guide)

    def test_a_title_whose_type_is_not_read_is_refused(self) -> None:
        module = self.work / "commits"
        shutil.copytree(SCRIPTS.parent, module)
        reader = module / "scripts/type"
        reader.write_text('#!/bin/sh\n[ "$2" != "fix(repo): a" ] || exit 65\n')
        self.ends(65, lint("fix(repo): a", scripts=module / "scripts"))

    def test_the_type_is_the_word_before_the_scope(self) -> None:
        for header, read in (("feat(a)!: b (c)", "feat\n"), ("fix: a (b)", "")):
            ended = subprocess.run(
                [SCRIPTS / "type", header],
                capture_output=True,
                check=False,
                text=True,
            )
            self.assertEqual(ended.stdout, read)
            self.assertEqual(ended.returncode, 0 if read else 65)

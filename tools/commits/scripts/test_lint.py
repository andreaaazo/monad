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
LONG = f"fix(repo): {'a' * 81}"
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

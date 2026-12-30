# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

CHECK = Path(__file__).resolve().parent / "check"
TOOL = """#!/usr/bin/env bash
printf '%s\\n' "${0##*/} $*" >>"${PWD}/ran"
exit "$(<"${0}.ends")"
"""
FMT = "fmt --check -- -a b"
LINT = "lint -- -a b"
ENDS = {
    (0, 0): (0, [FMT, LINT]),
    (1, 0): (1, [FMT, LINT]),
    (0, 1): (1, [FMT, LINT]),
    (1, 1): (1, [FMT, LINT]),
    (0, 2): (2, [FMT, LINT]),
    (1, 69): (69, [FMT, LINT]),
    (2, 0): (2, [FMT]),
}
FORMATTERS = (("--formatter", "/a b"), ("--formatter=/a b",), ("--formatter=",))
MISUSES = {
    "missing required argument: LANGUAGE": (),
    "missing required argument: DIRECTORY": ("a",),
    "unexpected argument: c": ("a", "b", "c"),
    "unknown option: --a": ("--a", "a", "b"),
    "for the language: none": ("none", "b"),
    "for the language: format": ("format", "b"),
    "option requires an argument: --formatter": ("--formatter",),
    "no fmt to give --formatter to: lint": ("--formatter=", "lint", "b"),
    "for the language: ../scripts/a": ("../scripts/a", "b"),
}


class CheckTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.scripts = Path(folder.name) / "scripts"
        self.scripts.mkdir()
        shutil.copy(CHECK, self.scripts)
        for name in ("a/fmt", "a/lint", "format/fmt", "lint/lint"):
            tool = self.scripts / name
            tool.parent.mkdir(exist_ok=True)
            tool.write_text(TOOL)
            tool.chmod(0o755)

    def ends(self, status: int, *arguments: str) -> str:
        ended = subprocess.run(
            [self.scripts / "check", *arguments],
            capture_output=True,
            check=False,
            cwd=self.scripts,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stderr

    def test_it_ends_as_the_worse_of_the_two(self) -> None:
        for (fmt, lint), (status, ran) in ENDS.items():
            with self.subTest(fmt=fmt, lint=lint):
                (self.scripts / "a/fmt.ends").write_text(str(fmt))
                (self.scripts / "a/lint.ends").write_text(str(lint))
                self.ends(status, "a", "--", "-a b")
                log = self.scripts / "ran"
                self.assertEqual(log.read_text().splitlines(), ran)
                log.unlink()

    def ran(self, *arguments: str) -> list[str]:
        for name in ("a/fmt", "a/lint", "lint/lint"):
            (self.scripts / f"{name}.ends").write_text("0")
        self.ends(0, *arguments)
        log = self.scripts / "ran"
        lines = log.read_text().splitlines()
        log.unlink()
        return lines

    def test_a_formatter_reaches_the_fmt_alone(self) -> None:
        for options in FORMATTERS:
            with self.subTest(options):
                self.assertEqual(
                    self.ran(*options, "a", "."),
                    [f"fmt --check {' '.join(options)} -- .", "lint -- ."],
                )

    def test_a_language_with_no_fmt_has_its_lint_alone(self) -> None:
        self.assertEqual(self.ran("lint", "."), ["lint -- ."])

    def test_a_fmt_that_cannot_run_is_not_skipped(self) -> None:
        (self.scripts / "a/fmt").chmod(0o644)
        self.assertIn("denied", self.ends(126, "a", "."))

    def test_the_help_ends_well_and_runs_nothing(self) -> None:
        self.assertEqual(self.ends(0, "--help"), "")
        self.assertFalse((self.scripts / "ran").exists())

    def test_a_wrong_call_runs_nothing(self) -> None:
        for said, arguments in MISUSES.items():
            with self.subTest(said):
                self.assertIn(said, self.ends(64, *arguments))
                self.assertFalse((self.scripts / "ran").exists())


if __name__ == "__main__":
    unittest.main()

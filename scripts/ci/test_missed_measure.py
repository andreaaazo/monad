# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPT = Path(__file__).resolve().parent / "missed-measure"
WARNING = (
    "::warning title=disks-server was not measured::"
    "Its run failed, and its history has no entry yet: see the summary.\n"
)
TITLE = "disks-server was not measured. The end of its log:\n\n"
HOSTILE = (
    b"```\n</pre><img src=x>\n::error::from the log\n\n# a heading\n"
    b"plain\r# after a return\n"
    b"\x1b[1m\x1b[32mgreen\x1b[0m \x1b[0;1;38:5:185mgold\x1b[0m\n"
    b"\xff\xc3\xa8\x1b]0;a title\x07\tend\n"
)
TEXT = (
    "    ```\n    </pre><img src=x>\n    ::error::from the log\n    \n"
    "    # a heading\n    plain# after a return\n    green gold\n"
    "    ]0;a title\tend\n"
)


class MissedMeasure(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.log = Path(folder.name) / "run.log"
        self.summary = Path(folder.name) / "summary.md"
        self.environment = os.environ | {
            "GITHUB_STEP_SUMMARY": str(self.summary)
        }

    def run_on(self, benchmark: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [SCRIPT, benchmark, self.log],
            capture_output=True,
            check=False,
            env=self.environment,
            text=True,
        )

    def summed_up(self) -> str:
        ended = self.run_on("disks-server")
        self.assertEqual(ended.returncode, 0, ended.stderr)
        self.assertEqual(ended.stdout, WARNING)
        return self.summary.read_text(encoding="ascii")

    def refuses(self, benchmark: str, status: int, message: str) -> None:
        ended = self.run_on(benchmark)
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.assertEqual(ended.stdout, "")
        self.assertIn(message, ended.stderr)
        self.assertFalse(self.summary.exists())

    def test_it_warns_with_the_last_60_lines(self) -> None:
        self.log.write_text("".join(f"{line}\n" for line in range(100)))
        last = "".join(f"    {line}\n" for line in range(40, 100))
        self.assertEqual(self.summed_up(), TITLE + last)

    def test_a_line_of_the_log_is_only_text(self) -> None:
        self.log.write_bytes(HOSTILE)
        self.assertEqual(self.summed_up(), TITLE + TEXT)

    def test_a_long_line_is_cut(self) -> None:
        self.log.write_text("a" * 1000 + "\n" + "b" * 1001 + "\n")
        lines = f"    {'a' * 1000}\n    {'b' * 1000}\n"
        self.assertEqual(self.summed_up(), TITLE + lines)

    def test_a_run_with_no_log_still_warns(self) -> None:
        self.assertEqual(
            self.summed_up(),
            "disks-server was not measured, and its run left no log.\n",
        )

    def test_what_is_no_name_of_a_benchmark_is_refused(self) -> None:
        for benchmark in ("", "a::error::b", "a\n::error::b"):
            with self.subTest(benchmark):
                self.refuses(benchmark, 64, "is not the name of a benchmark")

    def test_without_a_summary_it_fails(self) -> None:
        del self.environment["GITHUB_STEP_SUMMARY"]
        self.refuses("disks-server", 78, "GITHUB_STEP_SUMMARY is missing")


if __name__ == "__main__":
    unittest.main()

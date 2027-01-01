# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

ADD = Path(__file__).resolve().parent / "add"


class Add(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.there = Path(folder.name)
        self.left = self.there / "run.json"

    def add(self) -> tuple[int, str]:
        done = subprocess.run(
            [ADD, "--to", self.there, "memory", self.left, "/gone/page.md"],
            check=False,
            stderr=subprocess.PIPE,
            text=True,
        )
        return done.returncode, done.stderr

    def write(self, *names: str) -> None:
        for name in names:
            file = self.there / name
            file.parent.mkdir(parents=True, exist_ok=True)
            file.touch()

    def test_a_run_that_left_nothing_is_named(self) -> None:
        self.write(
            "benchmarks/results/memory.jsonl",
        )
        status, said = self.add()
        self.assertEqual(status, 66)
        self.assertIn(f"readable file not found: {self.left}\n", said)

    def test_a_green_run_is_taken_before_a_red_one_with_its_own_page(
        self,
    ) -> None:
        self.write(
            "benchmarks/results/memory.jsonl",
            "run.json",
            "run.json.red",
        )
        status, said = self.add()
        self.assertEqual(status, 66)
        self.assertIn("readable file not found: /gone/page.md", said)

    def test_a_red_run_needs_no_page_of_its_own(self) -> None:
        self.write("benchmarks/results/memory.jsonl", "run.json.red")
        status, said = self.add()
        self.assertEqual(status, 65)
        self.assertNotIn("not found", said)


if __name__ == "__main__":
    unittest.main()

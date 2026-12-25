# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import subprocess
import unittest
from pathlib import Path

ADD = Path(__file__).resolve().parent / "add"


def add(run: str) -> tuple[int, str]:
    done = subprocess.run(
        [ADD, "memory", run, "/gone/page.md"],
        check=False,
        stderr=subprocess.PIPE,
        text=True,
    )
    return done.returncode, done.stderr


class Add(unittest.TestCase):
    def test_a_red_run_is_refused_by_its_name(self) -> None:
        status, said = add("/gone/run.json.red")
        self.assertEqual(status, 65)
        self.assertIn("a red run never enters the history", said)

    def test_a_green_run_is_not_refused_by_its_name(self) -> None:
        status, said = add("/gone/run.json")
        self.assertEqual(status, 66)
        self.assertIn("readable file not found: /gone/run.json", said)


if __name__ == "__main__":
    unittest.main()

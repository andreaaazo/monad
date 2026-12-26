# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

MODULE = Path(__file__).resolve().parents[2]
FILES = ("flake.lock", "scripts/flake/check", "tests/evaluated.nix")
GOOD = {"attr": "test-slice.boot", "drvPath": "/nix/store/a.drv"}
BAD = {"attr": "test-slice.ssh", "error": "it says ''no'' to ${x}\nand why"}
MOST = 10 * 1024
NIX = """#!/usr/bin/env bash
if [[ " $* " == *' build '* ]]; then
  echo "${WORK}"
  exit
fi
echo "${GC_MAXIMUM_HEAP_SIZE:-none}" >"${WORK}/heap"
exit "${CHECK}"
"""
JOBS = """#!/usr/bin/env bash
printf '%s\\n' "$@" >"${WORK}/words"
cat "${WORK}/answer"
exit "${JOBS}"
"""


class CheckTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        for name in FILES:
            file = self.work / "repo/monados" / name
            file.parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(MODULE / name, file)
        (self.work / "bin").mkdir()
        for name, text in (("nix", NIX), ("nix-eval-jobs", JOBS)):
            program = self.work / "bin" / name
            program.write_text(text)
            program.chmod(0o755)
        (self.work / "bin/jq").symlink_to(str(shutil.which("jq")))

    def ends(
        self, *answers: dict[str, str], check: int = 0, jobs: int = 0
    ) -> tuple[int, str]:
        lines = "".join(f"{json.dumps(answer)}\n" for answer in answers)
        (self.work / "answer").write_text(lines)
        ended = subprocess.run(
            [self.work / "repo/monados/scripts/flake/check"],
            capture_output=True,
            check=False,
            env=os.environ
            | {
                "CHECK": str(check),
                "JOBS": str(jobs),
                "PATH": f"{self.work}/bin:{os.environ['PATH']}",
                "WORK": str(self.work),
            },
            text=True,
            timeout=60,
        )
        return ended.returncode, ended.stderr

    def test_it_is_green_when_every_test_evaluates(self) -> None:
        self.assertEqual(self.ends(GOOD), (0, ""))

    def test_a_test_that_does_not_evaluate_is_named(self) -> None:
        status, said = self.ends(GOOD, BAD)
        self.assertEqual(status, 1)
        self.assertIn(f"{BAD['attr']}: {BAD['error']}", said)

    def test_no_answer_is_an_error(self) -> None:
        self.assertEqual(self.ends()[0], 70)

    def test_an_evaluator_that_stops_is_an_error(self) -> None:
        self.assertEqual(self.ends(GOOD, jobs=1)[0], 70)

    def test_a_flake_that_does_not_check_is_an_error(self) -> None:
        self.assertEqual(self.ends(GOOD, check=1)[0], 1)

    def test_both_evaluations_have_a_limit_of_memory(self) -> None:
        self.ends(GOOD)
        heap = (self.work / "heap").read_text().strip()
        self.assertRegex(heap, r"^\d+G$")
        self.assertLessEqual(int(heap[:-1]) * 1024, MOST)
        words = (self.work / "words").read_text().splitlines()
        workers, memory = (
            int(words[words.index(name) + 1])
            for name in ("--workers", "--max-memory-size")
        )
        self.assertLessEqual(workers * memory, MOST)


if __name__ == "__main__":
    unittest.main()

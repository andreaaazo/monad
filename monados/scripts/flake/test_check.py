# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import itertools
import os
import shutil
import subprocess
import time
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

MODULE = Path(__file__).resolve().parents[2]
FILES = (
    "flake.lock",
    "scripts/flake/check",
    "scripts/frame.bash",
    "scripts/pinned.bash",
)
TESTS = ("benchmark-boot", *(f"test-slice.s{number}" for number in range(8)))
BESIDE_ITS_HEAP = 600
MOST = 13 * 1024
UNITS = {"G": 1024, "M": 1}
STRICT = "--option abort-on-warn true --store dummy://?read-only=false "
NIX = """#!/usr/bin/env bash
if [[ $* == *" --inputs-from path:${WORK}/repo/monados nixpkgs#nix^out" ]]; then
  echo "${WORK}/pinned"
  exit
fi
[[ ${0} == "${WORK}/pinned/bin/nix" ]] || exit 3
flake="git+file://${WORK}/repo?dir=monados&exportIgnore=1&shallow=1"
[[ " $* " == *" ${flake}"[\\ \\#]* ]] || exit 3
echo "$*" >>"${WORK}/calls"
if [[ " $* " == *' flake check '* ]]; then
  echo "${GC_MAXIMUM_HEAP_SIZE:-none}" >"${WORK}/heap"
  exit "${CHECK}"
fi
if [[ " $* " == *' --apply '* ]]; then
  echo -n "${NAMES}"
  exit "${LIST}"
fi
name=${!#}
name=${name#*#lib.evaluated.\\"}
name=${name%\\".drvPath}
echo "${name} ${GC_MAXIMUM_HEAP_SIZE:-none}" >>"${WORK}/evaluated"
echo 1 >>"${WORK}/at"
echo $$ >>"${WORK}/pids"
[[ -z ${SLEEP:-} ]] || exec sleep "${SLEEP}"
sleep 0.3
[[ ${name} != "${KILLED}" ]] || kill -KILL $$
echo -1 >>"${WORK}/at"
[[ " ${BAD} " != *" ${name} "* ]] || {
  echo "${name} says ''no'' to \\${x}"
  exit 1
}
"""


def alive(process: int) -> bool:
    try:
        os.kill(process, 0)
    except ProcessLookupError:
        return False
    return True


def wait_until(holds: Callable[[], bool]) -> None:
    end = time.monotonic() + 10
    while not holds():
        if time.monotonic() > end:
            raise TimeoutError
        time.sleep(0.05)


class CheckTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        for name in FILES:
            file = self.work / "repo/monados" / name
            file.parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(MODULE / name, file)
        for name in ("bin", "pinned/bin", "tmp"):
            (self.work / name).mkdir(parents=True)
        for name in ("bin", "pinned/bin"):
            nix = self.work / name / "nix"
            nix.write_text(NIX)
            nix.chmod(0o755)
        (self.work / "evaluated").touch()

    def environment(self, **said: str) -> dict[str, str]:
        return {
            **os.environ,
            "BAD": "",
            "CHECK": "0",
            "KILLED": "",
            "LIST": "0",
            "NAMES": "\n".join(TESTS),
            "PATH": f"{self.work}/bin:{os.environ['PATH']}",
            "TMPDIR": str(self.work / "tmp"),
            "WORK": str(self.work),
            **said,
        }

    def ends(
        self,
        bad: tuple[str, ...] = (),
        check: int = 0,
        killed: str = "",
        names: tuple[str, ...] = TESTS,
        reads: int = 0,
    ) -> tuple[int, str]:
        ended = subprocess.run(
            [self.work / "repo/monados/scripts/flake/check"],
            capture_output=True,
            check=False,
            env=self.environment(
                BAD=" ".join(bad),
                CHECK=str(check),
                KILLED=killed,
                LIST=str(reads),
                NAMES="\n".join(names),
            ),
            text=True,
            timeout=60,
        )
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        return ended.returncode, ended.stderr

    def evaluated(self) -> list[str]:
        lines = (self.work / "evaluated").read_text().splitlines()
        return sorted(line.split()[0] for line in lines)

    def test_it_is_green_when_every_test_evaluates_once(self) -> None:
        self.assertEqual(self.ends(), (0, ""))
        self.assertEqual(self.evaluated(), sorted(TESTS))

    def test_each_test_that_does_not_evaluate_is_named(self) -> None:
        for bad in ((TESTS[0],), (TESTS[-1],), TESTS):
            with self.subTest(bad=bad):
                (self.work / "evaluated").write_text("")
                status, said = self.ends(bad)
                self.assertEqual(status, 1)
                for name in TESTS:
                    told = f"{name} does not evaluate:\n{name} says ''no'' to"
                    self.assertEqual(told in said, name in bad)
                self.assertEqual(self.evaluated(), sorted(TESTS))

    def test_stopping_it_stops_every_evaluation(self) -> None:
        pids = self.work / "pids"
        pids.touch()
        begun = subprocess.Popen(
            [self.work / "repo/monados/scripts/flake/check"],
            env=self.environment(SLEEP="30"),
            stderr=subprocess.DEVNULL,
        )
        self.addCleanup(begun.kill)
        wait_until(lambda: len(pids.read_text().splitlines()) > 1)
        begun.terminate()
        self.assertEqual(begun.wait(10), 143)
        evaluations = [int(pid) for pid in pids.read_text().split()]
        wait_until(lambda: not any(map(alive, evaluations)))
        self.assertEqual(list((self.work / "tmp").iterdir()), [])

    def test_a_test_whose_nix_is_killed_says_so(self) -> None:
        status, said = self.ends(killed=TESTS[1])
        self.assertEqual(status, 1)
        self.assertIn(
            f"{TESTS[1]} does not evaluate:\nnix ended with status 137", said
        )

    def test_a_warning_is_an_error_and_the_store_is_empty(self) -> None:
        self.ends()
        calls = (self.work / "calls").read_text().splitlines()
        self.assertEqual(len(calls), len(TESTS) + 2)
        for call in calls:
            self.assertIn(STRICT, call)

    def test_no_test_reads_what_its_evaluation_would_write(self) -> None:
        self.ends()
        calls = (self.work / "calls").read_text().splitlines()
        alone = [call for call in calls if call.endswith(".drvPath")]
        self.assertEqual(len(alone), len(TESTS))
        for call in alone:
            self.assertIn(" --read-only ", call)

    def test_no_test_is_an_error(self) -> None:
        status, said = self.ends(names=())
        self.assertEqual(status, 70)
        self.assertIn("no test in lib.evaluated", said)

    def test_names_that_do_not_evaluate_are_an_error(self) -> None:
        self.assertEqual(self.ends(reads=1)[0], 1)

    def test_a_flake_that_does_not_check_is_an_error(self) -> None:
        self.assertEqual(self.ends(check=1)[0], 1)
        self.assertEqual(self.evaluated(), [])

    def test_both_evaluations_have_a_limit_of_memory(self) -> None:
        self.ends()
        lines = (self.work / "evaluated").read_text().splitlines()
        heaps = {line.split()[1] for line in lines}
        self.assertEqual(len(heaps), 1)
        steps = map(int, (self.work / "at").read_text().split())
        at_once = max(itertools.accumulate(steps))
        self.assertGreater(at_once, 1)
        flake = (self.work / "heap").read_text().strip()
        for heap, processes in ((flake, 1), (heaps.pop(), at_once)):
            self.assertRegex(heap, r"^\d+[GM]$")
            held = int(heap[:-1]) * UNITS[heap[-1]]
            whole = (held + BESIDE_ITS_HEAP) * processes
            self.assertLessEqual(whole, MOST)


if __name__ == "__main__":
    unittest.main()

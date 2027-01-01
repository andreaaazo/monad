# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import subprocess  # ruff: ignore[S404] # The line is read by the shell of this PC.
import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

sys.path.extend(
    str(Path(__file__).resolve().parents[1] / folder)
    for folder in ("benchmarks", "roles/benchmark")
)

import measures
import rest

MEMORY = """\
MemTotal:        2007652 kB
MemFree:         1507328 kB
MemAvailable:    1736704 kB
AnonPages:         32972 kB
Shmem:              7420 kB
Slab:              56840 kB
KernelStack:        2400 kB
PageTables:         2948 kB
Percpu:             1240 kB
"""
SPARE = """\
              count:    117
              count:    1000
"""
SAID = f"""{MEMORY}{SPARE}programs:
  6914 systemd
 10823 systemd-journal
 37992 chronyd
  3860 @monad-guard
  9082 systemd-resolve
  5450 (sd-pam) of one
"""
USED = (2007652 - 1736704 - 4 * 1117) / 1024
BEFORE = SAID.replace("1736704", "1709670")
TOLD = (
    "at rest {} MiB of memory are in use, 267 at most. In MiB, by kind:"
    " AnonPages 32, Shmem 7, Slab 56, PageTables 3, KernelStack 2, Percpu 1;"
    " the largest programs: chronyd 37, systemd-journal 11, systemd-resolve 9,"
    " systemd 7, (sd-pam) of one 5."
)
WRONG = (
    f"{TOLD.format('286.6')} Take away what nobody needs, or write the new"
    " limit in tests/rest.py"
)


def said_here(line: str) -> str:
    return subprocess.run(  # ruff: ignore[S603] # Every word is of this repo.
        ("/bin/sh", "-c", line), capture_output=True, check=True, text=True
    ).stdout


class AtRest(unittest.TestCase):
    def test_counts_as_the_benchmark_of_the_server(self) -> None:
        said = f"200.5 300.1\ncpu0 0 0 0 0 0 0 1 2 3\n{MEMORY}{SPARE}"
        self.assertAlmostEqual(rest.in_use(SAID), USED)
        self.assertAlmostEqual(measures.reading(said).memory, USED)

    def test_reads_what_the_benchmark_of_the_server_reads(self) -> None:
        ours, its = (
            [line.split()[0] for line in said_here(line).splitlines()]
            for line in (rest.MEMORY, measures.READ)
        )
        self.assertIn("MemAvailable:", ours)
        self.assertIn("count:", ours)
        self.assertEqual(ours, its[-len(ours) :])
        self.assertTrue(rest.READ.startswith(f"{rest.MEMORY}; "))

    def test_passes_the_role_of_today_and_not_the_one_of_before(self) -> None:
        for said, used, wrong in (
            (SAID, "260.2", []),
            (BEFORE, "286.6", [WRONG]),
        ):
            with self.subTest(used=used):
                log = mock.Mock()
                self.assertEqual(rest.past(said, log), wrong)
                log.assert_called_once_with(TOLD.format(used))

    def test_says_when_nobody_read_it(self) -> None:
        for said in ("", "no answer", MEMORY, f"{MEMORY}{SPARE}programs:\n"):
            with self.subTest(said=said):
                self.assertEqual(
                    rest.past(said, mock.Mock()),
                    [f"nobody read the memory at rest: {said!r}"],
                )

    def test_nobody_is_in_while_the_machine_rests(self) -> None:
        asked = []

        def read(name: str, command: str) -> str:
            asked.append((name, command))
            return BEFORE

        clock = SimpleNamespace(
            sleep=lambda seconds: asked.append(("sleep", seconds))
        )
        with mock.patch.object(rest, "time", clock):
            told = rest.rests(read, mock.Mock(), "sudo")
        self.assertEqual(told, [WRONG])
        self.assertEqual(
            [asked[0][0], *asked[1:]],
            [
                "leave-it-alone",
                ("sleep", 200),
                ("memory-at-rest", "cat /run/at-rest"),
            ],
        )
        self.assertRegex(
            asked[0][1],
            r"^sudo systemd-run .* --setenv=PATH .*:/run/at-rest sh -c"
            r" 'sleep 180; cat ",
        )


if __name__ == "__main__":
    unittest.main()

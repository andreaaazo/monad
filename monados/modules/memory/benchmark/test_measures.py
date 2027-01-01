# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import json
import sys
import unittest
from pathlib import Path
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
measures = importlib.import_module("measures")

PROGRAM = (
    "[   54.322793] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),"
    "cpuset=/,mems_allowed=0,global_oom,"
    "task_memcg=/system.slice/program.service,task=fio,pid=866,uid=0"
)
REAPED = (
    "[   54.343398] Out of memory: Killed process 866 (fio) "
    "total-vm:229340kB, anon-rss:16kB, file-rss:8kB, shmem-rss:0kB, UID:0 "
    "pgtables:120kB oom_score_adj:1000"
)
NSNCD = (
    "[   59.876138] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),"
    "cpuset=/,mems_allowed=0,global_oom,"
    "task_memcg=/system.slice/nscd.service,task=nsncd,pid=645,uid=998"
)
SHELL = (
    "[   65.225363] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),"
    "cpuset=/,mems_allowed=0,global_oom,"
    "task_memcg=/system.slice/backdoor.service,task=base64,pid=862,uid=0"
)
NAMED_LIKE_THE_PROGRAM = (
    "[   60.000000] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),"
    "cpuset=/,mems_allowed=0,global_oom,"
    "task_memcg=/system.slice/program.service-x.service,task=x,pid=1,uid=0"
)
IN_THE_LIMIT_OF_THE_PROGRAM = (
    "[   60.000000] oom-kill:constraint=CONSTRAINT_MEMCG,nodemask=(null),"
    "cpuset=/,mems_allowed=0,oom_memcg=/system.slice/program.service,"
    "task_memcg=/system.slice/nscd.service,task=nsncd,pid=645,uid=998"
)
WITHOUT_A_GROUP = (
    "[   60.000000] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),"
    "cpuset=/,mems_allowed=0,global_oom,task=fio,pid=866,uid=0"
)
MORE = "the kernel killed more than the program: "
UNSAID = "the program was killed, and the kernel log does not say so"


def faults(*lines: str, killed: bool) -> list[str]:
    return measures.kernel_faults("\n".join(lines), killed=killed)


class KernelFaultsTest(unittest.TestCase):
    def test_the_kill_of_the_program_alone_is_no_fault(self) -> None:
        self.assertEqual(faults(PROGRAM, REAPED, killed=True), [])

    def test_no_kill_is_no_fault(self) -> None:
        self.assertEqual(faults(REAPED, killed=False), [])

    def test_each_other_process_killed_is_named(self) -> None:
        self.assertEqual(
            faults(PROGRAM, REAPED, NSNCD, SHELL, killed=True),
            [MORE + NSNCD, MORE + SHELL],
        )

    def test_a_unit_whose_name_starts_as_the_program_is_another(self) -> None:
        self.assertEqual(
            faults(PROGRAM, NAMED_LIKE_THE_PROGRAM, killed=True),
            [MORE + NAMED_LIKE_THE_PROGRAM],
        )

    def test_a_kill_within_the_limit_of_the_program_is_another(self) -> None:
        self.assertEqual(
            faults(PROGRAM, IN_THE_LIMIT_OF_THE_PROGRAM, killed=True),
            [MORE + IN_THE_LIMIT_OF_THE_PROGRAM],
        )

    def test_a_kill_without_its_group_is_a_fault(self) -> None:
        self.assertEqual(
            faults(PROGRAM, WITHOUT_A_GROUP, killed=True),
            [MORE + WITHOUT_A_GROUP],
        )

    def test_a_kill_of_the_program_missing_from_the_log_is_a_fault(
        self,
    ) -> None:
        self.assertEqual(faults(REAPED, killed=True), [UNSAID])

    def test_another_kill_does_not_stand_for_the_program(self) -> None:
        self.assertEqual(
            faults(NSNCD, killed=True),
            [MORE + NSNCD, UNSAID],
        )


def results(
    written: float = 500,
    *,
    with_a_disk: float | None = 5,
    without: float | None = 5,
) -> dict[str, measures.Result]:
    return {
        name: measures.Result(
            kernel=10,
            runs={
                content: measures.Program(written=program, wait=wait)
                for content in (measures.SHRINKS, "does not shrink")
            },
        )
        for name, program, wait in (
            ("disk_before", 1000, 5),
            ("disk_after", written, with_a_disk),
            ("ram_before", None, None),
            ("ram_after", None, without),
        )
    }


class LostEffectsTest(unittest.TestCase):
    def test_each_effect_that_is_lost_is_named(self) -> None:
        for found, said in (
            (results(), []),
            (
                results(with_a_disk=None),
                ["the program is killed with a swap disk"],
            ),
            (
                results(without=None),
                ["the program is killed again without a swap disk"],
            ),
        ):
            with self.subTest(said=said):
                self.assertEqual(measures.lost_effects(found), said)


def told(written: float) -> str:
    found = results(written)
    machines = [mock.Mock() for _ in found]
    for machine, name in zip(machines, found, strict=True):
        machine.name = name
        machine.succeed.return_value = json.dumps(
            {"settings": {}, "versions": {}}
        )
    with mock.patch.multiple(
        measures,
        history=mock.DEFAULT,
        measure=lambda machine: found[machine.name],
        report=mock.DEFAULT,
        Run=mock.DEFAULT,
    ) as patched:
        try:
            measures.main(mock.Mock(), machines)
        except AssertionError as error:
            said = str(error)
        else:
            said = "nothing"
    patched["history"].record.assert_called_once()
    return said


class RedTest(unittest.TestCase):
    def test_an_effect_that_is_lost_turns_the_benchmark_red_once_recorded(
        self,
    ) -> None:
        self.assertEqual(told(500), "nothing")
        self.assertEqual(
            told(501),
            "the swap disk is no longer spared: 501 MiB of 1000",
        )

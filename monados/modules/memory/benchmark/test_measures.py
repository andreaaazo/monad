# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from pathlib import Path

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

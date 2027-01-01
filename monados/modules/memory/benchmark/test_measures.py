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


def lost(
    fills: float | None, spared: float = 0, killed: float | None = None
) -> list[str]:
    found: list[str] = measures.lost_effects(
        {
            name: measures.Result(
                kernel=10,
                runs={
                    measures.SHRINKS: measures.Program(
                        written=program, wait=wait
                    )
                },
            )
            for name, program, wait in (
                ("disk_before", fills, 5),
                ("disk_after", spared, 5),
                ("ram_before", None, killed),
                ("ram_after", None, 5),
            )
        }
    )
    return found


class ReferenceTest(unittest.TestCase):
    def test_a_memory_that_nothing_fills_is_no_measure(self) -> None:
        self.assertEqual(lost(500), [])
        self.assertEqual(
            lost(499),
            [
                (
                    "NixOS writes 499 MiB to the swap disk, at least 500:"
                    " nothing filled the memory, or NixOS has our setting now"
                )
            ],
        )

    def test_a_program_that_nixos_keeps_alive_is_no_measure(self) -> None:
        self.assertEqual(
            lost(1000, killed=5),
            [
                (
                    "NixOS no longer kills the program without a swap disk:"
                    " nothing filled the memory, or NixOS has our setting now"
                )
            ],
        )


def machine(wait: float | None) -> measures.Result:
    return measures.Result(
        kernel=10,
        runs={measures.SHRINKS: measures.Program(written=None, wait=wait)},
    )


class MeasuresTest(unittest.TestCase):
    def test_a_wait_is_kept_where_nixos_kills_the_program(self) -> None:
        label = "Data that shrinks to a third, 99 reads of 100 under"
        for nixos, monados, kept in (
            (None, 97, {"monados": [97]}),
            (289, 102, {"NixOS default": [289], "monados": [102]}),
            (289, None, {"NixOS default": [289]}),
        ):
            with self.subTest(kept=kept):
                found = measures.measures_of(machine(nixos), machine(monados))
                self.assertEqual(found[label].samples, kept)
        self.assertNotIn(
            label, measures.measures_of(machine(None), machine(None))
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


def told(written: float) -> list[str]:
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
        measures.main(mock.Mock(), machines)
    patched["history"].record.assert_called_once()
    lost: list[str] = patched["history"].record.call_args.args[4]
    return lost


class RedTest(unittest.TestCase):
    def test_an_effect_that_is_lost_is_recorded_as_a_red(
        self,
    ) -> None:
        self.assertEqual(told(500), [])
        self.assertEqual(
            told(501),
            ["the swap disk is no longer spared: 501 MiB of 1000"],
        )

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import json
import os
import subprocess  # ruff: ignore[S404] # A test runs the command that the client gets.
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import ClassVar
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[2] / "benchmarks"))
measures = importlib.import_module("measures")

SAID = """\
200.50 790.00
version 17
timestamp 4294892296
cpu0 0 0 0 0 0 0 1500000000 7 9
domain0 MC 3 0 0 0 0 0 0 0 0
cpu1 0 0 0 0 0 0 500000000 7 9
MemTotal:        2048000 kB
MemFree:         1024000 kB
MemAvailable:    1536000 kB
HugePages_Total:       0
              count:    1000
              count:    24
"""

MORE_WORK = (
    "at rest the processor works 0.60% of one core, and 0.40% on plain NixOS"
)
LEGS = "journal_sectors:16072\n" * 8
HELD = 8 * 16072 / 2048
MORE_MEMORY = (
    "at rest 168 MiB more than plain NixOS are in use, 63 of them the journals"
    " of the disks: the rest is past 105"
)
SLOW = (
    "plain NixOS itself works 1.15% of one core, past 0.5%: this runner is too"
    " slow to judge the processor, run the job again"
)
MORE_ON_A_LARGER_MACHINE = (
    "at rest 113 MiB more than plain NixOS are in use, and 144 more on a"
    " machine with 32 GiB: past 256"
)
CAP = 16384


def rested(shares: list[float], memory: float) -> list[measures.Reading]:
    return [
        measures.Reading(
            uptime=100 * window,
            worked=sum(shares[:window]),
            memory=memory,
            ran=window,
        )
        for window in range(len(shares) + 1)
    ]


def found(
    plain: list[float], ours: list[float], more: float = 0
) -> dict[str, measures.Measure]:
    return measures.measures_of(
        {
            measures.PLAIN: rested(plain, 200),
            measures.OURS: rested(ours, 200 + more),
        }
    )


def in_bash(command: str) -> str:
    return subprocess.run(  # ruff: ignore[S603] # The command is of this repository.
        ["bash", "-euo", "pipefail", "-c", command],  # ruff: ignore[S607] # The machine of a test has Bash at no fixed path.
        capture_output=True,
        check=True,
        text=True,
        timeout=20,
    ).stdout


class ReadingTest(unittest.TestCase):
    def test_reads_the_work_of_every_processor_and_the_memory_in_use(
        self,
    ) -> None:
        self.assertEqual(
            measures.reading(SAID),
            measures.Reading(uptime=200.5, worked=2, memory=496, ran=18),
        )

    def test_the_work_is_a_share_of_one_core_window_by_window(self) -> None:
        readings = [
            measures.Reading(uptime=uptime, worked=worked, memory=0, ran=0)
            for uptime, worked in ((100, 1), (150, 1.5), (250, 3.5))
        ]
        self.assertEqual(measures.processor(readings), [1, 2])

    def test_the_times_a_task_ran_are_a_minute_window_by_window(self) -> None:
        readings = [
            measures.Reading(uptime=uptime, worked=0, memory=0, ran=ran)
            for uptime, ran in ((100, 10), (130, 40), (250, 280))
        ]
        self.assertEqual(measures.tasks(readings), [60, 120])


class RestTest(unittest.TestCase):
    def test_reads_at_both_ends_of_each_window_of_the_rest(self) -> None:
        machine = mock.Mock()
        machine.succeed.return_value = SAID
        with mock.patch.object(measures, "sleep") as sleep:
            readings = measures.rest({measures.OURS: machine})
        self.assertEqual(
            sleep.mock_calls,
            [mock.call(wait) for wait in (180, 30, 30, 30, 30)],
        )
        self.assertEqual(
            readings, {measures.OURS: [measures.reading(SAID)] * 5}
        )
        self.assertEqual(
            machine.succeed.mock_calls,
            [mock.call(measures.TRUE_CLOCK)] + [mock.call(measures.READ)] * 5,
        )


class JournalsTest(unittest.TestCase):
    def test_the_journals_of_every_leg_count(self) -> None:
        machine = mock.Mock()
        machine.succeed.return_value = LEGS
        self.assertEqual(measures.journals(machine), HELD)
        machine.succeed.assert_called_once_with(measures.JOURNALS)


class BySshTest(unittest.TestCase):
    places: ClassVar = {
        measures.PLAIN: "alice@plain",
        measures.OURS: "alice@ours",
    }

    def test_each_command_is_timed_by_the_client_and_the_first_ones_left_out(
        self,
    ) -> None:
        client = mock.Mock()
        client.succeed.side_effect = [
            f"{100 + turn}.000000 {100 + turn}.{turn:03}000\n"
            for turn in range(44)
        ]
        waits = measures.commands(client, "ssh", self.places)
        asked = [
            next(
                name
                for name, place in self.places.items()
                if f"ssh -n {place} true;" in call.args[0]
            )
            for call in client.succeed.mock_calls
        ]
        self.assertEqual(
            asked[:4],
            [measures.OURS, measures.PLAIN, measures.PLAIN, measures.OURS],
        )
        self.assertEqual(
            {name: len(found) for name, found in waits.items()},
            dict.fromkeys(self.places, 20),
        )
        self.assertEqual([round(found[0]) for found in waits.values()], [5, 4])

    def test_a_first_command_counts_from_the_kernel_of_the_next_start(
        self,
    ) -> None:
        machine, client = mock.Mock(), mock.Mock()
        machine.succeed.return_value = "old\n"
        client.succeed.return_value = "new\n23.45 80.10\ntsc\n"
        self.assertEqual(
            measures.first_command(machine, client, "ssh", "alice@ours"), 23.45
        )
        self.assertEqual(
            [name for name, *_ in machine.mock_calls],
            ["wait_for_unit", "succeed", "reboot", "fail"],
        )
        asked = client.succeed.call_args.args[0]
        self.assertIn("ssh -n alice@ours", asked)
        self.assertIn("!= old*", asked)

    def test_a_start_that_waits_for_a_late_disk_is_no_start(self) -> None:
        line = "monad-disks: waiting up to 90 seconds for by-id/disk-1."
        for said, ended in ((line, 0), ("monad-disks: all there", 1)):
            with TemporaryDirectory() as folder:
                dmesg = Path(folder, "dmesg")
                dmesg.write_text(
                    f"#!/bin/sh\necho '{said}'\n", encoding="utf-8"
                )
                dmesg.chmod(0o700)
                path = f"PATH={folder}:$PATH; {measures.WAITED} || exit 1"
                try:
                    in_bash(path)
                    found = 0
                except subprocess.CalledProcessError as error:
                    found = error.returncode
                self.assertEqual(found, ended)

    def test_the_loop_waits_for_another_start(self) -> None:
        with TemporaryDirectory() as folder:
            ssh = Path(folder, "ssh")
            turns = Path(folder, "turns")
            ssh.write_text(
                "#!/bin/sh\n"
                f"echo turn >>{turns}\n"
                f"case $(wc -l <{turns}) in\n"
                "  1) echo old; echo 900.10 1.00 ;;\n"
                "  2) exit 255 ;;\n"
                "  3) exec sleep 60 ;;\n"
                "  *) echo new; echo 23.45 80.10; echo tsc ;;\n"
                "esac\n",
                encoding="utf-8",
            )
            ssh.chmod(0o700)
            machine, client = mock.Mock(), mock.Mock()
            machine.succeed.return_value = "old\n"
            client.succeed.side_effect = in_bash
            with mock.patch.object(measures, "STALLS", 1):
                found = measures.first_command(
                    machine, client, str(ssh), "alice@ours"
                )
            self.assertEqual(found, 23.45)
            self.assertEqual(turns.read_text(encoding="utf-8").count("turn"), 4)

    def test_a_start_that_reads_another_clock_stops_the_run(self) -> None:
        machine, client = mock.Mock(), mock.Mock()
        machine.succeed.return_value = "old\n"
        client.succeed.return_value = "new\n23.45 80.10\nacpi_pm\n"
        said = ""
        try:
            measures.first_command(machine, client, "ssh", "alice@ours")
        except AssertionError as error:
            said = str(error)
        self.assertEqual(
            said, "after a restart alice@ours reads the time from acpi_pm"
        )

    def test_a_command_refused_once_is_asked_again_and_its_wait_counts(
        self,
    ) -> None:
        with TemporaryDirectory() as folder:
            ssh, turns = Path(folder, "ssh"), Path(folder, "turns")
            ssh.write_text(
                "#!/bin/sh\n"
                f"echo turn >>{turns}\n"
                f"[ $(wc -l <{turns}) -gt 1 ] || exit 255\n",
                encoding="utf-8",
            )
            ssh.chmod(0o700)
            client = mock.Mock()
            client.succeed.side_effect = in_bash
            with (
                mock.patch.object(measures, "LEFT_OUT", 0),
                mock.patch.object(measures, "COMMANDS", 1),
            ):
                waits = measures.commands(
                    client, str(ssh), {measures.OURS: "alice@ours"}
                )
            self.assertGreater(waits[measures.OURS][0], 1000)
            self.assertEqual(turns.read_text(encoding="utf-8").count("turn"), 2)

    def test_each_machine_starts_three_times(self) -> None:
        machines = {name: mock.Mock() for name in self.places}
        with mock.patch.object(
            measures, "first_command", side_effect=range(6)
        ) as first:
            found = measures.starts(machines, mock.Mock(), "ssh", self.places)
        self.assertEqual(
            found, {measures.PLAIN: [0, 1, 2], measures.OURS: [3, 4, 5]}
        )
        self.assertEqual(
            [call.args[3] for call in first.mock_calls],
            [place for place in self.places.values() for _ in range(3)],
        )


class PastLimitsTest(unittest.TestCase):
    def test_a_server_that_rests_as_plain_nixos_passes(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.4, 0.5], [0.4, 0.6], 167), CAP, HELD),
            [],
        )

    def test_a_server_that_rests_more_passes(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.8, 0.9], [0.4, 0.5], -9), CAP, HELD),
            [],
        )

    def test_a_core_kept_at_work_fails_though_plain_nixos_does_too(
        self,
    ) -> None:
        self.assertEqual(
            measures.past_limits(found([1.1, 1.2], [1.1, 1.2]), CAP, HELD),
            [
                SLOW,
                "at rest the processor works 1.15% of one core, past 1%",
            ],
        )

    def test_a_slow_runner_is_named_and_the_red_stays(self) -> None:
        said = measures.past_limits(found([0.75], [1.13]), CAP, HELD)
        self.assertIn("this runner is too slow", said[0])
        self.assertEqual(len(said), 3)

    def test_a_runner_as_fast_as_the_others_is_not_named(self) -> None:
        for ours in (0.8, 1.1):
            said = measures.past_limits(found([0.5], [ours]), CAP, HELD)
            self.assertNotIn("runner", " ".join(said))

    def test_a_slow_runner_alone_is_no_red(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.75], [0.85]), CAP, HELD), []
        )

    def test_more_work_than_plain_nixos_fails_once_clear(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.4, 0.4], [0.6, 0.6]), CAP, HELD),
            [MORE_WORK],
        )

    def test_less_than_a_fifth_of_a_percent_more_is_not_clear(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.2, 0.2], [0.39, 0.39]), CAP, HELD), []
        )

    def test_more_memory_than_the_servers_of_today_fails(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.5], [0.5], 168), CAP, HELD),
            [MORE_MEMORY],
        )

    def test_the_tables_of_zram_of_a_larger_machine_count(self) -> None:
        self.assertEqual(
            [
                measures.past_limits(found([0.5], [0.5], more), 2 * CAP, HELD)
                for more in (112, 113)
            ],
            [[], [MORE_ON_A_LARGER_MACHINE]],
        )


class RedTest(unittest.TestCase):
    def test_a_server_past_a_limit_turns_the_benchmark_red_once_recorded(
        self,
    ) -> None:
        plain, ours, client = mock.Mock(), mock.Mock(), mock.Mock()
        places = {measures.PLAIN: "alice@plain", measures.OURS: "alice@ours"}
        ours.succeed.side_effect = {
            measures.JOURNALS: LEGS,
            "cat /etc/benchmark.json": json.dumps(
                {
                    "settings": {"zramSwap": {"memoryMax": CAP * 2**20}},
                    "versions": dict.fromkeys(
                        measures.history.ALWAYS_IN_THE_RULER, "1"
                    ),
                }
            ),
        }.__getitem__
        said = {}
        for more in (167, 168):
            readings = {
                measures.PLAIN: rested([0.5], 200),
                measures.OURS: rested([0.5], 200 + more),
            }
            with (
                TemporaryDirectory() as folder,
                mock.patch.object(
                    measures, "rest", return_value=readings
                ) as rest,
                mock.patch.object(
                    measures,
                    "commands",
                    return_value={measures.PLAIN: [140], measures.OURS: [175]},
                ),
                mock.patch.object(
                    measures,
                    "starts",
                    return_value={measures.PLAIN: [9.5], measures.OURS: [24.5]},
                ),
                mock.patch.dict(os.environ, BENCHMARK_COMMIT="0" * 40),
            ):
                kept = Path(folder, "server.jsonl")
                kept.touch()
                try:
                    measures.at_rest(
                        mock.Mock(out_dir=Path(folder)),
                        {measures.PLAIN: plain, measures.OURS: ours},
                        client,
                        "ssh",
                        places,
                    )
                except AssertionError as error:
                    said[more] = str(error)
                (entry,) = kept.read_text(encoding="utf-8").splitlines()
                by_ssh = json.loads(entry)["results"][measures.BY_SSH]
                self.assertEqual(
                    {
                        label: measure["samples"][measures.OURS]
                        for label, measure in by_ssh.items()
                    },
                    {measures.FIRST: [24.5], measures.WARM: [175]},
                )
                page = Path(folder, "server.md").read_text(encoding="utf-8")
                self.assertIn("| 140 ms | 175 ms |", page)
                rest.assert_called_once_with(
                    {measures.PLAIN: plain, measures.OURS: ours}
                )
        self.assertEqual(said, {168: MORE_MEMORY})

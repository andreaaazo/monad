# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import re
import sys
import unittest
from contextlib import redirect_stdout
from dataclasses import replace
from io import StringIO
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import Any
from unittest import mock

import history
from history import Measure, Run

SETTINGS: dict[str, Any] = {
    "saving": {"iwd": {"General": {"Address": "network"}}, "mount": ["a"]},
    "fast": {"iwd": {"General": {"Address": "network"}}, "mount": ["a"]},
}


def wait(default: float, fast: float) -> Measure:
    return Measure(
        unit="s",
        better="less",
        fixed=True,
        least=10,
        samples={"default": [default], "fast": [fast]},
    )


def speed(default: list[float], fast: list[float]) -> Measure:
    return Measure(
        unit="MiB/s", better="more", samples={"default": default, "fast": fast}
    )


def run(**measures: Measure) -> Run:
    return Run(
        date="2026-12-13",
        commit="5127031",
        processor="EPYC",
        versions={"Linux": "6.18.67"},
        settings=SETTINGS,
        results={"Network": measures},
    )


def changed(fast: dict[str, Any]) -> dict[str, Any]:
    return {**SETTINGS, "fast": {**SETTINGS["fast"], **fast}}


class Opening(unittest.TestCase):
    def test_the_same_result_opens_nothing(self) -> None:
        last = run(lost=wait(307, 67), copy=speed([100], [200]))
        self.assertFalse(history.opens(last, last))

    def test_a_slower_machine_opens_nothing_and_moves_nothing(self) -> None:
        last = run(copy=speed([119], [137]))
        slower = run(copy=speed([77], [94]))
        self.assertFalse(history.opens(last, slower))
        self.assertEqual(history.moves(last, slower), [])

    def test_another_processor_compares_only_the_fixed_results(self) -> None:
        last = run(lost=wait(307, 67), copy=speed([100], [200]))
        other = replace(
            run(lost=wait(307, 37), copy=speed([100], [300])), processor="Xeon"
        )
        self.assertEqual(
            history.moves(last, other), [("Network", "lost", "fast")]
        )
        self.assertIn(
            "Measured on `Xeon` and not on `EPYC`:"
            " the speeds are not compared.",
            history.entry(last, other),
        )

    def test_a_fixed_result_that_moves_opens_an_entry(self) -> None:
        last = run(lost=wait(307, 67))
        self.assertTrue(history.opens(last, run(lost=wait(307, 307))))

    def test_a_fixed_result_that_moves_too_little_opens_nothing(self) -> None:
        last = run(lost=wait(307, 60))
        self.assertFalse(history.opens(last, run(lost=wait(307, 69))))

    def test_a_change_of_exactly_the_limit_is_clear(self) -> None:
        for before, after in ((1.0, 0.9), (0.7, 0.63), (0.7, 0.77)):
            with self.subTest(before=before, after=after):
                self.assertTrue(history.clear([before], [after]))
        self.assertTrue(history.clear([60.1], [70.1], 10))

    def test_a_change_just_under_the_limit_is_not_clear(self) -> None:
        self.assertFalse(history.clear([1.0], [0.9001]))
        self.assertFalse(history.clear([60.1], [70.0999], 10))

    def test_a_result_that_leaves_zero_opens_an_entry(self) -> None:
        last = run(lost=wait(307, 0))
        self.assertTrue(history.opens(last, run(lost=wait(307, 20))))

    def test_a_speed_moves_without_opening_an_entry(self) -> None:
        last = run(copy=speed([100], [200]))
        faster = run(copy=speed([100], [300]))
        self.assertEqual(
            history.moves(last, faster), [("Network", "copy", "fast")]
        )
        self.assertFalse(history.opens(last, faster))

    def test_runs_that_overlap_have_not_moved(self) -> None:
        last = run(copy=speed([100, 100, 100], [100, 110, 200]))
        faster = run(copy=speed([100, 100, 100], [190, 200, 210]))
        self.assertEqual(history.moves(last, faster), [])

    def test_a_changed_setting_opens_an_entry(self) -> None:
        last = run(lost=wait(307, 67))
        edited = replace(last, settings=changed({"mount": ["b"]}))
        self.assertTrue(history.opens(last, edited))

    def test_a_new_measure_and_a_removed_one_open_an_entry(self) -> None:
        one = run(lost=wait(307, 67))
        two = run(lost=wait(307, 67), copy=speed([100], [200]))
        self.assertTrue(history.opens(one, two))
        self.assertTrue(history.opens(two, one))


class Describing(unittest.TestCase):
    def test_a_change_of_one_machine_names_it(self) -> None:
        after = run()
        after = replace(
            after, settings=changed({"iwd": {"General": {"Address": "once"}}})
        )
        self.assertEqual(
            history.settings_changes(run(), after),
            ["`iwd.General.Address` from `network` to `once` (fast)"],
        )

    def test_a_change_of_every_machine_is_told_once(self) -> None:
        edited = {
            name: {**settings, "mount": ["a", "noatime"]}
            for name, settings in SETTINGS.items()
        }
        self.assertEqual(
            history.settings_changes(run(), replace(run(), settings=edited)),
            ["`mount` with `noatime`"],
        )

    def test_a_setting_comes_and_goes(self) -> None:
        added = replace(run(), settings=changed({"period": 60}))
        self.assertEqual(
            history.settings_changes(run(), added),
            ["`period` set to `60` (fast)"],
        )
        self.assertEqual(
            history.settings_changes(added, run()),
            ["`period` no longer `60` (fast)"],
        )

    def test_the_direction_decides_what_is_better(self) -> None:
        text = "\n".join(
            history.results_changes(
                run(lost=wait(307, 67), copy=speed([100], [200])),
                run(lost=wait(307, 37), copy=speed([50], [60])),
            )
        )
        self.assertIn("| Network: lost | fast | 67 s | 37 s | better |", text)
        self.assertIn(
            "| Network: copy | fast | 200 MiB/s (+100%)"
            " | 60 MiB/s (+20%) | worse |",
            text,
        )

    def test_only_a_fall_to_zero_loses_a_hundred_percent(self) -> None:
        for before, after, change in (
            (6.76, 0.0, "\N{MINUS SIGN}100%"),
            (86778, 2, "\N{MINUS SIGN}99%"),
            (1000, 4, "\N{MINUS SIGN}99%"),
            (1000, 16, "\N{MINUS SIGN}98%"),
            (100, 300, "+200%"),
        ):
            with self.subTest(before=before, after=after):
                self.assertEqual(history.percent(before, after), change)

    def test_a_result_no_longer_fixed_is_compared_by_its_ratio(self) -> None:
        now = speed([100], [200])
        last = run(copy=replace(now, fixed=True, least=100))
        self.assertFalse(history.opens(last, run(copy=now)))
        self.assertEqual(
            history.results_changes(last, run(copy=now)),
            ["No result moved clearly.", ""],
        )
        self.assertIn(
            "| Network: copy | fast | 200 MiB/s (+100%)"
            " | 120 MiB/s (+50%) | worse |",
            history.results_changes(last, run(copy=speed([80], [120]))),
        )

    def test_a_result_that_becomes_fixed_is_compared_by_its_value(self) -> None:
        now = replace(speed([50], [100]), fixed=True)
        self.assertIn(
            "| Network: copy | fast | 200 MiB/s | 100 MiB/s | worse |",
            history.results_changes(
                run(copy=speed([100], [200])), run(copy=now)
            ),
        )

    def test_yes_and_no(self) -> None:
        hidden = Measure(
            unit="", better="more", fixed=True, samples={"fast": [False]}
        )
        shown = replace(hidden, samples={"fast": [True]})
        self.assertIn(
            "| Network: name | fast | no | yes | better |",
            history.results_changes(run(name=hidden), run(name=shown)),
        )


class Naming(unittest.TestCase):
    def test_a_processor_has_a_name_and_the_numbers_of_its_generation(
        self,
    ) -> None:
        cpu = "model name\t: Xeon: a\nmodel\t\t: 173\ncpu family\t: 6\n"
        with mock.patch.object(Path, "read_text", return_value=cpu * 2):
            self.assertEqual(history.this_processor(), "Xeon: a")
            self.assertEqual(history.this_generation(), "6-173")


class Recording(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.directory = Path(folder.name)
        self.kept = self.directory / "wifi.jsonl"
        self.kept.touch()

    def record(self, result: Run) -> str:
        history.record(self.directory, "wifi", "# Page\n", result)
        return (self.directory / "wifi.md").read_text()

    def test_a_repeated_run_keeps_one_entry(self) -> None:
        self.record(run(lost=wait(307, 67)))
        first = self.kept.read_text()
        page = self.record(run(lost=wait(308, 68)))
        self.assertEqual(self.kept.read_text(), first)
        self.assertIn("### 2026-12-13, `5127031`", page)

    def test_a_small_drift_adds_up(self) -> None:
        for seconds in (67, 73, 79):
            self.record(run(lost=wait(307, seconds)))
        self.assertEqual(len(self.kept.read_text().splitlines()), 2)

    def test_an_entry_never_changes_the_ones_before(self) -> None:
        self.record(run(lost=wait(307.123456, 67), copy=speed([1], [2])))
        first = self.kept.read_text()
        later = replace(run(lost=wait(307, 37)), date="2026-12-20")
        page = self.record(later)
        self.assertTrue(self.kept.read_text().startswith(first))
        self.assertLess(page.index("2026-12-20"), page.index("2026-12-13"))
        self.assertIn("- Network: copy", page)

    def test_the_newest_entry_comes_first(self) -> None:
        for day, seconds in (("13", 67), ("20", 37), ("27", 97)):
            result = run(lost=wait(307, seconds))
            page = self.record(replace(result, date=f"2026-12-{day}"))
        days = re.findall(r"^### 2026-12-(\d+)", page, re.MULTILINE)
        self.assertEqual(days, ["27", "20", "13"])

    def test_the_commit_comes_from_the_script(self) -> None:
        with mock.patch.dict(os.environ, {"BENCHMARK_COMMIT": "1a57830"}):
            made = Run(versions={}, settings={}, results={})
        self.assertEqual(made.commit, "1a57830")


class Adding(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.module = Path(folder.name)
        self.kept = self.module / "benchmarks/results/wifi.jsonl"
        self.page = self.module / "docs/benchmarks/wifi.md"
        self.kept.parent.mkdir(parents=True)
        self.page.parent.mkdir(parents=True)

    def main_has(self, *seconds: float) -> None:
        self.kept.write_text(
            "".join(
                history.written(run(lost=wait(307, second)))
                for second in seconds
            )
        )

    def add(self, seconds: float, **others: Measure) -> list[float]:
        measured = self.module / "measured"
        measured.mkdir(exist_ok=True)
        (measured / "wifi.jsonl").write_text("")
        history.record(
            measured,
            "wifi",
            "# Page\n",
            run(lost=wait(307, seconds), **others),
        )
        arguments = [
            "history.py",
            str(self.kept),
            str(self.page),
            str(measured / "wifi.run.json"),
            str(measured / "wifi.md"),
        ]
        said = StringIO()
        with (
            mock.patch.object(sys, "argv", arguments),
            redirect_stdout(said),
        ):
            history.main()
        self.said = said.getvalue()
        return [
            history.read(line).results["Network"]["lost"].samples["fast"][0]
            for line in self.kept.read_text().splitlines()
        ]

    def test_a_run_keeps_the_entries_that_came_after_its_commit(self) -> None:
        self.main_has(67, 37)
        self.assertEqual(self.add(97), [67, 37, 97])
        self.assertEqual(self.page.read_text().count("### 2026-12-13"), 3)
        self.assertTrue(
            self.page.read_text().startswith("# Page\n\n## History")
        )

    def test_a_run_like_the_last_entry_of_main_opens_nothing(self) -> None:
        self.main_has(67, 37)
        self.assertEqual(self.add(38), [67, 37])

    def test_a_run_that_moved_by_exactly_the_limit_opens_one(self) -> None:
        self.main_has(60.1)
        self.assertEqual(self.add(70.1), [60.1, 70.1])

    def test_a_run_like_an_older_entry_opens_one(self) -> None:
        self.main_has(67, 37)
        self.assertEqual(self.add(67), [67, 37, 67])

    def test_a_worse_result_that_opens_an_entry_warns_in_the_run(self) -> None:
        self.main_has(37)
        self.add(67, copy=speed([100], [200]))
        self.add(97, copy=speed([100], [120]))
        self.assertEqual(
            self.said,
            "::warning title=wifi got worse::"
            "| Network: lost | fast | 67 s | 97 s | worse |%0A"
            "| Network: copy | fast | 200 MiB/s (+100%25)"
            " | 120 MiB/s (+20%25) | worse |\n",
        )

    def test_a_better_result_and_one_like_the_last_warn_of_nothing(
        self,
    ) -> None:
        self.main_has(67)
        for seconds in (68, 37):
            with self.subTest(seconds):
                self.add(seconds)
                self.assertEqual(self.said, "")

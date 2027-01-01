# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import re
import sys
import unittest
from contextlib import redirect_stderr, redirect_stdout
from dataclasses import replace
from io import StringIO
from itertools import pairwise
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import Any
from unittest import mock

import history
from history import Measure, Run

RESULTS = Path(__file__).resolve().parent / "results"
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
        versions={"Linux": "6.18.67", "machines": "a", "measures": "a"},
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


class Ruling(unittest.TestCase):
    def test_a_changed_ruler_opens_an_entry_with_no_verdict(self) -> None:
        last = run(lost=wait(307, 67), copy=speed([100], [200]))
        now = run(lost=wait(307, 307), copy=speed([100], [90]))
        for tool, said in (
            ("measures", "measures from `a` to `b`"),
            ("machines", "machines from `a` to `b`"),
            ("Firefox written", "Firefox written set to `b`"),
        ):
            with self.subTest(tool):
                after = replace(now, versions={**last.versions, tool: "b"})
                self.assertTrue(
                    history.opens(last, replace(last, versions=after.versions))
                )
                text = "\n".join(history.entry(last, after))
                self.assertIn(f"Ruler:\n\n- {said}\n", text)
                self.assertIn(history.RULER_CHANGED, text)
                self.assertNotIn("Versions:", text)
                for verdict in ("| better |", "| worse |", "No result moved"):
                    self.assertNotIn(verdict, text)

    def test_a_changed_version_of_a_tool_opens_nothing(self) -> None:
        last = run(lost=wait(307, 67))
        after = replace(last, versions={**last.versions, "Linux": "6.18.68"})
        self.assertFalse(history.opens(last, after))
        self.assertIn(
            "- Linux from `6.18.67` to `6.18.68`", history.entry(last, after)
        )

    def test_a_ruler_that_is_no_longer_said_is_a_changed_one(self) -> None:
        last = run(lost=wait(307, 67))
        silent = replace(last, versions={"Linux": "6.18.67"})
        self.assertEqual(
            sorted(history.ruler_changes(last, silent)),
            ["machines no longer `a`", "measures no longer `a`"],
        )

    def test_the_old_entries_that_changed_the_ruler_give_no_verdict(
        self,
    ) -> None:
        changed = {
            "disks": ["dca72a44", "9bd17320", "31ac12d6", "4557a01f"],
            "disks-server": ["0aa66843", "4557a01f"],
            "network": ["dca72a44", "045cf699"],
            "server": ["d3f26e47"],
        }
        for kept in RESULTS.glob("*.jsonl"):
            with self.subTest(kept.stem):
                entries = [
                    entry
                    for entry in history.entries_of(kept)
                    if entry.date < "2027-01-01"
                ]
                self.assertEqual(
                    [
                        after.commit[:8]
                        for before, after in pairwise(entries)
                        if history.RULER_CHANGED in history.entry(before, after)
                    ],
                    changed.get(kept.stem, []),
                )

    def test_an_old_entry_says_which_program_it_wrote(self) -> None:
        said = [
            text
            for before, after in pairwise(
                history.entries_of(RESULTS / "disks.jsonl")
            )
            for text in history.ruler_changes(before, after)
            if "Firefox" in text
        ]
        self.assertEqual(
            said[:2],
            [
                "Firefox written from `162.0` to `162.0.1`",
                "Firefox written from `162.0.1` to `162.0.2`",
            ],
        )

    def test_a_run_from_before_the_ruler_is_compared_by_the_old_one(
        self,
    ) -> None:
        old = replace(
            run(lost=wait(307, 67)), versions={}, commit="d3f26e472cdc"
        )
        with TemporaryDirectory() as folder:
            kept, page = Path(folder) / "server.jsonl", Path(folder) / "page"
            kept.write_text(history.written(old))
            waiting = replace(old, commit="427d62cdda15")
            history.add(kept, page, "", waiting)
            self.assertEqual(kept.read_text(), history.written(old))
            moved = replace(waiting, results=run(lost=wait(307, 307)).results)
            worse = history.add(kept, page, "", moved)
            self.assertEqual(
                kept.read_text(), history.written(old) + history.written(moved)
            )
        self.assertEqual(len(worse), 1)

    def test_the_first_entry_that_says_its_ruler_ends_the_old_one(self) -> None:
        with TemporaryDirectory() as folder:
            kept = Path(folder) / "server.jsonl"
            old = replace(run(), versions={}, commit="d3f26e472cdc")
            kept.write_text(history.written(old) + history.written(run()))
            first, second = history.entries_of(kept)
        self.assertEqual(first.versions, {"measures": "d3f26e472cdc"})
        self.assertEqual(second.versions, run().versions)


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

    def test_the_page_says_first_when_where_and_on_what_it_was_measured(
        self,
    ) -> None:
        self.assertTrue(
            self.record(run()).startswith(
                "# Page\n\nMeasured on 2026-12-13, at `5127031`, on `EPYC`.\n"
            )
        )

    def out_of_limits(self, *past: str) -> str:
        made = run(lost=wait(307, 307))
        try:
            history.record(self.directory, "wifi", "# Page\n", made, past)
        except AssertionError as error:
            self.assertEqual(str(error), "; ".join(past))
            return (self.directory / "wifi.md").read_text()
        return "no limit stopped it"

    def test_a_run_out_of_a_limit_says_which_and_stops(self) -> None:
        self.record(run(lost=wait(307, 67)))
        page = self.out_of_limits("the wait is 307 s", "and more")
        left = history.read((self.directory / "wifi.run.json").read_text())
        self.assertEqual(
            history.limits_passed(left), ["the wait is 307 s", "and more"]
        )
        self.assertIn(
            "out of a limit\n\nLimits passed:\n\n- the wait is 307 s\n- and",
            page,
        )

    def test_the_page_of_a_second_red_run_does_not_say_within(self) -> None:
        self.record(run(lost=wait(307, 67)))
        self.out_of_limits("the wait is 307 s")
        self.assertNotIn(
            "Within the limits again.", self.out_of_limits("the wait is 308 s")
        )
        self.assertIn(
            "Within the limits again.", self.record(run(lost=wait(307, 67)))
        )

    def test_a_run_that_does_not_say_its_ruler_is_refused(self) -> None:
        for known, missed in (
            ({"measures": "a"}, "machines"),
            ({"Linux": "6.18.67"}, "machines and measures"),
        ):
            with self.subTest(missed):
                said = ""
                try:
                    self.record(replace(run(), versions=known))
                except KeyError as error:
                    said = str(error)
                self.assertIn(f"the versions of wifi miss {missed}", said)
        self.assertEqual(self.kept.read_text(), "")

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
            self.page.read_text().startswith(
                "# Page\n\nMeasured on 2026-12-13, at `5127031`, on `EPYC`."
                "\n\n## History"
            )
        )

    def red(
        self,
        seconds: float,
        limits: str = "the wait is long; and more",
        suffix: str = ".red",
    ) -> str:
        made = replace(run(lost=wait(307, seconds)), commit="e12fda1")
        if limits:
            made = replace(made, versions=made.versions | {history.RED: limits})
        file = self.module / f"run.json{suffix}"
        file.write_text(history.written(made))
        arguments = ["history.py", *map(str, (self.kept, self.page, file, "."))]
        said = StringIO()
        with mock.patch.object(sys, "argv", arguments), redirect_stdout(said):
            history.main()
        return self.page.read_text()

    def entries(self) -> list[tuple[float, bool]]:
        return [
            (
                entry.results["Network"]["lost"].samples["fast"][0],
                history.is_red(entry),
            )
            for entry in history.entries_of(self.kept)
        ]

    def test_a_red_run_is_marked_and_stands_against_the_last_within(
        self,
    ) -> None:
        self.main_has(37, 67)
        self.add(67)
        tables, _, _ = self.page.read_text().partition("## History")
        page = self.red(307)
        self.assertEqual(
            self.entries(), [(37, False), (67, False), (307, True)]
        )
        self.assertTrue(page.startswith(tables))
        told = page[page.index("### ") :]
        self.assertTrue(
            told.startswith(
                "### 2026-12-13, `e12fda1`, out of a limit\n\n"
                "Limits passed:\n\n- the wait is long\n- and more\n\n"
                "| Measure |"
            )
        )
        self.assertIn("| Network: lost | fast | 67 s | 307 s | worse |", told)

    def test_reds_cures_and_regressions_each_open_one_entry(self) -> None:
        self.main_has(67)
        self.add(67)
        kept = [(67, False)]
        for seconds, red, opened in (
            (307, True, True),
            (308, True, False),
            (400, True, True),
            (68, False, True),
            (67, False, False),
            (400, True, True),
            (68, False, True),
            (68, True, True),
            (68, False, True),
        ):
            with self.subTest(seconds=seconds, red=red, after=len(kept)):
                if red:
                    self.red(seconds)
                else:
                    self.add(seconds)
                kept += [(seconds, red)] * opened
                self.assertEqual(self.entries(), kept)
        page = self.page.read_text()
        self.assertEqual(page.count(", out of a limit\n"), 4)
        self.assertEqual(page.count("Within the limits again."), 3)
        self.assertNotIn("| 307 s | 400 s |", page)
        self.assertIn("| 67 s | 400 s | worse |", page)
        self.assertIn("| 68 s | 400 s | worse |", page)

    def test_a_red_run_past_another_limit_opens_an_entry(self) -> None:
        self.main_has(67)
        self.add(67)
        for limits, opened in (
            ("the wait is 307 s, past 100", 1),
            ("the wait is 30.9 s, past 100", 1),
            ("the copy is 9 s, past 8", 2),
            ("the copy is 9 s, past 8; the wait is 307 s, past 100", 3),
        ):
            with self.subTest(limits):
                self.red(67, limits)
                self.assertEqual(len(self.entries()), 1 + opened)

    def test_a_green_run_is_never_compared_with_a_red_one(self) -> None:
        self.main_has(67)
        self.add(67)
        self.red(307)
        self.add(37)
        self.assertIn("| 67 s | 37 s | better |", self.page.read_text())
        self.assertNotIn("| 307 s | 37 s |", self.page.read_text())
        self.red(307)
        self.add(97)
        self.assertIn("| 37 s | 97 s | worse |", self.said)

    def test_a_red_line_taken_by_hand_stays_red(self) -> None:
        self.main_has(67)
        self.add(67)
        self.red(307, suffix="")
        self.assertEqual(self.entries()[-1], (307, True))

    def test_a_red_run_that_does_not_say_its_limit_is_red(self) -> None:
        self.main_has(67)
        self.add(67)
        self.assertIn(f"- {history.SEE_THE_LOG}\n", self.red(307, limits=""))
        self.assertEqual(self.entries()[-1], (307, True))

    def test_a_red_run_with_a_new_ruler_shows_its_numbers(self) -> None:
        last = run(lost=wait(307, 67))
        red = replace(
            run(lost=wait(307, 307)),
            versions={**last.versions, "measures": "b", history.RED: "long"},
        )
        text = "\n".join(history.entry(last, red))
        self.assertIn(history.RULER_CHANGED, text)
        self.assertIn("| Network: lost | fast | 67 s | 307 s |  |", text)

    def test_a_benchmark_with_no_entry_keeps_no_red_run(self) -> None:
        self.kept.write_text("")
        self.page.write_text("# Page\n\n## History\n")
        said = StringIO()
        with redirect_stderr(said):
            try:
                self.red(307)
            except SystemExit as stop:
                self.assertEqual(stop.code, 2)
        self.assertIn("no entry within the limits before it", said.getvalue())
        self.assertEqual(self.kept.read_text(), "")

    def test_a_page_with_another_introduction_is_read(self) -> None:
        self.main_has(67)
        with mock.patch.object(history, "INTRODUCTION", "## History\n\nOld.\n"):
            self.add(97)
        self.assertIn("## History\n\nOld.", self.page.read_text())
        arguments = [
            "history.py",
            str(self.kept),
            str(self.page),
            str(self.module / "measured/wifi.run.json"),
            str(self.page),
        ]
        with mock.patch.object(sys, "argv", arguments):
            history.main()
        self.assertNotIn("Old.", self.page.read_text())
        self.assertEqual(self.page.read_text().count("## History"), 1)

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

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import unittest
from dataclasses import replace
from pathlib import Path
from tempfile import TemporaryDirectory

import compare
import history
from history import Measure, Run

SAID = {
    "judged": "judged",
    "past": "judged-past-common",
    "unjudged": "not-judged-6-173",
}
STEADY = [100.0] * 6
UP = [101.0, 102, 103, 104, 105, 106]
MIXED = [99.0, 102, 103, 104, 105, 106]
TOUCHING = [100.0, 102, 103, 104, 105, 106]
SKEWED = [101.0, 102, 103, 104, 105, 130]
DOWN = [99.0, 98, 97, 96, 95, 94]


def run(**measures: Measure) -> Run:
    return Run(
        date="2027-01-01",
        commit="5127031",
        processor="EPYC",
        versions={"Linux": "6.18.71"},
        settings={"fast": {"mount": ["a"]}},
        results={"Disk": measures},
    )


def speed(*samples: float, unit: str = "MiB/s") -> Measure:
    return Measure(unit=unit, better="more", samples={"monados": [*samples]})


def wait(*samples: float) -> Measure:
    return replace(speed(*samples, unit="s"), better="less")


class Pairs(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.runs = Path(folder.name)

    def pair(
        self, number: int, *, builds: str = "ab", folder: str = "", **runs: Run
    ) -> None:
        place = self.runs / (folder or f"pair-{number}")
        place.mkdir(exist_ok=True)
        for name, kept in runs.items():
            side, _, kind = name.partition("_")
            file = place / f"{side}.json{'.red' * (kind == 'red')}"
            file.write_text(history.written(kept), encoding="utf-8")
            if kind in SAID:
                speed = place / f"{side}.json.speed"
                speed.write_text(f"{SAID[kind]}\n", encoding="utf-8")
        said = {
            "number": number,
            "first": "base" if number % 2 else "head",
            "kernel": "7.1.0-azure",
            "builds": dict(zip(("base", "head"), builds, strict=True)),
        }
        (place / "pair.json").write_text(json.dumps(said), encoding="utf-8")

    def page(self) -> str:
        return compare.page(compare.pairs_in(self.runs), 6)

    def refused(self) -> str:
        try:
            return f"not refused:\n{self.page()}"
        except compare.NothingToCompareError as error:
            return str(error)

    def line(self, label: str) -> str:
        return next(
            line
            for line in self.page().splitlines()
            if line.startswith(f"| Disk: {label} |")
        )


class Comparing(Pairs):
    def test_a_difference_is_clear_when_its_range_leaves_out_zero(
        self,
    ) -> None:
        for head, measure, verdict in (
            (UP, speed, "better"),
            (UP, wait, "worse"),
            (DOWN, speed, "worse"),
            (DOWN, wait, "better"),
            (MIXED, speed, "inconclusive"),
            (TOUCHING, speed, "inconclusive"),
            (STEADY, speed, "same"),
            (UP[:5], speed, "inconclusive"),
            (STEADY[:5], speed, "inconclusive"),
        ):
            with self.subTest(head=head, measure=measure.__name__):
                for old in self.runs.glob("*/*"):
                    old.unlink()
                for number, after in enumerate(head, start=1):
                    self.pair(
                        number,
                        base=run(copy=measure(100)),
                        head=run(copy=measure(after)),
                    )
                self.assertTrue(self.line("copy").endswith(f"| {verdict} |"))

    def test_a_line_has_both_medians_their_spread_and_the_differences(
        self,
    ) -> None:
        for number, after in enumerate(SKEWED, start=1):
            self.pair(
                number,
                base=run(copy=speed(90 * number, 100 * number, 300 * number)),
                head=run(copy=speed(after * number)),
            )
        self.assertEqual(
            self.line("copy"),
            "| Disk: copy | monados | 350 MiB/s (100 MiB/s to 600 MiB/s)"
            " | 362 MiB/s (101 MiB/s to 780 MiB/s) | +3.5%"
            " | +1.0% to +30.0% | better |",
        )

    def test_the_same_is_said_only_of_every_sample(self) -> None:
        for samples, verdict in (
            ((3, 1, 2), "same"),
            ((2, 2, 2), "inconclusive"),
        ):
            with self.subTest(samples=samples):
                for number in range(1, 7):
                    self.pair(
                        number,
                        base=run(copy=speed(1, 2, 3)),
                        head=run(copy=speed(*samples)),
                    )
                self.assertTrue(self.line("copy").endswith(f"| {verdict} |"))

    def test_an_effect_lost_in_some_samples_is_seen(self) -> None:
        for number in range(1, 7):
            self.pair(
                number,
                base=run(kept=speed(*[True] * 4, unit="")),
                head=run(kept=speed(*[True] * 3, *[False], unit="")),
            )
        self.assertIn(
            "| 100 % yes | 75 % yes | -25.0% | -25.0% to -25.0% | worse |",
            self.line("kept"),
        )

    def test_a_small_value_keeps_its_digits(self) -> None:
        self.pair(1, base=run(a=wait(0.00123)), head=run(a=wait(12.345)))
        self.assertIn("| 0.00123 s | 12.3 s |", self.line("a"))

    def test_another_unit_or_direction_is_named_and_not_compared(self) -> None:
        for number in range(1, 7):
            self.pair(
                number,
                base=run(a=wait(2), b=wait(2), c=wait(2)),
                head=run(
                    a=wait(2),
                    b=replace(wait(2000), unit="ms"),
                    c=replace(wait(3), better="more"),
                ),
            )
        self.assertIn(
            "Not compared:\n\n"
            "- Disk: b, monados: of another unit or direction\n"
            "- Disk: c, monados: of another unit or direction\n",
            self.page(),
        )
        self.assertIn("Measures: 0 worse, 0 better, 0 inc", self.page())

    def test_what_starts_from_zero_or_from_no_differs_in_its_unit(self) -> None:
        for number in range(1, 7):
            self.pair(
                number,
                base=run(lost=wait(0), kept=speed(*[False], unit="")),
                head=run(lost=wait(number), kept=speed(*[True], unit="")),
            )
        self.assertIn("| +3.5 s | +1 s to +6 s | worse |", self.line("lost"))
        self.assertIn("| 0 % yes | 100 % yes | +100 % yes", self.line("kept"))

    def test_more_pairs_leave_out_the_ends_of_the_range(self) -> None:
        for count, left_out in ((1, None), (5, None), (6, 0), (9, 1), (12, 2)):
            with self.subTest(count=count):
                found = compare.chance(count)
                self.assertEqual(found and found[0], left_out)
                between = compare.interval(list(range(count)))
                self.assertEqual(
                    between,
                    None
                    if left_out is None
                    else (left_out, count - 1 - left_out),
                )
        self.assertEqual(compare.chance(6), (0, 2 / 64))


class Telling(Pairs):
    def test_the_page_says_how_far_it_can_be_trusted(self) -> None:
        both = {"base": run(copy=speed(1)), "head": run(copy=speed(2))}
        noise = "Both commits build the same benchmark"
        for number in range(1, 6):
            self.pair(number, builds="aa", **both)
        self.assertIn("With fewer than 6 pairs no difference", self.page())
        self.assertIn(noise, self.page())
        self.pair(6, **both)
        self.assertIn("the true median 97% of the times", self.page())
        self.assertIn("about 0.0 would look better", self.page())
        self.assertIn("shows the noise of this very comparison", self.page())
        self.assertNotIn(noise, self.page())

    def test_what_differs_beside_the_results_is_named(self) -> None:
        base = run(copy=speed(1), old=speed(1))
        head = replace(
            run(copy=speed(1), new=speed(1)),
            commit="427d62c",
            settings={"fast": {"mount": ["b"]}},
            versions={"Linux": "6.18.72"},
        )
        self.pair(2, base=base, head_red=head)
        page = self.page()
        for said in (
            "## Base `5127031`, head `427d62c`",
            "- `mount` without `a`, with `b`",
            "Versions:\n\n- Linux from `6.18.71` to `6.18.72`\n",
            "- Disk: new, monados: not in base\n",
            "- Disk: old, monados: not in head\n",
            "| 2 | head | EPYC | 7.1.0-azure | head out of a limit |",
        ):
            with self.subTest(said):
                self.assertIn(said, page)

    def test_a_measure_lost_in_one_run_is_named_with_its_pair(self) -> None:
        both = run(copy=speed(1), wait=wait(1))
        for number in range(1, 7):
            head = run(copy=speed(1)) if number in {2, 5} else both
            self.pair(number, base=both, head=head)
        self.pair(2, folder="again", base=both, head=run(copy=speed(1)))
        self.assertIn(
            "- Disk: wait, monados: not in head of pair 2 and 5\n",
            self.page(),
        )

    def test_a_run_out_of_a_limit_is_told_above_the_table(self) -> None:
        both = run(copy=speed(1))
        for number in range(1, 7):
            self.pair(number, base=both, head=both)
        self.assertNotIn("Out of a limit", self.page())
        for number in (1, 2, 4):
            (self.runs / f"pair-{number}/head.json").unlink()
            self.pair(number, base=both, head_red=both)
        above, _, below = self.page().partition("| Measure |")
        self.assertIn("Out of a limit: base 0 of 6, head 3 of 6.", above)
        self.assertEqual(below.count("| head out of a limit |"), 3)

    def test_the_limits_that_the_last_red_run_passed_are_named(self) -> None:
        both = run(copy=speed(1))
        for number, limits in ((1, "old"), (2, "too slow; too large")):
            red = replace(both, versions={**both.versions, history.RED: limits})
            self.pair(number, base=both, head_red=red)
        page = self.page()
        self.assertIn(
            "Limits that the last red head passed:\n\n"
            "- too slow\n- too large\n\n",
            page,
        )
        for absent in ("red base", "- old", "Versions:"):
            self.assertNotIn(absent, page)

    def test_a_speed_that_was_not_judged_is_not_within_its_limits(
        self,
    ) -> None:
        both = run(copy=speed(1))
        self.pair(1, base_unjudged=both, head_red=both)
        self.assertIn("| head out of a limit, base not judged |", self.page())
        self.pair(1, folder="pair-2", base_judged=both, head_past=both)
        self.assertIn("7.1.0-azure |  |", self.page())

    def test_an_order_that_did_not_turn_is_told(self) -> None:
        both = run(copy=speed(1))
        for numbers, told in (
            ((1, 2, 3), False),
            ((1, 3), True),
            ((2, 4), True),
        ):
            with self.subTest(numbers=numbers):
                for old in self.runs.glob("*/*"):
                    old.unlink()
                for number in numbers:
                    self.pair(number, base=both, head=both)
                self.assertEqual("order is uneven" in self.page(), told)

    def test_two_commits_that_measure_otherwise_are_told(self) -> None:
        base = run(copy=speed(1))
        self.pair(1, base=base, head=base)
        self.assertNotIn("do not measure alike", self.page())
        for tool in ("measures", "machines", "Firefox written"):
            with self.subTest(tool):
                head = replace(base, versions={**base.versions, tool: "b"})
                self.pair(1, base=base, head=head)
                page = self.page()
                self.assertIn("The two commits do not measure alike", page)
                self.assertIn(f"Ruler:\n\n- {tool} set to `b`\n", page)
                self.assertNotIn("Versions:", page)

    def test_a_pair_without_both_runs_is_named_and_left_out(self) -> None:
        both = {"base": run(copy=speed(1)), "head": run(copy=speed(1))}
        self.pair(1, **both)
        self.pair(2, base=run(copy=speed(9)))
        for number in (3, 5):
            self.pair(number, **both)
        self.assertIn(
            "both commits:\n\n- pair 2\n- pair 4\n- pair 6\n\n", self.page()
        )
        self.assertIn("| 1 MiB/s | 1 MiB/s |", self.line("copy"))

    def test_the_only_pair_may_lie_at_the_top(self) -> None:
        both = {"base": run(copy=speed(1)), "head": run(copy=speed(1))}
        self.pair(1, folder=".", **both)
        self.assertIn("Pairs: 1.", self.page())

    def test_what_measured_nothing_is_refused(self) -> None:
        good = run(copy=speed(1))
        other = replace(good, commit="427d62c")
        for name, pairs, said in (
            ("none", [], "no pair has the runs of both"),
            ("alone", [{"base": good}], "no pair has the runs of both"),
            (
                "empty",
                [{"base": good, "head": run()}],
                "a run measured nothing, .*head.json",
            ),
            (
                "no sample",
                [{"base": run(copy=speed()), "head_red": good}],
                "a run measured nothing, .*base.json",
            ),
            (
                "apart",
                [{"base": good, "head": run(other=speed(1))}],
                "no measure in common",
            ),
            (
                "mixed",
                [
                    {"base": good, "head": good},
                    {"base": other, "head": good},
                ],
                "the runs of base are not of one commit",
            ),
        ):
            with self.subTest(name):
                for old in self.runs.glob("*/*"):
                    old.unlink()
                for number, runs in enumerate(pairs, start=1):
                    self.pair(number, **runs)
                self.assertRegex(self.refused(), said)


if __name__ == "__main__":
    unittest.main()

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from pathlib import Path
from unittest import mock

from fake_runs import (
    EMERALD,
    EPYC,
    LAYOUTS,
    MINUS,
    OURS,
    RUN,
    UNSEEN,
    XEON,
    judged,
    judged_as_in_2026,
    judged_losses,
    table,
)

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
limits = importlib.import_module("limits")
losses = importlib.import_module("losses")
server = importlib.import_module("server")

WAIT = limits.ALL_MEASURES["latency"][0]


def lost(
    *,
    plain: dict[str, float] | None = None,
    ours: dict[str, float] | None = None,
) -> list[tuple[str, bool]]:
    runs = {
        f"{name}.fast": [{**run, **(changed or {})}] * 3
        for name, run, changed in (
            ("one", RUN, None),
            ("plain", RUN, plain),
            ("ours", OURS, ours),
        )
    }
    found = server.measures_of(table(), LAYOUTS, runs)
    listed: list[tuple[str, bool]] = losses.losses(table(), found, EPYC)
    return listed


@judged_as_in_2026
@mock.patch.object(
    losses,
    "LIMITS",
    [
        ("Two NVMe", "large read", 0.5, "it buys space"),
        ("Two NVMe", "latency", 0.5, "it buys repairs"),
        ("Two", "random read", 0.5, "of another table"),
    ],
)
class Losses(unittest.TestCase):
    def test_an_accepted_loss_says_what_it_buys(self) -> None:
        self.assertEqual(
            lost(plain={"large read": 200.0}, ours={"large read": 180.0}),
            [(f"Two NVMe: Large file, read, {MINUS}10%: it buys space", False)],
        )
        self.assertEqual(
            lost(ours={"latency": 110.0}),
            [
                (
                    f"Two NVMe: {WAIT}, +10%: it buys repairs",
                    False,
                )
            ],
        )

    def test_a_loss_at_its_limit_is_accepted_and_one_past_it_is_not(
        self,
    ) -> None:
        self.assertEqual(
            lost(ours={"large read": 50.0, "latency": 200.0}),
            [
                (
                    f"Two NVMe: Large file, read, {MINUS}50%: it buys space",
                    False,
                ),
                (
                    f"Two NVMe: {WAIT}, +100%: it buys repairs",
                    False,
                ),
            ],
        )
        self.assertEqual(
            lost(ours={"large read": 49.0, "latency": 201.0}),
            [
                (
                    (
                        f"Two NVMe: Large file, read, {MINUS}51%: "
                        "past its limit, 50% of the speed of plain NixOS: "
                        "it buys space"
                    ),
                    True,
                ),
                (
                    (
                        f"Two NVMe: {WAIT}, +101%: "
                        "past its limit, 50% of the speed of plain NixOS: "
                        "it buys repairs"
                    ),
                    True,
                ),
            ],
        )

    def test_a_loss_that_nobody_accepted_for_its_table_is_past(self) -> None:
        self.assertEqual(
            lost(ours={"random read": 90.0}),
            [
                (
                    (
                        f"Two NVMe: 4 KiB random reads, {MINUS}10%: "
                        "nobody accepted it"
                    ),
                    True,
                )
            ],
        )

    def test_programs_no_longer_compressed_are_a_loss(self) -> None:
        for space, past in ((80.0, False), (81.0, True), (100.0, True)):
            listed = lost(ours={"programs space": space})
            self.assertEqual(
                [
                    is_past
                    for loss, is_past in listed
                    if "the programs are no longer compressed" in loss
                ],
                [True] if past else [],
            )

    def test_a_measure_worse_by_less_or_better_is_no_loss(self) -> None:
        self.assertEqual(lost(ours={"random read": 91.0}), [])
        self.assertEqual(
            lost(ours={"synced write": 300.0, "latency": 10.0}), []
        )

    def test_runs_that_overlap_are_no_loss(self) -> None:
        runs = {
            f"{name}.fast": [{**run, "random read": v} for v in values]
            for name, run, values in (
                ("one", RUN, (100, 100, 100)),
                ("plain", RUN, (100, 300, 300)),
                ("ours", OURS, (100, 100, 100)),
            )
        }
        found = server.measures_of(table(), LAYOUTS, runs)
        self.assertEqual(losses.losses(table(), found, EPYC), [])


def past_common(title: str, key: str, *shares: float) -> bool:
    less = limits.ALL_MEASURES[key][2] == "less"
    measured = [100.0 / share if less else 100.0 * share for share in shares]
    runs = {
        f"{name}.fast": [{key: value} for value in values for _ in range(3)]
        for name, values in (
            ("one", [100.0] * len(shares)),
            ("plain", [100.0] * len(shares)),
            ("ours", measured),
        )
    }
    found: bool = losses.past_common(
        {title: server.measures_of(table(), LAYOUTS, runs)}
    )
    return found


@judged_as_in_2026
class Judged(unittest.TestCase):
    def test_a_loss_past_a_common_limit_is_told_on_any_processor(self) -> None:
        for title, key, limit, _ in limits.LIMITS:
            for part, past in ((0.99, True), (1.01, False)):
                with self.subTest(title=title, key=key, part=part):
                    self.assertIs(past_common(title, key, limit * part), past)
        self.assertFalse(past_common("Another table", "read cpu", 0.1))

    def test_a_loss_measured_twice_more_is_told_by_its_median(self) -> None:
        for shares, past in (
            ((0.6, 0.8, 0.8), False),
            ((0.6, 0.6, 0.8), True),
        ):
            with self.subTest(shares=shares):
                self.assertIs(
                    past_common("One NVMe", "read cpu", *shares), past
                )

    def test_the_cpu_may_lose_up_to_its_limit(self) -> None:
        for key, title, within, beyond in (
            ("read cpu", "Two NVMe, the fast data", 1.63, 1.65),
            ("read cpu", "Three HDDs, the large data", 1.63, 1.65),
            ("write cpu", "Three HDDs, the large data", 1.42, 1.43),
        ):
            for ours, past in ((within, False), (beyond, True)):
                with self.subTest(key=key, title=title, ours=ours):
                    self.assertEqual(judged(key, 1.0, ours, title), [past])

    def test_each_processor_may_lose_up_to_the_limit_it_is_given(self) -> None:
        for key, title, edges in (
            (
                "read cpu",
                "One NVMe",
                {
                    XEON: (1.66, 1.67),
                    EPYC: (1.25, 1.26),
                    EMERALD: (1.25, 1.26),
                },
            ),
            (
                "read cpu",
                "Two NVMe, the system",
                {XEON: (2.0, 2.01), EPYC: (1.33, 1.34)},
            ),
            (
                "programs written",
                "Two NVMe, the system",
                {XEON: (0.5, 0.49), EPYC: (0.65, 0.64)},
            ),
            (
                "write cpu",
                "Two NVMe, the system",
                {
                    XEON: (1.81, 1.82),
                    EPYC: (1.81, 1.82),
                },
            ),
            (
                limits.SYNCED,
                "One NVMe",
                {
                    EMERALD: (0.6, 0.59),
                    XEON: (0.65, 0.64),
                    EPYC: (0.65, 0.64),
                },
            ),
            (
                limits.SYNCED,
                "Two NVMe, the system",
                {
                    EMERALD: (0.25, 0.24),
                    XEON: (0.35, 0.34),
                    EPYC: (0.55, 0.54),
                },
            ),
        ):
            for processor, (within, beyond) in edges.items():
                with self.subTest(key=key, title=title, processor=processor):
                    self.assertEqual(
                        [
                            judged(key, 1.0, ours, title, processor)
                            for ours in (within, beyond)
                        ],
                        [[False], [True]],
                    )

    def test_a_loss_says_whose_limit_it_had(self) -> None:
        speed = "of the speed of plain NixOS"
        generation = "that of its generation, which lost more"
        own = f"its limit, 60% {speed}, {generation}"
        common = f"its limit, 80% {speed}, the common one"
        between = ", and past the common one, 80%"
        buys = "a second disk of any kind joins with no reformat"
        for processor, ours, said, past in (
            (XEON, 1.2, f"+20%: within {own}", False),
            (XEON, 1.5, f"+50%: within {own}{between}", False),
            (XEON, 1.7, f"+70%: past {own}", True),
            (EPYC, 1.2, f"+20%: within {common}", False),
            (EPYC, 1.5, f"+50%: past {common}", True),
            (UNSEEN, 1.2, "+20%: not judged", False),
            (
                UNSEEN,
                9,
                "+800%: not judged, past the common limit, 80%",
                False,
            ),
        ):
            with self.subTest(processor=processor, ours=ours):
                loss = f"One NVMe: CPU to read 1 GiB, {said}: {buys}"
                self.assertEqual(
                    judged_losses("read cpu", 1.0, ours, "One NVMe", processor),
                    [(loss, past)],
                )

    def test_a_loss_on_the_limit_is_within(self) -> None:
        said = "its limit, 65% of the speed of plain NixOS, the common one"
        for processor, side in (
            (EPYC, f"within {said}"),
            (UNSEEN, "not judged"),
        ):
            with self.subTest(processor=processor):
                ((loss, past),) = judged_losses(
                    limits.SYNCED, 100.0, 65.0, "One NVMe", processor
                )
                self.assertIn(f"{MINUS}35%: {side}: a second", loss)
                self.assertFalse(past)

    def test_a_loss_nobody_accepted_is_past_but_on_a_processor_with_no_limits(
        self,
    ) -> None:
        title = "Two NVMe, the system"
        for processor, said, past in (
            (EPYC, "", True),
            (XEON, "", True),
            (EMERALD, "", True),
            (UNSEEN, "not judged: ", False),
        ):
            loss = f"{MINUS}90%: {said}nobody accepted it"
            writes = limits.ALL_MEASURES["random write"][0]
            with self.subTest(processor=processor):
                self.assertEqual(
                    judged_losses("random write", 100, 10, title, processor),
                    [(f"{title}: {writes}, {loss}", past)],
                )

    def test_the_space_of_the_programs_is_judged_on_any_processor(self) -> None:
        title = "Two NVMe, the system"
        for processor in (EPYC, XEON, EMERALD, UNSEEN):
            for ours, past in ((81.0, [True]), (79.0, [])):
                with self.subTest(processor=processor, ours=ours):
                    self.assertEqual(
                        judged("programs space", 100, ours, title, processor),
                        past,
                    )

    def test_the_cpu_saved_on_the_fast_data_must_last(self) -> None:
        title = "Two NVMe, the fast data"
        lost = "the fast data no longer take less CPU to write"
        unclear = f"{title}: CPU to write 1 GiB, not clear"
        for processor, said, past in (
            (EPYC, lost, True),
            (XEON, lost, True),
            (UNSEEN, f"not judged: {lost}", False),
        ):
            with self.subTest(processor=processor):
                self.assertEqual(
                    judged("write cpu", 100, 90, title, processor), []
                )
                self.assertEqual(
                    judged_losses("write cpu", 100, 91, title, processor),
                    [(f"{unclear}: {said}", past)],
                )
        self.assertEqual(judged("write cpu", 100, 91), [])

    def test_the_loss_of_the_xeon_of_run_51855001133_is_accepted(self) -> None:
        for processor, past in ((XEON, False), (EMERALD, True), (EPYC, True)):
            with self.subTest(processor=processor):
                self.assertEqual(
                    judged("read cpu", 1.32, 1.77, "One NVMe", processor),
                    [past],
                )

    def test_the_synced_writes_of_run_51955134311_are_accepted(self) -> None:
        plain = [1009.0, 954.3, 963.8, 968.5, 865.3, 944.3, 946.5, 974.5, 955.5]
        ours = [757.3, 694.3, 738.3, 468.1, 440.6, 683.8, 551.1, 716.1, 739.6]
        runs = {
            f"{name}.fast": [{limits.SYNCED: speed} for speed in speeds]
            for name, speeds in (
                ("one", plain),
                ("plain", plain),
                ("ours", ours),
            )
        }
        named = {**table(), "title": "One NVMe"}
        found = server.measures_of(named, LAYOUTS, runs)
        for processor, past in (
            (EMERALD, False),
            (UNSEEN, False),
            (XEON, False),
            (EPYC, False),
        ):
            with self.subTest(processor=processor):
                ((loss, is_past),) = losses.losses(named, found, processor)
                self.assertIn(
                    f"{MINUS}25% (of {MINUS}23%, {MINUS}50%, {MINUS}25%): ",
                    loss,
                )
                self.assertEqual(is_past, past)

    def test_large_reads_of_a_partner_may_lose_up_to_their_limit(self) -> None:
        title = "One NVMe and its partner, an HDD"
        buys = "a bad block is repaired from the other copy"
        past = "past its limit, 70% of the speed of plain NixOS: "
        for ours, said, is_past in (
            (70.0, f"{MINUS}30%: {buys}", False),
            (69.0, f"{MINUS}31%: {past}{buys}", True),
        ):
            with self.subTest(ours=ours):
                self.assertEqual(
                    judged_losses("large read", 100.0, ours, title, EPYC),
                    [(f"{title}: Large file, read, {said}", is_past)],
                )

    def test_the_loss_of_the_xeon_of_run_51820856693_is_accepted(self) -> None:
        self.assertEqual(judged("write cpu", 7.40, 9.12), [False])

    def test_a_worse_one_and_one_nobody_accepted_stay_past(self) -> None:
        self.assertEqual(judged("write cpu", 7.40, 12.3), [True])
        self.assertEqual(judged("random write", 123.0, 100.0), [True])

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from dataclasses import replace
from pathlib import Path
from typing import Any
from unittest import mock

from cable import Wired
from radios import Connected, Identity, Result

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
history = importlib.import_module("history")
measures = importlib.import_module("measures")


def by_cable(**monados: Any) -> dict[str, Any]:  # ruff: ignore[ANN401]  # A field of any type.
    nixos = Wired(
        first_names=[30.0, 35.0, 40.0],
        next_names=[22.0],
        clocks=[0.3],
        doubts_impostor=False,
        uploads=[100.0, 110.0, 120.0],
    )
    ours = Wired(
        first_names=[75.0, 80.0, 90.0],
        next_names=[22.0],
        clocks=[5.2],
        doubts_impostor=True,
        uploads=[340.0, 350.0, 360.0],
    )
    return {"cable-nixos": nixos, "cable-monados": replace(ours, **monados)}


def by_wifi(
    machine: str = "fast",
    back_at_worst: float | None = None,
    **connected: Any,  # ruff: ignore[ANN401]  # A field of any type.
) -> dict[str, Any]:
    random = {"fe80::ff:fe00:c/64"}
    home = Identity(mac="02:00:00:00:00:0a", dhcp={"a"}, link_local=random)
    cafe = Identity(mac="02:00:00:00:00:0b", dhcp={"b"}, link_local=random)
    everywhere = replace(home, link_local={"fe80::ff:fe00:a/64"})
    ours = Connected(
        asleep=True,
        hides_name=True,
        hides_mac=True,
        hides_lookups=True,
        identity=home,
        latencies=[98.0] * 100,
        addresses=[130.0] * 20,
        upload=80.0,
        loaded=[40.0] * 40,
        silences=[143.0, 250.0, 255.0],
    )
    nixos = replace(
        ours,
        hides_name=False,
        hides_mac=False,
        hides_lookups=False,
        identity=everywhere,
        addresses=[400.0] * 20,
        upload=8.0,
        loaded=[410.0] * 40,
        silences=[700.0] * 3,
    )
    fast = replace(ours, asleep=False, latencies=[0.2] * 100)
    found = {
        name: Result(
            connected=result,
            back_after_a_minute=28.0,
            back_at_worst=67.0 if name == "fast" else 307.0,
            elsewhere=everywhere if name == "nixos" else cafe,
        )
        for name, result in (("nixos", nixos), ("saving", ours), ("fast", fast))
    }
    changed = found[machine]
    found[machine] = replace(
        changed,
        connected=replace(changed.connected, **connected),
        back_at_worst=back_at_worst or changed.back_at_worst,
    )
    return found


def run(wired: dict[str, Any], radios: dict[str, Any]) -> Any:  # ruff: ignore[ANN401]  # A class of a module imported by name.
    return history.Run(
        commit="5127031",
        processor="EPYC",
        versions={},
        settings={},
        results={
            "Cable": measures.wired_measures(wired),
            **measures.measures_of(radios),
        },
    )


def lost(wired: dict[str, Any], radios: dict[str, Any]) -> list[str]:
    found: list[str] = measures.lost_effects(
        wired, radios, run(wired, radios).results
    )
    return found


class LostEffectsTest(unittest.TestCase):
    def test_a_run_like_those_of_today_loses_nothing(self) -> None:
        self.assertEqual(lost(by_cable(), by_wifi()), [])

    def test_a_limit_by_cable(self) -> None:
        for field, at, past, said in (
            (
                "first_names",
                200.0,
                200.1,
                (
                    "Name looked up after 20 s of silence, median: "
                    "200.1 ms, limit 200 ms"
                ),
            ),
            (
                "next_names",
                60.0,
                60.1,
                (
                    "Name looked up right after another, median: "
                    "60.1 ms, limit 60 ms"
                ),
            ),
            (
                "clocks",
                11.0,
                11.1,
                (
                    "Clock one hour ahead, right after, median: "
                    "11.1 s, limit 11 s"
                ),
            ),
            (
                "uploads",
                250.0,
                249.96,
                (
                    "Upload to a far server, median: "
                    "249.96 Mbit/s, limit 250 Mbit/s"
                ),
            ),
        ):
            with self.subTest(field=field):
                self.assertEqual(lost(by_cable(**{field: [at]}), by_wifi()), [])
                self.assertEqual(
                    lost(by_cable(**{field: [past]}), by_wifi()),
                    [f"cable-monados: {said}"],
                )

    def test_a_limit_of_both_machines_by_wifi(self) -> None:
        for field, at, past, said in (
            (
                "loaded",
                [150.0],
                [150.1],
                (
                    "Wait of a packet during an upload on the slow line, "
                    "median: 150.1 ms, limit 150 ms"
                ),
            ),
            (
                "upload",
                50.0,
                49.9,
                "Upload on the lossy line: 49.9 Mbit/s, limit 50 Mbit/s",
            ),
            (
                "addresses",
                [350.0],
                [350.1],
                "From connecting to an address, median: 350.1 ms, limit 350 ms",
            ),
            (
                "silences",
                [143.0, 600.0, 700.0],
                [143.0, 600.1, 700.0],
                (
                    "Silence while moving to another access point, median: "
                    "600.1 ms, limit 600 ms"
                ),
            ),
        ):
            for machine in ("saving", "fast"):
                with self.subTest(field=field, machine=machine):
                    self.assertEqual(
                        lost(by_cable(), by_wifi(machine, **{field: at})), []
                    )
                    self.assertEqual(
                        lost(by_cable(), by_wifi(machine, **{field: past})),
                        [f"{machine}: {said}"],
                    )

    def test_a_limit_of_fast_alone(self) -> None:
        self.assertEqual(
            lost(by_cable(), by_wifi(latencies=[0.2] * 95 + [10.0] * 5)), []
        )
        self.assertEqual(
            lost(by_cable(), by_wifi(latencies=[0.2] * 95 + [10.1] * 5)),
            ["fast: Wait of a packet, 95 of 100 under: 10.1 ms, limit 10 ms"],
        )
        self.assertEqual(lost(by_cable(), by_wifi(back_at_worst=90.0)), [])
        self.assertEqual(
            lost(by_cable(), by_wifi(back_at_worst=90.1)),
            ["fast: Lost network found again, worst case: 90.1 s, limit 90 s"],
        )

    def test_a_probe_that_nixos_passes_read_nothing(self) -> None:
        cable = by_cable()
        cable["cable-nixos"] = replace(
            cable["cable-nixos"], doubts_impostor=True
        )
        self.assertEqual(
            lost(cable, by_wifi()),
            [
                (
                    "NixOS doubts the false clock too: nobody told one, or"
                    " NixOS has our setting now"
                )
            ],
        )
        unread = Identity(mac="02:00:00:00:00:0b", dhcp=set(), link_local=set())
        for found, labels in (
            ({"hides_name": True}, ["Host name hidden from the network"]),
            ({"hides_mac": True}, ["Real MAC hidden from the network"]),
            (
                {"hides_lookups": True},
                ["Names looked up hidden from the network"],
            ),
            (
                {"identity": unread},
                [
                    "Another MAC on another network",
                    "Another DHCPv6 identifier on another network",
                    (
                        "MAC of the last network hidden in the IPv6 "
                        "link-local address"
                    ),
                    "Another IPv6 link-local address on another network",
                ],
            ),
        ):
            with self.subTest(labels=labels):
                self.assertEqual(
                    lost(by_cable(), by_wifi("nixos", **found)),
                    [
                        f"nixos: {label}: yes too: the probe read nothing, or"
                        " NixOS has our setting now"
                        for label in labels
                    ],
                )

    def test_nixos_is_past_each_limit_that_guards_a_setting(self) -> None:
        cable = by_cable()
        cable["cable-nixos"] = replace(cable["cable-nixos"], uploads=[250.0])
        under_load = (
            "Wait of a packet during an upload on the slow line, median"
        )
        for found, label, limit in (
            (
                lost(cable, by_wifi()),
                "Upload to a far server, median",
                "250 Mbit/s",
            ),
            (
                lost(by_cable(), by_wifi("nixos", upload=50.0)),
                "Upload on the lossy line",
                "50 Mbit/s",
            ),
            (
                lost(by_cable(), by_wifi("nixos", loaded=[150.0])),
                under_load,
                "150 ms",
            ),
            (
                lost(by_cable(), by_wifi("nixos", latencies=[10.0])),
                "Wait of a packet, 95 of 100 under",
                "10 ms",
            ),
            (
                lost(by_cable(), by_wifi("nixos", back_at_worst=90.0)),
                "Lost network found again, worst case",
                "90 s",
            ),
        ):
            with self.subTest(label=label):
                self.assertEqual(
                    found,
                    [
                        (
                            f"nixos: {label}: {limit}, within the limit too:"
                            " the probe read nothing, or NixOS has our"
                            " setting now"
                        )
                    ],
                )

    def test_what_is_no_number(self) -> None:
        self.assertEqual(
            lost(
                by_cable(doubts_impostor=False),
                by_wifi(
                    "saving",
                    asleep=False,
                    hides_mac=False,
                    identity=Identity(
                        mac="02:00:00:00:00:0c", dhcp={"a"}, link_local=set()
                    ),
                ),
            ),
            [
                "monados believes a clock without authentication",
                "power save: {'nixos': True, 'saving': False, 'fast': False}",
                "saving: Real MAC hidden from the network: no",
                (
                    "saving: MAC of the last network hidden in the IPv6 "
                    "link-local address: no"
                ),
            ],
        )


class EntriesTest(unittest.TestCase):
    def setUp(self) -> None:
        self.last = run(by_cable(), by_wifi())

    def test_slower_uploads_show_on_the_same_processor_alone(self) -> None:
        slower = run(by_cable(uploads=[190.0]), by_wifi(upload=52.0))
        self.assertFalse(history.opens(self.last, slower))
        self.assertEqual(
            history.moves(self.last, slower),
            [
                ("Cable", "Upload to a far server, median", "monados"),
                ("Speed", "Upload on the lossy line", "`fast`"),
            ],
        )
        elsewhere = replace(slower, processor="Xeon")
        self.assertFalse(history.opens(self.last, elsewhere))
        self.assertEqual(history.moves(self.last, elsewhere), [])

    def test_the_uploads_of_a_slower_moment_have_not_moved(self) -> None:
        slower = run(by_cable(uploads=[300.0]), by_wifi(upload=65.0))
        self.assertEqual(history.moves(self.last, slower), [])

    def test_an_access_point_that_refuses_no_key_opens_no_entry(self) -> None:
        quick = run(by_cable(), by_wifi(silences=[139.0, 141.0, 142.0]))
        slow = run(by_cable(), by_wifi(silences=[146.0, 270.0, 280.0]))
        self.assertFalse(history.opens(quick, slow))
        self.assertFalse(history.opens(slow, quick))

    def test_one_silence_among_the_usual_ones_opens_no_entry(self) -> None:
        self.assertFalse(
            history.opens(
                self.last,
                run(by_cable(), by_wifi(silences=[143.0, 4500.0, 4500.0])),
            )
        )

    def test_silences_that_grow_a_little_at_a_time_open_an_entry(self) -> None:
        self.assertEqual(
            [
                history.opens(
                    self.last,
                    run(
                        by_cable(),
                        by_wifi(
                            silences=[143.0 + more, 250.0 + more, 255.0 + more]
                        ),
                    ),
                )
                for more in (80, 160, 240)
            ],
            [False, True, True],
        )

    def test_three_longer_silences_open_an_entry(self) -> None:
        longer = run(by_cable(), by_wifi(silences=[400.0, 401.0, 402.0]))
        self.assertTrue(history.opens(self.last, longer))


def told(**monados: Any) -> list[str]:  # ruff: ignore[ANN401]  # A field of any type.
    with (
        mock.patch.multiple(
            measures,
            described=lambda _: {"settings": {}, "versions": {}},
            measure_radios=lambda _: by_wifi(),
            measure_wired=lambda _: by_cable(**monados),
            page=mock.DEFAULT,
            Run=mock.DEFAULT,
        ),
        mock.patch.object(measures.history, "record") as record,
    ):
        measures.main(mock.Mock(), [mock.Mock()], [mock.Mock()] * 3)
    record.assert_called_once()
    lost: list[str] = record.call_args.args[4]
    return lost


class RedTest(unittest.TestCase):
    def test_an_effect_that_is_lost_is_recorded_as_a_red(
        self,
    ) -> None:
        self.assertEqual(told(first_names=[200.0]), [])
        self.assertEqual(
            told(first_names=[200.1]),
            [
                (
                    "cable-monados: Name looked up after 20 s of silence,"
                    " median: 200.1 ms, limit 200 ms"
                )
            ],
        )


if __name__ == "__main__":
    unittest.main()

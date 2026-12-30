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

import radios
from cable import Wired
from radios import Connected, Identity, Result

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
history = importlib.import_module("history")
measures = importlib.import_module("measures")

REFUSED = (
    "iperf3: error - unable to connect to server - server may have stopped "
    "running or use a different port, firewall issue, etc.: "
    "Connection refused\n"
)
CONNECTED = (
    "Connecting to host 10.2.0.2, port 5201\n"
    "[  5] local 10.1.0.42 port 51968 connected to 10.2.0.2 port 5201\n"
    "[ ID] Interval           Transfer     Bitrate         Retr  Cwnd\n"
)
RUNNING = (
    f"{CONNECTED}"
    "[  5]   0.00-1.01   sec  2.50 MBytes  20.8 Mbits/sec    0    639 KBytes\n"
    "[  5]   1.01-2.00   sec  2.38 MBytes  19.9 Mbits/sec    0    639 KBytes\n"
)
IDLE_WAIT = 10.4
LOADED_WAIT = 410.0


def failure(*uploads: str) -> str:
    try:
        radios.loaded_latencies(Uploading(*uploads))
    except AssertionError as error:
        return str(error)
    return ""


def reply(time: float) -> str:
    return (
        f"[{time:.6f}] 64 bytes from 10.1.0.42: "
        "icmp_seq=1 ttl=64 time=0.210 ms\n"
    )


def unreachable(time: float) -> str:
    return (
        f"[{time:.6f}] From 10.1.0.1 icmp_seq=1 Destination Host Unreachable\n"
    )


class Uploading:
    name = "nixos"

    def __init__(self, *uploads: str) -> None:
        self.uploads = list(uploads)
        self.said = ""

    def execute(self, _command: str) -> None:
        pass

    def succeed(self, command: str) -> str:
        if command.startswith("iperf3"):
            said = self.uploads.pop(0)
            self.said = said if "--forceflush" in command else ""
        elif command.startswith("cat"):
            return self.said
        elif command.startswith("ping"):
            wait = LOADED_WAIT if self.said == RUNNING else IDLE_WAIT
            return f"time={wait} ms\n" * radios.PINGS_UNDER_LOAD
        return ""


class Moving:
    def __init__(self, *, start: float, moving: str, end: float) -> None:
        self.start = start
        self.moving = moving
        self.end = end
        self.logged: list[str] = []

    def log(self, message: str) -> None:
        self.logged.append(message)

    def succeed(self, command: str, *_others: str) -> str:
        if command.startswith("ip -json"):
            return '[{"addr_info": [{"local": "10.1.0.42"}]}]'
        if "echo $EPOCHREALTIME; ip netns exec ap ping -D" in command:
            return f"{self.start:.6f}\n"
        if "echo $EPOCHREALTIME; pkill ping" in command:
            return f"{self.end:.6f}\n"
        if command.startswith("cat"):
            return self.moving
        return ""

    def wait_until_succeeds(self, _command: str) -> None:
        pass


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
    home = Identity(mac="a", dhcp={"a"}, link_local={"a"})
    cafe = Identity(mac="b", dhcp={"b"}, link_local={"a"})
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
            elsewhere=home if name == "nixos" else cafe,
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


def silence(moving: str) -> int:
    machine = Moving(start=100.0, moving=moving, end=104.5)
    return round(radios.longest_silence(machine))


class LongestSilenceTest(unittest.TestCase):
    def test_the_longest_wait_between_two_replies(self) -> None:
        self.assertEqual(
            silence(
                "".join(reply(time) for time in (100.02, 100.25, 102.5, 104.4))
            ),
            2250,
        )

    def test_a_machine_that_never_comes_back_is_silent_to_the_end(
        self,
    ) -> None:
        self.assertEqual(silence(reply(100.02) + reply(100.04)), 4460)

    def test_a_packet_that_finds_nobody_is_no_reply(self) -> None:
        self.assertEqual(
            silence(
                reply(100.02)
                + "".join(unreachable(time) for time in (101.0, 102.0, 103.0))
                + reply(104.02)
            ),
            4000,
        )

    def test_the_first_reply_ends_a_silence(self) -> None:
        self.assertEqual(silence(reply(103.0) + reply(104.4)), 3000)

    def test_a_machine_that_never_replies_is_silent_throughout(self) -> None:
        self.assertEqual(silence(""), 4500)

    def test_the_log_keeps_each_silence(self) -> None:
        machine = Moving(start=100.0, moving=reply(100.25), end=104.5)
        self.assertEqual(radios.silences(machine), [4250.0] * 3)
        self.assertEqual(machine.logged, ["silences: [4250, 4250, 4250]"])


class LoadedLatenciesTest(unittest.TestCase):
    def setUp(self) -> None:
        patched = mock.patch.object(radios, "time")
        self.clock = patched.start()
        self.addCleanup(patched.stop)

    def test_the_waits_are_those_during_an_upload(self) -> None:
        self.assertEqual(
            radios.loaded_latencies(Uploading(RUNNING)),
            [LOADED_WAIT] * 40,
        )
        self.clock.sleep.assert_called_once_with(4)

    def test_an_upload_that_is_refused_starts_again(self) -> None:
        self.assertEqual(
            radios.loaded_latencies(Uploading(REFUSED, REFUSED, RUNNING)),
            [LOADED_WAIT] * 40,
        )

    def test_an_upload_refused_three_times_fails_and_says_why(self) -> None:
        self.assertEqual(
            failure(REFUSED, REFUSED, REFUSED),
            f"nixos never uploaded: {REFUSED}",
        )

    def test_an_upload_that_sends_nothing_fails_at_once(self) -> None:
        self.assertEqual(
            failure(CONNECTED, RUNNING), f"nixos never uploaded: {CONNECTED}"
        )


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

    def test_what_is_no_number(self) -> None:
        self.assertEqual(
            lost(
                by_cable(doubts_impostor=False),
                by_wifi("saving", asleep=False, hides_mac=False),
            ),
            [
                "monados believes a clock without authentication",
                "power save: {'nixos': True, 'saving': False, 'fast': False}",
                "saving: Real MAC hidden from the network: no",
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


if __name__ == "__main__":
    unittest.main()

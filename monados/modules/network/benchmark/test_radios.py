# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import unittest
from unittest import mock

import radios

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


def counted(packets: int) -> str:
    return (
        "table inet asked {\n\tchain in_clear {\n"
        "\t\ttype filter hook prerouting priority raw; policy accept;\n"
        "\t\tmeta l4proto { tcp, udp } th dport 53 counter packets"
        f" {packets} bytes {57 * packets}\n\t}}\n}}\n"
    )


def reply(time: float) -> str:
    return (
        f"[{time:.6f}] 64 bytes from 10.1.0.42: "
        "icmp_seq=1 ttl=64 time=0.210 ms\n"
    )


def unreachable(time: float) -> str:
    return (
        f"[{time:.6f}] From 10.1.0.1 icmp_seq=1 Destination Host Unreachable\n"
    )


class Asking:
    name = "nixos"

    def __init__(self, packets: int, *, seen: int) -> None:
        self.packets = packets
        self.seen = seen

    def succeed(self, command: str) -> str:
        if "/dev/udp/10.2.0.2/53" in command:
            self.packets += self.seen
            return ""
        return counted(self.packets) if " nft list " in command else ""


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


class IdentityTest(unittest.TestCase):
    def test_an_address_tells_the_mac_it_was_made_from_alone(self) -> None:
        held = radios.Identity(
            mac="52:54:00:12:09:03",
            dhcp=set(),
            link_local={"fe80::1/64", "fe80::5054:ff:fe12:903/64"},
        )
        self.assertTrue(held.tells("52:54:00:12:09:03"))
        self.assertFalse(held.tells("52:54:00:12:09:02"))
        self.assertFalse(held.tells("50:54:00:12:09:03"))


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


class Identities(unittest.TestCase):
    def test_a_machine_that_asks_nothing_has_no_identifier(self) -> None:
        for log, told in (
            ("1310720 DHCPSOLICIT(network) 00:01:aa", ""),
            (
                "1310720 DHCPDISCOVER(network) 02:00",
                "nixos asked no address by DHCPv6",
            ),
        ):
            machine = mock.Mock(succeed=mock.Mock(return_value=log))
            machine.name = "nixos"
            said = ""
            with self.subTest(log=log):
                try:
                    found = radios.identity(machine)
                except AssertionError as error:
                    said = str(error)
                else:
                    self.assertEqual(found.dhcp, {"00:01:aa"})
                self.assertEqual(said, told)


class NamesInClear(unittest.TestCase):
    def test_a_name_asked_of_any_server_is_not_hidden(self) -> None:
        for before, hidden in ((0, True), (12, False)):
            with self.subTest(before=before):
                self.assertEqual(
                    radios.hides_lookups(Asking(before, seen=1)), hidden
                )

    def test_a_count_that_misses_another_server_fails(self) -> None:
        for before in (0, 12):
            said = ""
            with self.subTest(before=before):
                try:
                    radios.hides_lookups(Asking(before, seen=0))
                except AssertionError as error:
                    said = str(error)
                self.assertEqual(
                    said, "nixos: a name asked of 10.2.0.2 is not counted"
                )


if __name__ == "__main__":
    unittest.main()

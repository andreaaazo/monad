# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

import sizes

KEPT: sizes.Size = {
    "mebibytes": 200,
    "packages": {"linux": 100, "mesa": 80, "the packages under 10 MiB": 20},
}


START: sizes.Start = {
    "beside": 300,
    "bytes": 50 << 20,
    "host": "r2d2",
    "microcode": True,
    "room": 4096,
    "versions": 7,
}


def weighed(contents: list[tuple[str, float]]) -> sizes.Weighed:
    return {
        "start": START,
        "name": "server",
        "kept": KEPT,
        "contents": [(name, int(held * 1048576)) for name, held in contents],
    }


class Sizes(unittest.TestCase):
    def test_a_package_has_no_version(self) -> None:
        for name, package in {
            "linux-6.18.68-modules": "linux",
            "linux-firmware-20261124-zstd": "linux-firmware",
            "nixos-system-r2d2-27.05.20261216.23bf328": "nixos-system-r2d2",
            "python3-3.14.2": "python3",
            "unit-dbus-broker.service": "unit-dbus-broker.service",
            "source": "source",
        }.items():
            with self.subTest(name=name):
                self.assertEqual(sizes.package(name), package)

    def test_the_small_packages_are_counted_together(self) -> None:
        self.assertEqual(
            sizes.size(
                weighed(
                    [
                        ("linux-6.18-modules", 8),
                        ("linux-6.18", 2),
                        ("bash-5.3", 9.9),
                        ("jq-1.8", 5),
                        ("mesa-26.3", 300.4),
                    ]
                )
            ),
            {
                "mebibytes": 325,
                "packages": {
                    "linux": 10,
                    "mesa": 300,
                    "the packages under 10 MiB": 15,
                },
            },
        )

    def test_a_twentieth_more_is_let_through_and_no_byte_past_it(self) -> None:
        within = weighed([("linux-6.18", 210)])
        self.assertEqual(sizes.wrong(within), "")
        within["contents"].append(("a-byte", 1))
        self.assertIn("server weighs 210 MiB, 5%", sizes.wrong(within))

    def test_a_twentieth_less_is_let_through_and_no_byte_past_it(self) -> None:
        within = weighed([("linux-6.18", 100), ("mesa-26.3", 90)])
        self.assertEqual(sizes.wrong(within), "")
        within["contents"][0] = ("linux-6.18", 100 * 1048576 - 1)
        self.assertEqual(
            sizes.wrong(within),
            "server weighs 190 MiB, 5% less than the 200 of tests/sizes.json:"
            " what it lost could come back unseen, so write its new size in"
            ' tests/sizes.json:\n"server": {\n  "mebibytes": 190,\n'
            '  "packages": {\n    "linux": 100,\n    "mesa": 90\n  }\n}',
        )

    def test_a_package_not_listed_is_seen_whatever_the_host_weighs(
        self,
    ) -> None:
        for name, held, seen in (
            ("perl-5.42", 55, True),
            ("perl-5.42", 10.6, True),
            ("perl-5.42", 10.4, False),
            ("linux-7.0", 60, False),
        ):
            host = weighed([("mesa-26.3", 200 - held), (name, held)])
            with self.subTest(name=name, held=held):
                self.assertEqual(
                    sizes.wrong(host).startswith("server holds what"), seen
                )

    def test_a_red_lists_what_was_not_with_all_its_parts(self) -> None:
        self.assertEqual(
            sizes.wrong(
                weighed(
                    [
                        ("linux-6.18", 133),
                        ("gtk4-4.22", 6),
                        ("gtk4-4.22-dev", 6),
                        ("perl-5.42", 55),
                    ]
                )
            ),
            "server holds what tests/sizes.json does not list. Take away what"
            " nobody needs, or list it there, in MiB:\n"
            '{\n  "perl": 55,\n  "gtk4": 12\n}',
        )

    def test_what_a_workstation_no_longer_ships_is_seen_to_return(self) -> None:
        workstation = weighed(
            [
                ("the-rest", 3270),
                ("grub-2.12", 75),
                ("flite-2.2", 60),
                ("gtk4-4.22", 32),
                ("freepats-20060219", 32),
                ("gst-plugins-bad-1.28", 17),
                ("libajantv2-17.6", 14),
                ("the-others", 21),
            ]
        )
        workstation["kept"] = {
            "mebibytes": 3309,
            "packages": {"the-rest": 3270, "grub": 39},
        }
        self.assertIn(
            "weighs 3521 MiB, 6% more than the 3309 of tests/sizes.json, which"
            " lets it grow by 5%. What grew, in MiB: flite 60, not listed"
            " before; grub 75, not 39; freepats 32,",
            sizes.wrong(workstation),
        )

    def test_a_red_says_by_how_much_what_grew_and_what_to_write(self) -> None:
        heavy = weighed(
            [
                ("linux-6.19", 101),
                ("mesa-26.3", 70),
                ("python3-3.14", 138),
                ("bash-5.3", 9),
                ("jq-1.8", 9),
                ("gcc-16.2-lib", 6),
            ]
        )
        self.assertEqual(
            sizes.wrong(heavy),
            "server weighs 333 MiB, 66% more than the 200 of tests/sizes.json,"
            " which lets it grow by 5%. What grew, in MiB: python3 138, not"
            " listed before; the packages under 10 MiB 24, not 20; linux 101,"
            " not 100. Take away what nobody needs, or write its new size in"
            ' tests/sizes.json:\n"server": {\n  "mebibytes": 333,\n'
            '  "packages": {\n    "linux": 101,\n    "mesa": 70,\n'
            '    "python3": 138,\n    "the packages under 10 MiB": 24\n  }\n}',
        )

    def test_a_start_takes_half_of_its_partition_and_no_byte_past_it(
        self,
    ) -> None:
        for (beside, room, versions), held in {
            (7, 1024, 4): 132382720,
            (300, 4096, 4): 458227712,
            (300, 4096, 7): 261844406,
        }.items():
            start = START.copy()
            start["beside"] = beside
            start["bytes"] = held
            start["room"] = room
            start["versions"] = versions
            read = weighed([]) | {"start": start}
            with self.subTest(room=room, versions=versions):
                self.assertEqual(sizes.too_large(read), "")
                start["bytes"] += 1
                self.assertTrue(sizes.too_large(read))

    def test_a_red_says_what_the_partition_holds_and_why_half(
        self,
    ) -> None:
        for microcode, start in {
            True: "the start of r2d2, with Intel's microcode added,",
            False: "the start of r2d2",
        }.items():
            with self.subTest(microcode=microcode):
                self.assertEqual(
                    sizes.too_large(
                        weighed([])
                        | {
                            "start": START
                            | {"bytes": 314572800, "microcode": microcode}
                        }
                    ),
                    f"{start} takes 300.0 MiB. Its start partition holds 7 at"
                    " once, beside 300 MiB of other files: 2400 of 4096 MiB,"
                    " more than half. Once it is full no update enters, and no"
                    " formatted disk gets a larger one: the other half is"
                    " there to leave years to act. Take out of the start what"
                    " it does not need",
                )

    def test_a_file_too_heavy_stops_the_test(self) -> None:
        with TemporaryDirectory() as folder:
            file = Path(folder, "weighed.json")
            for (held, started), message in {
                (210, 50): "",
                (230, 50): "server weighs 230 MiB, 15%",
                (
                    210,
                    300,
                ): "the start of r2d2, with Intel's microcode added, takes",
            }.items():
                file.write_text(
                    json.dumps(
                        weighed([("linux-6.18", held)])
                        | {"start": START | {"bytes": started << 20}}
                    ),
                    encoding="utf-8",
                )
                said = ""
                try:
                    sizes.weigh(str(file))
                except AssertionError as error:
                    said = str(error)
                with self.subTest(held=held, started=started):
                    self.assertEqual(said[: len(message) or None], message)

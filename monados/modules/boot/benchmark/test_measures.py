# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
measures = importlib.import_module("measures")


def recorded(
    _folder: object, _name: str, _page: object, _run: object, past: list[str]
) -> None:
    if past:
        raise AssertionError("".join(past))


class Lost(unittest.TestCase):
    def test_the_passphrase_is_asked_six_seconds_earlier(self) -> None:
        self.assertEqual(
            measures.lost(
                {"nixos": [20.0, 14.0, 13.0], "monados": [8.0, 9.0, 6.0]}
            ),
            "",
        )
        self.assertEqual(
            measures.lost(
                {"nixos": [20.0, 14.0, 13.0], "monados": [8.01, 9.0, 6.0]}
            ),
            "the passphrase is asked 5.99 s earlier, not 6:"
            " {'nixos': [20.0, 14.0, 13.0], 'monados': [8.01, 9.0, 6.0]}",
        )

    def test_a_start_that_saves_less_turns_the_benchmark_red(self) -> None:
        said = {}
        for monados in (8.0, 9.0):
            waits = {"nixos": [14.0], "monados": [monados]}
            with mock.patch.multiple(
                measures,
                boots=lambda machine, waits=waits: waits[machine.name],
                description=mock.DEFAULT,
                history=mock.DEFAULT,
                page=mock.DEFAULT,
                Run=mock.DEFAULT,
            ) as fakes:
                fakes["history"].record.side_effect = recorded
                try:
                    measures.main(
                        mock.Mock(),
                        [SimpleNamespace(name=name) for name in waits],
                    )
                except AssertionError as error:
                    said[monados] = str(error)
        self.assertEqual(
            said,
            {
                9.0: "the passphrase is asked 5.00 s earlier, not 6:"
                " {'nixos': [14.0], 'monados': [9.0]}"
            },
        )

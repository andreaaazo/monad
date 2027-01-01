# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[3] / "tests"))

import remote

GUIDE = Path(__file__).resolve().parents[3] / "installer/README.md"


class StartingAgain(unittest.TestCase):
    def test_a_new_pc_types_no_step_that_its_machine_cannot_do(self) -> None:
        machine = mock.Mock()
        machine.wait_until_succeeds.return_value = "192.0.2.1\n"
        given = SimpleNamespace(guide=str(GUIDE))
        steps = remote.after_the_folder(machine, given)
        whole = remote.read_guide(
            given.guide, machine, "Start Again on a New PC"
        )
        self.assertEqual(
            [step.split()[0] for step in whole if step not in steps],
            ["mkdir", "nix", "nix", "rm", "git"],
        )
        self.assertEqual(
            [" ".join(step.split()[:4]) for step in steps],
            [
                "install -m 600 /srv/stick/server-second",
                "ssh-add ~/server-second",
                "ssh-keygen -t ed25519",
                "ssh alice@192.0.2.1 stat --format=%y",
                "ssh alice@192.0.2.1 tar --create",
                "ssh alice@192.0.2.1 cat /etc/monad/people/alice/person.nix",
                "sudo nix shell nixpkgs#age",
                "ssh-add -d ~/server-second; rm",
            ],
        )


if __name__ == "__main__":
    unittest.main()

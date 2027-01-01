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

MODULE = Path(__file__).resolve().parents[3]
SERVER = "alice@192.0.2.1"
BUILDS = f"--hostname monados --build-host {SERVER} --target-host {SERVER}"
FEATURES = "extra-experimental-features = nix-command flakes"
LOCKS = (
    "nix --extra-experimental-features 'nix-command flakes' flake lock"
    " --override-input monad"
)
DAY = (
    'find /nix/var/nix/profiles -lname "$(readlink /run/current-system)"'
    ' -printf "%TF\\n" | sort | tail -n 1'
)
PRINTS = "age-keygen -y /persist/keys/age.txt"
RELEASE = "andreaaazo/monad/TAG?dir=monados"
SENDS = f"ssh {SERVER} tar --create --directory=/etc/monad hosts/monados"
TAKES = "tar --extract --wildcards"
WRITES = 'install -D --mode=644 --backup=numbered /dev/stdin "$TAR_FILENAME"'


class Typing(unittest.TestCase):
    def setUp(self) -> None:
        self.machine = mock.Mock()
        self.machine.wait_until_succeeds.return_value = "192.0.2.1\n"

    def test_a_new_pc_types_no_step_that_its_machine_cannot_do(self) -> None:
        guide = str(MODULE / "installer/README.md")
        given = SimpleNamespace(guide=guide)
        steps = remote.after_the_folder(self.machine, given)
        whole = remote.read_guide(
            guide, self.machine, "Start Again on a New PC"
        )
        self.assertEqual(
            [step.split()[0] for step in whole if step not in steps],
            ["mkdir", "nix", "nix", "rm", "git"],
        )
        self.assertEqual(
            steps,
            [
                "install -m 600 /srv/stick/server-second ~/server-second",
                "ssh-add ~/server-second",
                "ssh-keygen -t ed25519",
                f"ssh {SERVER} '{DAY}'",
                f"{SENDS} | {TAKES} --to-command='{WRITES}' 'hosts/monados/*'",
                f"ssh {SERVER} cat /etc/monad/people/alice/person.nix",
                f"sudo nix shell nixpkgs#age --command {PRINTS}",
                "ssh-add -d ~/server-second; rm ~/server-second",
            ],
        )

    def test_a_pc_updates_a_server_by_steps_that_its_machine_can_do(
        self,
    ) -> None:
        self.assertEqual(
            remote.read(str(MODULE / "README.md"), self.machine),
            [
                "cd /home/owner/machines",
                f"export NIX_CONFIG='{FEATURES}'",
                "nix shell 'path:.#nixosConfigurations.monados.pkgs.nh'",
                f"nh os test --update path:. {BUILDS}",
                f"nh os switch path:. {BUILDS}",
                f"ssh {SERVER}",
                "sudo systemctl reboot",
                f"ssh {SERVER}",
                "sudo monad-boot confirm VERSION",
            ],
        )

    def test_a_pc_takes_no_lock_from_a_server(self) -> None:
        readme = str(MODULE / "README.md")
        for kind, typed in (
            (remote.DELETES_THE_LOCK, "rm flake.lock"),
            (remote.BRINGS_THE_LOCK, f"{LOCKS} 'github:{RELEASE}' path:."),
        ):
            with self.subTest(typed=typed):
                self.assertEqual(
                    [typed], remote.read(readme, self.machine, kind=kind)
                )


if __name__ == "__main__":
    unittest.main()

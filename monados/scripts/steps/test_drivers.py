# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import mock

import drivers

MODULE = Path(__file__).resolve().parents[2]
TY = """#!/bin/sh
for file in *.py; do read -r line <"$file"; echo "$line"; done
echo "$* in $(echo *.toml)"
echo "at home in ${HOME#"$PWD"}.${XDG_CONFIG_HOME#"$PWD"}."
echo "${VIRTUAL_ENV-none}"
case $(echo *.py) in *steps.py*) exit 1 ;; esac
"""
LIST = "(python.callPackage ../../../tests/python.nix { } [\n{}\n])"
TAKES = "  extraPythonPackages = python: [\n    {}\n  ];\n"
PASTES = "  testScript = ''\n    ${{builtins.readFile ./{}}}\n  '';\n"
NODES = "  servers = import ../../disks/vm-test/nodes.nix;\n"
FILES = {
    "flake-modules/benchmarks.nix": (
        "x = ../modules/boot/vm-test/far.nix;\n"
        "(python.callPackage ../tests/python.nix { } [ ../tests/all.py ])\n"
    ),
    "modules/disks/vm-test/nodes.nix": (
        f"  steps = python: [ {LIST.replace('{}', './steps.py')} ];\n"
    ),
    "modules/disks/vm-test/steps.py": "steps of disks\n",
    "modules/boot/vm-test/far.nix": (
        NODES
        + "  imports = [ ./own.nix ];\n"
        + "  extraPythonPackages = servers.steps;\n"
        + PASTES.format("far.py")
    ),
    "modules/boot/vm-test/far.py": "script far\n",
    "modules/boot/vm-test/own.nix": (
        TAKES.replace(
            "{}", LIST.replace("{}", "../../../tests/typed.py\n./steps.py")
        )
        + PASTES.format("own.py")
    ),
    "modules/boot/vm-test/own.py": "script own\n",
    "modules/boot/vm-test/right.nix": (
        NODES
        + "  asks = python3 (builtins.readFile ./inside.py);\n"
        + PASTES.format("right.py")
        + "  after = builtins.readFile ./inside.py;\n"
    ),
    "modules/boot/vm-test/inside.py": "inside the machine\n",
    "modules/boot/vm-test/right.py": "script right\n",
    "modules/boot/vm-test/steps.py": "steps of boot\n",
    "tests/all.py": "given to all\n",
    "tests/typed.py": "typed\n",
}
RUN = [
    "check --extra-search-path driver . in ty.toml",
    "at home in ..",
    "none",
]


class Check(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.module = Path(folder.name).resolve()
        for name, text in FILES.items():
            file = self.module / name
            file.parent.mkdir(exist_ok=True, parents=True)
            file.write_text(text, encoding="utf-8")
        self.ty = self.module / "ty"
        self.ty.write_text(TY, encoding="utf-8")
        self.ty.chmod(0o755)

    def check(self) -> dict[str, list[str]]:
        told = drivers.check(str(self.ty), "driver", self.module)
        return {name: said.splitlines() for name, said in told.items()}

    def test_a_driver_is_read_with_what_it_takes_and_no_more(self) -> None:
        with mock.patch.dict(os.environ, VIRTUAL_ENV="/of/the/machine"):
            told = self.check()
        self.assertEqual(
            told,
            {
                "modules/boot/vm-test/far.nix": [
                    "given to all",
                    "script far",
                    "steps of boot",
                    "typed",
                    *RUN,
                ],
                "modules/boot/vm-test/own.nix": [
                    "script own",
                    "steps of boot",
                    "typed",
                    *RUN,
                ],
            },
        )

    def test_a_driver_that_takes_the_steps_of_others_has_them(self) -> None:
        name = "modules/boot/vm-test/right.nix"
        file = self.module / name
        self.assertNotIn(name, self.check())
        takes = "  extraPythonPackages = servers.steps;\n"
        file.write_text(FILES[name] + takes, encoding="utf-8")
        self.assertEqual(
            self.check()[name], ["script right", "steps of disks", *RUN]
        )

    def test_each_test_in_a_machine_has_its_script_read(self) -> None:
        tests = {
            test
            for folder in ("benchmark", "vm-test")
            for test in MODULE.glob(f"**/{folder}/*.nix")
            if "testScript" in test.read_text(encoding="utf-8")
        }
        self.assertTrue(tests)
        self.assertEqual(set(drivers.drivers(MODULE)), tests)


if __name__ == "__main__":
    unittest.main()

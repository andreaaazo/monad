# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

import drivers

MODULE = Path(__file__).resolve().parents[2]
TY = """#!/bin/sh
cat ./*.py
echo "$*"
exit "$(cat ./*.py | grep --count wrong)"
"""
GIVES = "(python.callPackage ../../../tests/python.nix { } [\n{}\n])\n"
PASTES = "testScript = builtins.readFile ./{};\n"
FILES = {
    "flake-modules/benchmarks.nix": (
        "x = ../modules/boot/vm-test/far.nix;\n"
        "(python.callPackage ../tests/python.nix { } [ ../tests/all.py ])\n"
    ),
    "modules/disks/vm-test/nodes.nix": GIVES.replace("{}", "./steps.py"),
    "modules/disks/vm-test/steps.py": "steps of disks\n",
    "modules/boot/vm-test/far.nix": (
        PASTES.format("far.py")
        + "import ../../disks/vm-test/nodes.nix\nimport ./own.nix\n"
    ),
    "modules/boot/vm-test/far.py": "script far\n",
    "modules/boot/vm-test/own.nix": GIVES.replace(
        "{}", "../../../tests/typed.py\n./steps.py"
    ),
    "modules/boot/vm-test/right.nix": PASTES.format("right.py"),
    "modules/boot/vm-test/right.py": "script right\n",
    "modules/boot/vm-test/steps.py": "wrong steps of boot\n",
    "tests/all.py": "given to all\n",
    "tests/typed.py": "typed\n",
}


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

    def test_a_driver_is_read_with_all_it_is_given_and_its_own_steps(
        self,
    ) -> None:
        told = drivers.check(str(self.ty), "driver", self.module)
        self.assertEqual(list(told), ["modules/boot/vm-test/far.nix"])
        self.assertEqual(
            told["modules/boot/vm-test/far.nix"].splitlines(),
            [
                "given to all",
                "script far",
                "wrong steps of boot",
                "typed",
                "check --extra-search-path driver .",
            ],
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

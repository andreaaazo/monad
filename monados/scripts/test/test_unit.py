# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

UNIT = Path(__file__).resolve().parent / "unit"
SUITES = (
    "monados/benchmarks",
    "monados/modules/one/benchmark",
    "scripts/ci",
    "tools/checks/scripts/go",
)
LEFT_OUT = (
    "armorer/.ai-docs/reports/a/source",
    "tools/checks/scripts",
    "tools/checks/scripts/toml",
    "tools/maps/scripts",
)
MODULES = ("monados/installer/program", "monados/modules/disks/program")
OTHERS = ("armorer", "monados/claude_docs/reports/a/source")
BUILDS = (
    "installer",
    "monad-disks",
    "test-disk-readable",
    "test-disks-cards",
    "test-seal",
    "test-secrets-key",
    "test-ssh-key",
    "test-users-password",
)
PARTS = {*SUITES, *MODULES, *BUILDS, "nix-unit"}
FLAGS = "--extra-experimental-features nix-command flakes"
INPUTS = f"nix {FLAGS} flake prefetch-inputs --no-update-lock-file"
BUILD = f"nix {FLAGS} build --no-link --no-update-lock-file --print-build-logs"
PROGRAM = """#!/usr/bin/env bash
part=${{0##*/}}
if [[ ${{part}} == nix ]]; then
  part=${{!#}}
  if [[ ${{part}} == nixpkgs#* ]]; then
    echo '{work}/pinned'
    exit
  fi
  part=${{part##*#}}
  [[ $* != *' flake prefetch-inputs '* ]] || part=inputs
elif [[ ${{part}} == test ]]; then
  part=${{1#'{work}/repo/'}}
fi
echo "${{part}}" >>'{work}/ran'
echo "${{0##*/}} $*" >>'{work}/asked'
[[ " ${{RED}} " != *" ${{part}} "* ]]
"""
SUITE = """import os
import unittest


class Trial(unittest.TestCase):
    def test_trial(self) -> None:
        with open({ran!r}, "a") as ran:
            print({name!r}, file=ran)
        self.assertNotIn({name!r}, os.environ["RED"].split())
        self.assertEqual(os.environ["HTTPS_PROXY"], "http://127.0.0.1:9")
        self.assertEqual(os.environ["NO_PROXY"], "")
"""


class Unit(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.repo = self.work / "repo"
        self.unit = self.write("monados/scripts/test/unit", UNIT.read_text())
        self.write("monados/flake.lock", "{}")
        for name in (*SUITES, *LEFT_OUT):
            self.suite(name)
        self.write("scripts/ci/test_second.py", "")
        for name in (*MODULES, *OTHERS):
            self.write(f"{name}/go.mod", "")
        program = PROGRAM.format(work=self.work)
        self.write("tools/checks/scripts/go/test", program)
        programs = self.work / "pinned/bin"
        programs.mkdir(parents=True)
        for name in ("nix", "nix-unit"):
            (programs / name).write_text(program)
            (programs / name).chmod(0o755)
        (programs / "python3").write_text(
            f"#!/usr/bin/env bash\nexec '{sys.executable}' \"$@\"\n"
        )
        (programs / "python3").chmod(0o755)
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": f"{programs}:{os.environ['PATH']}",
            "XDG_CONFIG_HOME": "/dev/null",
        }
        self.git("init", "--quiet")
        self.git("add", ".")

    def write(self, name: str, text: str) -> Path:
        file = self.repo / name
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text)
        file.chmod(0o755)
        return file

    def suite(self, name: str) -> None:
        ran = str(self.work / "ran")
        self.write(f"{name}/test_trial.py", SUITE.format(name=name, ran=ran))

    def git(self, *arguments: str) -> None:
        git = shutil.which("git")
        self.assertIsNotNone(git)
        subprocess.run(
            [str(git), "-C", self.repo, *arguments],
            check=True,
            env=self.environment,
        )

    def ends(self, status: int, red: set[str]) -> list[str]:
        ended = subprocess.run(
            [self.unit],
            capture_output=True,
            check=False,
            env=self.environment | {"RED": " ".join(red)},
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        named = {
            line.removeprefix("unit: error: ").partition(": ")[0]
            for line in ended.stderr.splitlines()
            if line.startswith("unit: error: ")
        }
        self.assertEqual(named, red)
        self.said = ended.stderr
        first, *parts = (self.work / "ran").read_text().split()
        self.assertEqual(first, "inputs")
        return sorted(parts)

    def test_every_part_runs_once(self) -> None:
        self.assertEqual(self.ends(0, set()), sorted(PARTS))
        flake = f"git+file://{self.repo}?dir=monados&shallow=1"
        self.assertEqual(
            (self.work / "asked").read_text().splitlines(),
            [
                f"{INPUTS} {flake}",
                *(f"test {self.repo}/{module}" for module in MODULES),
                *(f"{BUILD} {flake}#{build}" for build in BUILDS),
                f"nix-unit {FLAGS} --flake {flake}#lib.tests",
            ],
        )

    def test_a_new_part_runs_with_no_list_to_change(self) -> None:
        self.suite("monados/modules/new")
        self.write("monados/new/go.mod", "")
        self.git("add", ".")
        ran = self.ends(0, set())
        self.assertIn("monados/modules/new", ran)
        self.assertIn("monados/new", ran)

    def test_no_go_module_is_refused(self) -> None:
        self.git("rm", "--quiet", "-r", "--cached", *MODULES)
        ended = subprocess.run(
            [self.unit],
            capture_output=True,
            check=False,
            env=self.environment | {"RED": ""},
            text=True,
        )
        self.assertEqual(ended.returncode, 78)
        self.assertIn(
            f"git tracks no go.mod in: {self.repo}/monados", ended.stderr
        )

    def test_each_red_is_named_and_stops_no_other_part(self) -> None:
        for red in ({part} for part in PARTS):
            with self.subTest(red=red):
                (self.work / "ran").unlink(missing_ok=True)
                self.assertEqual(self.ends(1, red), sorted(PARTS))

    def test_no_part_runs_when_the_inputs_do_not_come(self) -> None:
        self.assertEqual(self.ends(69, {"inputs"}), [])
        self.assertIn("no test ran: the network failed, or", self.said)

    def test_all_reds_are_named(self) -> None:
        self.assertEqual(self.ends(1, PARTS), sorted(PARTS))


if __name__ == "__main__":
    unittest.main()

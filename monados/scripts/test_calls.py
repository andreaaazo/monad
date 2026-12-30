# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests what a script asks of the pinned Nix, and what it does with it."""

import json
import os
import shutil
import subprocess
import unittest
from itertools import product
from pathlib import Path
from tempfile import TemporaryDirectory

HERE = Path(__file__).resolve().parent
CALLS = (
    ("docs",),
    ("history/add", "boot", "run", "page"),
    ("iso/build",),
    ("lock",),
    ("outdated",),
    ("run", "vader"),
    ("test/host",),
    ("test/iso",),
    ("test/slice",),
    ("update",),
)
LOCK = {"nodes": {"root": {"inputs": {"disko": "disko"}}}, "root": "root"}
NIX = """#!/usr/bin/env bash
asked=${!#}
if [[ ${0} == "${WORK}/bin/nix" ]]; then
  [[ $* == *" --inputs-from path:${MODULE} nixpkgs#"* ]] || exit 4
  echo "${WORK}/${asked}"
  exit "${UNFETCHED}"
fi
printf '%s\\n' "$*" >>"${WORK}/asked"
case " $* " in
  *' build '*) needs=(--no-link --no-update-lock-file --print-out-paths) ;;
  *' eval '* | *' run '*) needs=(--no-update-lock-file) ;;
  *' flake lock '* | *' flake update '*)
    needs=()
    file=${asked#path:}/flake.lock
    if [[ $* == *' --output-lock-file '* ]]; then
      file=${*: -2:1}
      cp "${MODULE}/flake.lock" "${file}"
    fi
    [[ -z ${MOVED} ]] || echo "${MOVED}" >"${file}"
    ;;
  *) exit 5 ;;
esac
for need in "${needs[@]}"; do
  [[ " $* " == *" ${need} "* ]] || exit 5
done
case " $* " in
  *' eval '*) printf 'one\\ntwo' ;;
  *' flake '*) printf 'warning: updating lock file %s\\nUpdated\\n' "${file}" ;;
  *'#iso '*) echo "${WORK}/hash-monados.iso" ;;
  *'#docs '*) echo "${WORK}/options" ;;
  *'#test-iso '*) echo "${WORK}/iso" ;;
  *.entries.*) echo "${WORK}/built/${asked##*.}" ;;
  *) echo "${WORK}/built" ;;
esac
exit "${STATUS}"
"""
MISE = """#!/usr/bin/env bash
printf 'mise %s\\n' "$*" >>"${WORK}/asked"
[[ -z ${TOOLS} || ${3} != lock ]] || echo "${TOOLS}" >"${2}/mise.lock"
exit "${MISE}"
"""
PYTHON = """#!/usr/bin/env bash
printf '%s\\n' "$*" >>"${WORK}/asked"
exit "${STATUS}"
"""
DRIVER = """#!/usr/bin/env bash
name=${0%/bin/*}
name=${name##*/}
[[ $* == "--no-interactive --output_directory ${XDG_RUNTIME_DIR}" ]] || exit 2
echo "driver of ${name}"
echo 'Test will time out and terminate in 10.0 seconds'
echo "run the VM test script, in ${TOOK}.0 seconds"
if [[ ${TMPDIR} == "${XDG_RUNTIME_DIR}" ]]; then
  [[ $(ls -d "${TMPDIR%/*}"/*/) == "${TMPDIR}/" ]] || exit 3
fi
mkdir "${XDG_RUNTIME_DIR}/monados" && cd "$_" || exit 3
mkdir -p "vm/${name}"
echo "install of ${name}" >"vm/${name}/install.log"
[[ ${name} != "${RED}" ]]
"""


class AskingThePinnedNix(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.module = self.work / "repo/monados"
        shared = [file.name for file in HERE.glob("*.bash")]
        for name in (*(call[0] for call in CALLS), *shared):
            text = (HERE / name).read_text(encoding="utf-8")
            text = text.replace("/dev/kvm", f"{self.work}/kvm")
            text = text.replace("=524288", "=${OPEN_FILES}")
            self.write(f"repo/monados/scripts/{name}", text)
        for name in (
            "benchmarks/results/boot.jsonl",
            "docs/options.md",
            "flake.nix",
            "hosts/vader/host.nix",
            "mise.lock",
            "mise.toml",
            "page",
            "run",
        ):
            self.write(f"repo/monados/{name}", "old\n")
        self.write("repo/monados/flake.lock", json.dumps(LOCK))
        for name in ("kvm", "options", "hash-monados.iso/iso/monados.iso"):
            self.write(name, "new\n")
        for name, text in (
            ("bin/mise", MISE),
            ("bin/nix", NIX),
            ("nixpkgs#nix^out/bin/nix", NIX),
            ("nixpkgs#python3^out/bin/python3", PYTHON),
        ):
            self.write(name, text)
        (self.work / "nixpkgs#nix^out/bin/nix-instantiate").symlink_to(
            str(shutil.which("nix-instantiate"))
        )
        for name in ("built/one", "built/two", "iso"):
            self.write(f"{name}/bin/nixos-test-driver", DRIVER)
        (self.work / "tmp").mkdir()

    def write(self, name: str, text: str) -> None:
        file = self.work / name
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(text, encoding="utf-8")
        file.chmod(0o755)

    def ends(
        self, status: int, name: str, *arguments: str, **more: str
    ) -> tuple[str, str]:
        ended = subprocess.run(
            [self.module / "scripts" / name, *arguments],
            capture_output=True,
            check=False,
            cwd=self.module,
            env={
                "HOME": str(self.work),
                "MISE": "0",
                "MODULE": str(self.module),
                "MOVED": "",
                "OPEN_FILES": "16",
                "PATH": f"{self.work}/bin:{os.environ['PATH']}",
                "RED": "",
                "STATUS": "0",
                "TMPDIR": str(self.work / "tmp"),
                "TOOK": "9",
                "TOOLS": "",
                "UNFETCHED": "0",
                "WORK": str(self.work),
            }
            | more,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        return ended.stdout, ended.stderr

    def assert_asked(self, end: str) -> None:
        asked = (self.work / "asked").read_text(encoding="utf-8")
        self.assertTrue(asked.endswith(f" {end}\n"), asked)

    def test_the_reference_of_the_options_is_written_or_compared(self) -> None:
        page = self.module / "docs/options.md"
        got = self.ends(1, "docs", "--check")[0]
        self.assertIn("docs/options.md from the options\n", got)
        self.assertIn("+new\n", got)
        self.ends(3, "docs", STATUS="3")
        self.assertEqual(page.read_text(encoding="utf-8"), "old\n")
        self.ends(0, "docs")
        self.assertEqual(page.read_text(encoding="utf-8"), "new\n")
        self.assertEqual(self.ends(0, "docs", "--check"), ("", ""))
        self.assert_asked(f"path:{self.module}#docs")

    def test_the_path_of_the_iso_is_printed(self) -> None:
        iso = f"{self.work}/hash-monados.iso/iso/monados.iso"
        self.assertEqual(self.ends(0, "iso/build")[0], f"{iso}\n")
        self.assert_asked(
            f"git+file://{self.work}/repo?dir=monados&exportIgnore=1#iso"
        )
        self.ends(3, "iso/build", STATUS="3")
        Path(iso).unlink()
        self.assertIn("ISO not found", self.ends(70, "iso/build")[1])

    def test_a_host_that_is_there_runs(self) -> None:
        self.ends(66, "run", "luke")
        self.ends(64, "run", "../hosts/vader")
        self.ends(3, "run", "vader", STATUS="3")
        vm = "nixosConfigurations.vader.config.system.build.vm"
        self.assert_asked(f"path:{self.module}#{vm}")

    def test_an_input_that_the_lock_holds_moves(self) -> None:
        self.assertIn("disko\n", self.ends(64, "update", "disk")[1])
        self.assertFalse((self.work / "asked").exists())
        for inputs in ((), ("disko",)):
            self.ends(3, "update", *inputs, STATUS="3")
            moved = " ".join(("update", *inputs))
            self.assert_asked(f"flake {moved} --flake path:{self.module}")

    def test_each_machine_runs_and_a_red_one_is_told(self) -> None:
        for name, red in product(("host", "slice"), ("", "one", "two")):
            with self.subTest(name, red=red):
                got, said = self.ends(int(bool(red)), f"test/{name}", RED=red)
                self.assert_asked(f"path:{self.module}#test-{name}")
                for machine in {"one", "two"} - {red}:
                    self.assertIn(f"{machine}: passed", got)
                    self.assertNotIn(machine, said)
                if red:
                    self.assertIn(f"driver of {red}\n", said)
                    self.assertIn(f"{red}: failed", said)
                    self.assertNotIn(red, got)
        said = self.ends(1, "test/host", RED="one")[1]
        self.assertTrue(said.startswith("install of one\n"), said)
        said = self.ends(1, "test/slice", TOOK="10")[1]
        self.assertIn("its limit of 10 s", said)

    def test_one_machine_runs_alone(self) -> None:
        for name in ("host", "slice"):
            with self.subTest(name):
                got = self.ends(0, f"test/{name}", "two", RED="one")[0]
                self.assertTrue(got.startswith("two: passed"), got)
                self.assert_asked(f"path:{self.module}#test-{name}.entries.two")
                self.ends(1, f"test/{name}", "one", RED="one")
                said = self.ends(64, f"test/{name}", "three")[1]
                self.assertIn("there are: one, two\n", said)

    def test_a_red_iso_is_red(self) -> None:
        got = self.ends(0, "test/iso")[0]
        self.assertEqual(got, "The ISO installs a host.\n")
        self.assert_asked(
            f"git+file://{self.work}/repo?dir=monados&exportIgnore=1#test-iso"
        )
        self.assertIn("driver of iso\n", self.ends(1, "test/iso", RED="iso")[1])

    def test_a_machine_starts_only_where_it_can_run(self) -> None:
        said = self.ends(69, "test/host", OPEN_FILES="2147483647")[1]
        self.assertIn("more open files", said)
        (self.work / "kvm").unlink()
        for name in ("host", "iso", "slice"):
            with self.subTest(name):
                self.assertIn("KVM is off", self.ends(69, f"test/{name}")[1])
        self.assertFalse((self.work / "asked").exists())
        got = self.ends(0, "test/slice", "--list")[0]
        self.assertEqual(got, "slices=one\ntwo\n")

    def test_the_locks_are_brought_in_line_or_compared(self) -> None:
        self.ends(6, "lock", MISE="6")
        self.assert_asked(f"-C {self.module} lock")
        self.ends(3, "lock", STATUS="3")
        self.assert_asked(f"flake lock path:{self.module}")
        self.assertEqual(self.ends(0, "lock", "--check"), ("", ""))
        for moved in ({"MOVED": "new"}, {"TOOLS": "new"}):
            with self.subTest(moved):
                got, said = self.ends(1, "lock", "--check", **moved)
                self.assertIn("+new\n", got)
                self.assertIn("is not in line with", said)
        self.ends(69, "lock", "--check", STATUS="3")
        for name, text in (("flake", json.dumps(LOCK)), ("mise", "old\n")):
            lock = self.module / f"{name}.lock"
            self.assertEqual(lock.read_text(encoding="utf-8"), text)

    def test_what_has_a_newer_release_is_listed(self) -> None:
        self.ends(6, "outdated", MISE="6")
        self.assert_asked(f"-C {self.module} outdated --bump")
        self.assertIn("at its newest", self.ends(0, "outdated")[0])
        self.assertEqual(self.ends(0, "outdated", MOVED="new")[0], "Updated\n")
        self.ends(69, "outdated", STATUS="3")
        lock = (self.module / "flake.lock").read_text(encoding="utf-8")
        self.assertEqual(lock, json.dumps(LOCK))

    def test_a_run_goes_to_the_history_of_its_benchmark(self) -> None:
        self.ends(0, "history/add", "boot", "run", "page")
        program, history, page = (
            f"{self.module}/{name}"
            for name in (
                "benchmarks/history.py",
                "benchmarks/results/boot.jsonl",
                "docs/benchmarks/boot.md",
            )
        )
        self.assert_asked(f"-B {program} {history} {page} run page")
        self.ends(65, "history/add", "boot", "run", "page", STATUS="1")

    def test_with_no_lock_or_no_pinned_tool_nothing_is_done(self) -> None:
        for call in CALLS:
            with self.subTest(call):
                said = self.ends(69, *call, UNFETCHED="1")[1]
                why = f"pinned by: {self.module}/flake.lock\n"
                self.assertTrue(said.endswith(why), said)
        (self.module / "flake.lock").unlink()
        for call in CALLS:
            if call != ("lock",):
                with self.subTest(call):
                    said = self.ends(78, *call)[1]
                    self.assertIn("lock file not found", said)
        self.assertFalse((self.work / "asked").exists())

    def test_a_word_too_many_is_refused(self) -> None:
        for name in ("docs", "iso/build", "lock", "outdated", "test/iso"):
            with self.subTest(name):
                self.assertIn("argument: x\n", self.ends(64, name, "x")[1])


if __name__ == "__main__":
    unittest.main()

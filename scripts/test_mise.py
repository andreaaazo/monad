# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests what bootstrap and lock ask of mise and nix, and what they say."""

import os
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
CHECKS = "tools/checks/scripts"
FILES = (
    f"{CHECKS}/frame.bash",
    f"{CHECKS}/pinned.bash",
    "armorer/scripts/bootstrap",
    "armorer/scripts/lock",
    "scripts/bootstrap",
    "scripts/lock",
)
MISE = """#!/usr/bin/env bash
printf 'mise %s\\n' "$*" >>"${WORK}/asked"
[[ ${MISE_IGNORED_CONFIG_PATHS} == "${WORK}/.config/mise:/etc/mise" ]] || exit 9
if [[ ${2} != "${WORK}/repo"* ]]; then
  [[ ${2} == "${MISE_TRUSTED_CONFIG_PATHS#/a:}"/* ]] || exit 9
  [[ $(cat "${2}"/{mise.toml,mise.lock,.mise/locks/uv.lock}) == "${HELD}" ]] \\
    || exit 9
fi
[[ -z ${NEW} ]] || echo "${NEW}" >"${2}/${NEW}"
echo 'what mise says' >&2
exit "${MISE}"
"""
NIX = """#!/usr/bin/env bash
if [[ ${0} == "${WORK}/bin/nix" ]]; then
  [[ $* == *" path:${WORK}/repo/tools/checks nixpkgs#nix^out" ]] || exit 9
  echo "${WORK}/pinned"
  exit
fi
printf 'nix %s\\n' "${*: 5}" >>"${WORK}/asked"
[[ -z ${INPUTS} ]] || echo "${INPUTS}" >"${*: -1}"
echo 'what nix says' >&2
exit "${NIX}"
"""
PIN = """lockfile_version = 5

[[tools.jq]]
version = "1.8.2"
backend = "aqua:jqlang/jq"
specifiers = ["{pin}"]
"""
GRAPH = ".mise/locks/uv.lock"
HELD = f"[tools]\n{PIN.format(pin='1.8.2')}old"


class AskingMise(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.repo = self.work / "repo"
        for name in FILES:
            self.write(f"repo/{name}", (ROOT / name).read_text("utf-8"))
        self.write("repo/mise.toml", "")
        self.write("repo/tools/checks/flake.lock", "")
        for module in ("armorer", "plain", "a flake"):
            self.write(f"repo/{module}/mise.toml", "[tools]\n")
            self.write(f"repo/{module}/mise.lock", PIN.format(pin="1.8.2"))
            self.write(f"repo/{module}/{GRAPH}", "old\n")
        self.write("repo/a flake/flake.nix", "")
        self.write("repo/a flake/flake.lock", "old\n")
        self.write("bin/mise", MISE)
        self.write("bin/nix", NIX)
        self.write("pinned/bin/nix", NIX)
        (self.work / "tmp").mkdir()

    def write(self, name: str, text: str) -> None:
        file = self.work / name
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(text, encoding="utf-8")
        file.chmod(0o755)

    def ends(
        self, status: int, *call: str, **more: str
    ) -> tuple[str, str, list[str]]:
        asked = self.work / "asked"
        asked.write_text("", encoding="utf-8")
        ended = subprocess.run(
            call,
            capture_output=True,
            check=False,
            cwd=self.repo,
            env={
                "HELD": HELD,
                "HOME": str(self.work),
                "INPUTS": "",
                "MISE": "0",
                "MISE_TRUSTED_CONFIG_PATHS": "/a",
                "NEW": "",
                "NIX": "0",
                "PATH": f"{self.work}/bin:{os.environ['PATH']}",
                "TMPDIR": str(self.work / "tmp"),
                "WORK": str(self.work),
            }
            | more,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        lines = asked.read_text("utf-8").splitlines()
        return ended.stdout, ended.stderr, lines

    def test_every_lock_says_when_it_is_not_in_line(self) -> None:
        for call, module in (
            (("armorer/scripts/lock", "--check"), "armorer"),
            (("scripts/lock", "--check", "plain"), "plain"),
            (("scripts/lock", "--check", "a flake"), "a flake"),
        ):
            with self.subTest(module):
                self.assertEqual(self.ends(0, *call)[:2], ("", ""))
                for name in ("mise.lock", GRAPH, "mise.local.lock"):
                    got, said, _ = self.ends(1, *call, NEW=name)
                    self.assertIn(f"+{name}\n", got)
                    self.assertIn("not in line with its mise.toml", said)
                self.assertIn(
                    "what mise says", self.ends(69, *call, MISE="1")[1]
                )
                kept = (self.repo / module / GRAPH).read_text("utf-8")
                self.assertEqual(kept, "old\n")

    def test_a_comparison_that_fails_is_not_green(self) -> None:
        self.write("bin/diff", "#!/usr/bin/env bash\nexit 2\n")
        self.ends(2, "scripts/lock", "--check", "plain")

    def test_a_flake_is_locked_again_by_the_pinned_nix(self) -> None:
        call = ("scripts/lock", "--check", "a flake")
        got, said, asked = self.ends(1, *call, INPUTS="new")
        self.assertIn("-old\n+new\n", got)
        self.assertIn("or flake.nix: run task lock", said)
        words = f"nix flake lock path:{self.repo}/a flake --output-lock-file "
        inside = f"{words}{self.work / 'tmp'}/"
        self.assertTrue(asked[1].startswith(inside), asked)
        self.assertIn("what nix says", self.ends(69, *call, NIX="1")[1])
        kept = (self.repo / "a flake/flake.lock").read_text("utf-8")
        self.assertEqual(kept, "old\n")

    def test_the_locks_are_brought_in_line_in_order(self) -> None:
        tools = "mise -C {0} lock"
        inputs = "nix flake lock path:{0} --output-lock-file {0}/flake.lock"
        for module, want in (("plain", [tools]), ("a flake", [tools, inputs])):
            with self.subTest(module):
                call = ("scripts/lock", module)
                folder = f"{self.repo}/{module}"
                asked = self.ends(0, *call)[2]
                self.assertEqual(asked, [line.format(folder) for line in want])
                self.assertEqual(len(self.ends(3, *call, MISE="3")[2]), 1)
        self.ends(4, "scripts/lock", "a flake", NIX="4")

    def test_a_version_that_nothing_pins_is_refused(self) -> None:
        self.write("repo/plain/mise.lock", PIN.format(pin="1.8.1"))
        for option in ((), ("--check",)):
            with self.subTest(option):
                call = ("scripts/lock", *option, "plain")
                _, said, asked = self.ends(1, *call)
                self.assertIn('version "1.8.2" for the pin ["1.8.1"]', said)
                self.assertIn(": take [[tools.jq]] out of it", said)
                self.assertEqual(asked, [])

    def test_a_folder_with_no_pins_is_refused(self) -> None:
        (self.repo / "plain/mise.lock").unlink()
        self.ends(0, "scripts/lock", "plain")
        (self.repo / "plain/mise.toml").unlink()
        for status, call, why in (
            (64, (), "missing required argument: DIRECTORY"),
            (66, ("gone",), "readable directory not found: gone"),
            (78, ("plain",), "configuration not found: "),
        ):
            with self.subTest(call):
                self.assertIn(why, self.ends(status, "scripts/lock", *call)[1])

    def test_the_tools_come_from_their_locks(self) -> None:
        for folder, call in (
            ("", ("scripts/bootstrap",)),
            ("", ("scripts/bootstrap", "--monorepo")),
            ("/armorer", ("armorer/scripts/bootstrap",)),
        ):
            with self.subTest(call):
                asked = self.ends(3, *call, MISE="3")[2]
                words = f"mise -C {self.repo}{folder} install --locked"
                self.assertEqual(asked, [" ".join((words, *call[1:]))])
        self.ends(64, "scripts/bootstrap", "x")


if __name__ == "__main__":
    unittest.main()

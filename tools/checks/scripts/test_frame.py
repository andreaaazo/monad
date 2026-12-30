# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

FRAME = Path(__file__).resolve().parent / "frame.bash"
TOOL = """#!/usr/bin/env bash
source "${BASH_SOURCE[0]%/*}/../frame.bash" || exit 69

usage() { printf 'the usage\\n'; }

selects() {
  [[ -z ${NO:-} ]] || return "${NO}"
  [[ ${1} == *.a ]] || starts_with 'a[0-9]*' "${1}"
}

main() {
  parse_arguments "$@"
  use_config a/a.yml
  use_tool a
  find_files 'A files'
  [[ -z ${BREAKS:-} ]] || false
  printf '%s\\0' "${check_only}" "${config}" "${tool}" "${files[@]}"
}

main "$@"
"""
MISE = """#!/usr/bin/env bash
[[ $* == "-C ${CHECKS} which ${PINNED}" ]] && printf '/the/%s\\n' "${PINNED}"
"""
SOURCED = """#!/usr/bin/env bash
source tools/fmt .
"""
GIT = """#!/usr/bin/env bash
[[ $* == rev-parse* ]] && printf 'true\\n'
"""
EMPTY = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
INDEX = f"""100644 {EMPTY} 1\tb b.a
100644 {EMPTY} 2\tb b.a
100644 {EMPTY} 0\tgone.a
"""
FILES = ("b b.a", "c\nd.a", "run/1", "run/2", "x/-e.a")
PROGRAMS = {
    "run/1": "#!/usr/bin/env a1 -x\n",
    "run/2": "#!/bin/a",
}
OTHERS = {
    "a.b": "",
    "ignored.a": "",
    "other/1": "#!/usr/bin/env ab\n",
    "other/2": "#!/bin/b\n#!/bin/a\n",
    "other/3": "/bin/a\n",
}
MISUSE = 64
CALLS = (
    ("fmt", (), MISUSE, "missing required argument: DIRECTORY"),
    ("fmt", (".", "x"), MISUSE, "unexpected argument: x"),
    ("fmt", ("--no", "."), MISUSE, "unknown option: --no"),
    ("lint", ("--check", "."), MISUSE, "unknown option: --check"),
    ("fmt", ("none",), 66, "readable directory not found: none"),
    ("fmt", ("a.b",), 66, "readable directory not found: a.b"),
    ("fmt", ("../unlisted",), 66, "directory not found: ../unlisted"),
    ("fmt", ("../unsearched",), 66, "not found: ../unsearched"),
    ("lint", ("empty",), 0, "lint: no A files found in empty"),
)


class FrameTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.checks = self.work / "checks"
        self.config = self.write("checks/config/a/a.yml", "")
        for name in ("fmt", "lint"):
            self.write(f"checks/scripts/a/{name}", TOOL)
        shutil.copy(FRAME, self.checks / "scripts")
        self.write("bin/mise", MISE)
        for name in ("bash", "git", "sort"):
            (self.work / "bin" / name).symlink_to(str(shutil.which(name)))
        for name in (*FILES, "empty/a"):
            self.write(f"repo/{name}", PROGRAMS.get(name, ""))
        for name, text in OTHERS.items():
            self.write(f"repo/{name}", text)
        self.write("repo/.gitignore", "ignored.a\n")
        self.repo = self.work / "repo"
        (self.repo / "link.a").symlink_to("b b.a")
        (self.repo / "tools").symlink_to(self.checks / "scripts/a")
        (self.work / "unlisted").mkdir(0o100)
        (self.work / "unsearched").mkdir(0o400)
        self.environment = {
            "CDPATH": str(self.repo),
            "CHECKS": str(self.checks),
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": str(self.work / "bin"),
            "PINNED": "a",
        }
        for command in (("init", "--quiet"), ("update-index", "--index-info")):
            subprocess.run(
                [str(shutil.which("git")), *command],
                check=True,
                cwd=self.repo,
                env=self.environment,
                input=INDEX,
                text=True,
            )

    def write(self, name: str, text: str) -> Path:
        file = self.work / name
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text)
        file.chmod(0o755)
        return file

    def ends(
        self, status: int, name: str, *arguments: str, **more: str
    ) -> tuple[str, str]:
        ended = subprocess.run(
            [f"tools/{name}", *arguments],
            capture_output=True,
            check=False,
            cwd=self.repo,
            env=self.environment | more,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout, ended.stderr

    def test_a_script_gets_what_it_asks_for(self) -> None:
        for name, options, check_only in (
            ("fmt", (), "false"),
            ("fmt", ("--check",), "true"),
            ("lint", (), "false"),
        ):
            with self.subTest(name, options=options):
                got, said = self.ends(0, name, *options, ".")
                given = [check_only, str(self.config), "/the/a", *FILES, ""]
                self.assertEqual(got.split("\0"), given)
                self.assertEqual(said, "")
        self.assertIn("x/-e.a", self.ends(0, "lint", "--", "x")[0])

    def test_a_wrong_call_says_why(self) -> None:
        for name, arguments, status, why in CALLS:
            with self.subTest(why):
                said = self.ends(status, name, *arguments)[1]
                self.assertIn(why, said)
                self.assertEqual("the usage" in said, status == MISUSE)
        for option in ("-h", "--help"):
            got = self.ends(0, "fmt", option)
            self.assertEqual(got, ("the usage\n", ""))

    def test_a_script_that_is_sourced_runs_nothing(self) -> None:
        self.write("checks/scripts/a/sourced", SOURCED)
        said = self.ends(69, "sourced")
        why = "fmt: error: this script must be executed as a file\n"
        self.assertEqual(said, ("", why))

    def test_what_is_missing_stops_it(self) -> None:
        said = self.ends(69, "fmt", ".", PINNED="b")[1]
        self.assertIn(
            f"a is not pinned or not installed for: {self.checks}", said
        )
        (self.work / "bin/git").unlink()
        self.assertIn("git executable", self.ends(69, "fmt", ".")[1])
        (self.work / "bin/mise").unlink()
        self.assertIn("mise executable", self.ends(69, "fmt", ".")[1])
        for change in (
            lambda: self.config.chmod(0),
            self.config.unlink,
            self.config.mkdir,
        ):
            change()
            said = self.ends(78, "fmt", ".")[1]
            self.assertIn(f"configuration not found: {self.config}", said)

    def test_a_list_that_git_cannot_give_is_no_empty_list(self) -> None:
        shutil.rmtree(self.repo / ".git")
        self.assertIn("usable Git work tree", self.ends(64, "fmt", ".")[1])
        (self.work / "bin/git").unlink()
        self.write("bin/git", GIT)
        self.assertIn("cannot list the files", self.ends(70, "fmt", ".")[1])

    def test_a_script_that_cannot_select_leaves_no_file_out(self) -> None:
        said = self.ends(70, "fmt", ".", NO="2")[1]
        self.assertIn("cannot tell whether to read: ", said)
        (self.repo / "a.b").chmod(0)
        said = self.ends(70, "fmt", ".")[1]
        self.assertIn("cannot tell whether to read: a.b", said)

    def test_a_command_that_fails_is_named_with_its_place(self) -> None:
        said = self.ends(70, "fmt", ".", BREAKS="1")[1]
        self.assertRegex(
            said, r"tools/fmt:16: command exited with status 1: false"
        )


if __name__ == "__main__":
    unittest.main()

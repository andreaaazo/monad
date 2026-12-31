# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests the steps that the scripts share, and each script that takes them."""

import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

HERE = Path(__file__).resolve().parent
WITHOUT = {"bootstrap", "lock"}
TYPED = {
    "copy": "nix run path:.#copy -- [",
    "secrets/owner": "nix run path:.#secrets -- owner [",
    "secrets/secrets": "nix run path:.#secrets -- [",
    "secrets/sync": "nix run path:.#secrets -- sync [",
}
SCRIPT = """#!/usr/bin/env bash
source "${BASH_SOURCE[0]%/*}/../frame.bash" || exit 69
usage() { printf 'Usage: %s\\n' "${PROGRAM_NAME}"; }
main() {
  take_no_argument "$@"
  [[ ${HOW} != early ]] || kill -TERM $$
  use_work_dir
  printf '%s\\n' "${MODULE_DIR}" "${work_dir}"
  case ${HOW} in
    fails) false ;;
    inside) HOW=$(false; echo on) ;;
    piped) false | true ;;
    unset) printf '%s\\n' "${none}" ;;
    globs) printf '%s\\n' /* ;;
    EX_*) die "${!HOW}" 'the reason' ;;
    *) [[ -z ${HOW} ]] || kill -s "${HOW}" $$ ;;
  esac
}
main "$@"
"""
SOURCED = "#!/usr/bin/env bash\nsource scripts/a/tool\necho on\n"
STATUSES = {
    "EX_USAGE": 64,
    "EX_DATAERR": 65,
    "EX_NOINPUT": 66,
    "EX_UNAVAILABLE": 69,
    "EX_SOFTWARE": 70,
    "EX_CANTCREAT": 73,
    "EX_CONFIG": 78,
}
SIGNALS = {"HUP": 129, "INT": 130, "TERM": 143}


class TakingTheFrame(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        for name, text in (("tool", SCRIPT), ("sourced", SOURCED)):
            file = self.work / "scripts/a" / name
            file.parent.mkdir(exist_ok=True, parents=True)
            file.write_text(text)
            file.chmod(0o755)
        shutil.copy(HERE / "frame.bash", self.work / "scripts")
        (self.work / "elsewhere/scripts/a").mkdir(parents=True)
        (self.work / "tmp").mkdir()

    def ends(
        self, status: int, *command: str | Path, how: str = "", **more: str
    ) -> tuple[str, str]:
        ended = subprocess.run(
            command,
            capture_output=True,
            check=False,
            cwd=self.work,
            env={
                "CDPATH": str(self.work / "elsewhere"),
                "HOW": how,
                "PATH": os.environ["PATH"],
                "TMPDIR": str(self.work / "tmp"),
            }
            | more,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        return ended.stdout, ended.stderr

    def test_a_script_knows_its_module_and_its_folder_goes(self) -> None:
        (self.work / "elsewhere/link").symlink_to(self.work / "scripts")
        for tool in ("scripts/a/tool", "elsewhere/link/a/tool"):
            with self.subTest(tool):
                got, said = self.ends(0, tool)
                module, work = map(Path, got.splitlines())
                self.assertEqual((module, said), (self.work, ""))
                self.assertEqual(work.parent, self.work / "tmp")
        why = "tool: error: cannot create a temporary directory\n"
        said = self.ends(73, "scripts/a/tool", TMPDIR="/none")[1]
        self.assertTrue(said.endswith(why), said)

    def test_a_failure_says_the_script_and_the_place(self) -> None:
        for how, line in (("fails", 10), ("inside", 11), ("piped", 12)):
            with self.subTest(how):
                said = self.ends(70, "scripts/a/tool", how=how)[1]
                place = f"scripts/a/tool:{line}"
                why = f"{place}: command exited with status 1: "
                self.assertTrue(said.startswith(f"tool: error: {why}"), said)
        said = self.ends(1, "scripts/a/tool", how="unset")[1]
        self.assertIn("none: unbound variable", said)
        self.assertIn("/*\n", self.ends(0, "scripts/a/tool", how="globs")[0])

    def test_each_status_and_each_signal_has_its_number(self) -> None:
        for name, status in STATUSES.items():
            with self.subTest(name):
                said = self.ends(status, "scripts/a/tool", how=name)[1]
                self.assertEqual(said, "tool: error: the reason\n")
        for name, status in SIGNALS.items():
            with self.subTest(name):
                self.ends(status, "scripts/a/tool", how=name)
        self.ends(-15, "scripts/a/tool", how="early")

    def test_a_script_with_no_argument_takes_none_but_help(self) -> None:
        for words in (("-h",), ("--help",), ("--help", "x")):
            with self.subTest(words):
                got = self.ends(0, "scripts/a/tool", *words)
                self.assertEqual(got, ("Usage: tool\n", ""))
        for words, what in (
            (("x",), "unexpected argument"),
            (("x", "y"), "unexpected argument"),
            (("-x",), "unknown option"),
        ):
            with self.subTest(words):
                why = f"tool: error: {what}: {words[0]}\n\nUsage: tool\n"
                got = self.ends(64, "scripts/a/tool", *words)
                self.assertEqual(got, ("", why))

    def test_a_script_that_is_sourced_runs_nothing(self) -> None:
        why = "tool: error: this script must be executed as a file\n"
        self.assertEqual(self.ends(69, "scripts/a/sourced"), ("", why))

    def test_each_script_starts_helps_and_refuses(self) -> None:
        scripts = {
            str(file.relative_to(HERE))
            for file in HERE.rglob("*")
            if file.is_file()
            and not file.suffix
            and file.parent.name != "bench"
        }
        self.assertLess(WITHOUT, scripts)
        for name in scripts:
            with self.subTest(name):
                script = HERE / name
                start = script.read_text(encoding="utf-8").splitlines()[6]
                frame = f"/{'../' * name.count('/')}frame.bash"
                taken = f'source "${{BASH_SOURCE[0]%/*}}{frame}" || exit 69'
                self.assertEqual(start == taken, name not in WITHOUT)
                got, said = self.ends(0, script, "--help")
                typed = TYPED.get(name, script.name)
                self.assertTrue(got.startswith(f"Usage: {typed}"), got)
                self.assertEqual(said, "")
                got, said = self.ends(64, script, "--nope")
                self.assertEqual(got, "")
                why = rf"{script.name}: error: un.+: --nope\n\nUsage: "
                self.assertRegex(said, f"^{why}")


if __name__ == "__main__":
    unittest.main()

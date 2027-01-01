# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import platform
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = Path(__file__).resolve().parents[1]
MEASURE = """\
#!/usr/bin/env bash
[[ ${1} == --run && ${3} == boot && $# == 3 ]] || exit 4
what=$(<"${0%/scripts/measure}/what")
echo "run ${what}" >>"${WORK}/asked"
echo "log of ${what}"
echo "fault of ${what}" >&2
case ${what} in
  red) echo "${what}" >"${2}.red"; exit 1 ;;
  lost) exit 1 ;;
  empty) : >"${2}" ;;
  *) echo "${what}" >"${2}" ;;
esac
"""
NIX = """\
#!/usr/bin/env bash
asked=${!#}
if [[ ${asked} == nixpkgs#* ]]; then
  echo "${WORK}/store"
elif [[ ${asked} == path:*/monados#benchmark-boot && ${BUILDS} == yes ]]; then
  tree=${asked#path:}
  what=$(<"${tree%#*}/what")
  echo "build ${what}" >>"${WORK}/asked"
  echo "/built/${what}"
else
  exit 1
fi
"""
SYNC = """\
#!/usr/bin/env bash
[[ $* == "--file-system -- ${WORK}/"* && -d ${3} ]] || exit 4
echo sync >>"${WORK}/asked"
"""


def program(name: str) -> str:
    found = shutil.which(name)
    if found is None:
        message = f"{name} not found in PATH"
        raise FileNotFoundError(message)
    return found


class Pairs(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.write("store/bin/nix", NIX)
        self.write("store/bin/sync", SYNC)
        (self.work / "store/bin/jq").symlink_to(program("jq"))
        (self.work / "tmp").mkdir()
        for name in ("frame.bash", "pinned.bash", "compare/run"):
            text = (SCRIPTS / name).read_text(encoding="utf-8")
            self.write(f"repo/monados/scripts/{name}", text)
        self.write("repo/monados/scripts/measure", MEASURE)
        self.write("repo/monados/flake.lock", "{}")
        self.write("repo/monados/benchmarks/results/boot.jsonl", "")
        self.git("init", "--quiet")

    def write(self, name: str, text: str) -> None:
        file = self.work / name
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text, encoding="utf-8")
        file.chmod(0o755)

    def environment(self, builds: str = "yes") -> dict[str, str]:
        return os.environ | {
            "BUILDS": builds,
            "GIT_AUTHOR_EMAIL": "a@a.example",
            "GIT_AUTHOR_NAME": "a",
            "GIT_COMMITTER_EMAIL": "a@a.example",
            "GIT_COMMITTER_NAME": "a",
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": f"{self.work}/store/bin:{os.environ['PATH']}",
            "TMPDIR": str(self.work / "tmp"),
            "WORK": str(self.work),
        }

    def git(self, *arguments: str) -> str:
        return subprocess.run(
            [program("git"), "-C", self.work / "repo", *arguments],
            check=True,
            env=self.environment(),
            stdout=subprocess.PIPE,
            text=True,
        ).stdout.strip()

    def commit(self, what: str) -> str:
        self.write("repo/monados/what", what)
        self.git("add", ".")
        self.git("commit", "--quiet", "--message", what)
        return self.git("rev-parse", "HEAD")

    def run_it(self, *arguments: str, builds: str = "yes") -> tuple[int, str]:
        (self.work / "asked").write_text("", encoding="utf-8")
        done = subprocess.run(
            [self.work / "repo/monados/scripts/compare/run", *arguments],
            capture_output=True,
            check=False,
            env=self.environment(builds),
            text=True,
        )
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        return done.returncode, done.stdout + done.stderr

    def asked(self) -> list[str]:
        return (self.work / "asked").read_text(encoding="utf-8").splitlines()

    def kept(self, number: str) -> dict[str, str]:
        return {
            file.name: file.read_text(encoding="utf-8").strip()
            for file in (self.work / number).iterdir()
        }

    def test_both_are_built_then_run_and_the_first_turns(self) -> None:
        old, new = self.commit("old"), self.commit("new")
        for number, order in (("1", ["old", "new"]), ("2", ["new", "old"])):
            with self.subTest(number):
                status, said = self.run_it(
                    "boot", old[:7], new, number, str(self.work / number)
                )
                self.assertEqual(status, 0, said)
                self.assertEqual(
                    self.asked(),
                    [
                        *(f"build {it}" for it in order),
                        "sync",
                        *(f"run {it}" for it in order),
                    ],
                )
                kept = self.kept(number)
                self.assertEqual(
                    json.loads(kept.pop("pair.json")),
                    {
                        "number": int(number),
                        "first": "base" if order[0] == "old" else "head",
                        "kernel": platform.release(),
                        "builds": {"base": "/built/old", "head": "/built/new"},
                    },
                )
                self.assertEqual(
                    kept,
                    {
                        "base.json": "old",
                        "base.log": "log of old\nfault of old",
                        "head.json": "new",
                        "head.log": "log of new\nfault of new",
                    },
                )

    def test_the_same_commit_twice_runs_twice(self) -> None:
        same = self.commit("same")
        status, said = self.run_it(
            "boot", same, same, "1", str(self.work / "1")
        )
        self.assertEqual(status, 0, said)
        self.assertEqual(self.asked()[3:], ["run same", "run same"])

    def test_a_run_out_of_a_limit_is_measured_all_the_same(self) -> None:
        red, new = self.commit("red"), self.commit("new")
        status, said = self.run_it("boot", red, new, "1", str(self.work / "1"))
        self.assertEqual(status, 0, said)
        self.assertEqual(self.kept("1")["base.json.red"], "red")
        self.assertEqual(self.kept("1")["head.json"], "new")

    def test_a_run_that_measured_nothing_is_red_and_the_other_stays(
        self,
    ) -> None:
        old = self.commit("old")
        for number, what in (("1", "lost"), ("3", "empty")):
            with self.subTest(what):
                new = self.commit(what)
                status, said = self.run_it(
                    "boot", old, new, number, str(self.work / number)
                )
                self.assertEqual(status, 1)
                self.assertIn(f"head, {new}, measured nothing", said)
                self.assertEqual(self.kept(number)["base.json"], "old")
                self.assertIn(f"log of {what}", self.kept(number)["head.log"])

    def test_a_benchmark_that_does_not_build_stops_before_any_run(
        self,
    ) -> None:
        old = self.commit("old")
        status, said = self.run_it(
            "boot", old, old, "1", str(self.work / "1"), builds="no"
        )
        self.assertEqual(status, 70)
        self.assertIn("nix cannot build the boot benchmark of BASE", said)
        self.assertEqual(self.asked(), [])

    def test_a_folder_that_is_there_is_not_written(self) -> None:
        old = self.commit("old")
        (self.work / "1").mkdir()
        status, _ = self.run_it("boot", old, old, "1", str(self.work / "1"))
        self.assertEqual(status, 73)
        self.assertEqual(self.kept("1"), {})

    def test_the_list_numbers_the_pairs_and_runs_nothing(self) -> None:
        old = self.commit("old")
        for pairs, line in (
            ("1", "pairs=[1]"),
            ("12", "pairs=[1,2,3,4,5,6,7,8,9,10,11,12]"),
        ):
            with self.subTest(pairs):
                status, said = self.run_it("--list", "boot", old, old, pairs)
                self.assertEqual((status, said), (0, f"{line}\n"))
                self.assertEqual(self.asked(), [])

    def test_the_list_refuses_what_no_pair_could_run(self) -> None:
        old = self.commit("old")
        for status, words, said in (
            (64, ("boot", old, old), "4 arguments"),
            (64, ("boot;id", old, old, "6"), "BENCHMARK is not"),
            (64, ("boot", "HEAD", old, "6"), "BASE is not the hash"),
            (64, ("boot", old, "-abcdef1", "6"), "unknown option"),
            (64, ("boot", old, "", "6"), "HEAD is not the hash"),
            (64, ("boot", old, old[:6], "6"), "HEAD is not the hash"),
            (64, ("boot", old, old, "0"), "from 1 to 12"),
            (64, ("boot", old, old, "13"), "from 1 to 12"),
            (64, ("boot", old, old, "1.5"), "from 1 to 12"),
            (66, ("boot", "0" * 40, old, "6"), "BASE is no commit"),
            (66, ("cloud", old, old, "6"), "has no history of cloud"),
        ):
            with self.subTest(words):
                found, told = self.run_it("--list", *words)
                self.assertEqual(found, status)
                self.assertIn(said, told)


if __name__ == "__main__":
    unittest.main()

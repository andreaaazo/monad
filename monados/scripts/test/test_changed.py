# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

MODULE = Path(__file__).resolve().parents[2]
HOSTS = (
    '{"r2d2": "2"}',
    '{"r2d2": "1"}',
    '{"r2d2": "1"}',
    '{"r2d2": "2"}',
    '{"r2d2": "2", "vader": "1"}',
)
SLICES = (
    "",
    '{"boot": "1", "disks": "1"}',
    '{"boot": "2", "disks": "1"}',
    '{"boot": "2", "disks": "2", "home": "1"}',
    '{"boot": "2", "disks": "2", "home": "1"}',
)
FILES = (
    "flake.lock",
    "scripts/frame.bash",
    "scripts/pinned.bash",
    "scripts/test/changed",
    "tests/changed.nix",
)
NIX = """#!/usr/bin/env bash
if [[ $* == *" --inputs-from path:${WORK}/repo/monados nixpkgs#nix^out" ]]; then
  echo "${WORK}/pinned"
  exit
fi
[[ ${0} == "${WORK}/pinned/bin/nix" ]] || exit 1
for word; do
  if [[ ${word} =~ ^path:(/.*)#test-(host|slice)\\.entries$ ]]; then
    found=$(<"${BASH_REMATCH[1]}/${BASH_REMATCH[2]}.json")
  fi
done
[[ -n ${found} && ${GC_INITIAL_HEAP_SIZE} == 4G ]] || exit 1
[[ " $* " == *' --read-only '* ]] || exit 1
[[ ${found} != *silent* ]] || exit 0
[[ ${found} != *killed* ]] || kill -KILL $$
echo + >>"${WORK}/log"
for ((tries = 0; tries < WAITS; tries++)); do
  [[ $(grep --count + "${WORK}/log") -lt 3 ]] || break
  sleep 0.1
done
((tries < WAITS || WAITS == 0)) || exit 1
((WAITS == 0)) || sleep 0.2
"${0}-instantiate" --eval --strict --json --argstr found "${found}" \\
  --expr "{ found }: (${*: -1}) (builtins.mapAttrs (_: drvPath: {
    drvPath = if drvPath == \\"broken\\" then throw drvPath else drvPath;
  }) (builtins.fromJSON found))"
status=$?
echo - >>"${WORK}/log"
exit "${status}"
"""
MANY = {f"slice-{place:02}": "1" for place in range(12)}


class ChangedTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.module = self.work / "repo/monados"
        for name in FILES:
            file = self.module / name
            file.parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(MODULE / name, file)
        for name in ("bin/nix", "pinned/bin/nix"):
            self.program(name, NIX)
        (self.work / "pinned/bin/nix-instantiate").symlink_to(
            str(shutil.which("nix-instantiate"))
        )
        self.program("bin/nix-instantiate", "#!/usr/bin/env bash\nexit 1\n")
        (self.work / "tmp").mkdir()
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_AUTHOR_EMAIL": "a@b",
            "GIT_AUTHOR_NAME": "a",
            "GIT_COMMITTER_EMAIL": "a@b",
            "GIT_COMMITTER_NAME": "a",
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": f"{self.work}/bin:{os.environ['PATH']}",
            "TMPDIR": str(self.work / "tmp"),
            "WAITS": "0",
            "WORK": str(self.work),
            "XDG_CONFIG_HOME": "/dev/null",
        }
        self.git("init", "--quiet")
        self.git("commit", "--allow-empty", "--quiet", "--message", "nothing")
        for hosts, slices in zip(HOSTS, SLICES, strict=True):
            self.write(hosts, slices)
            self.git("add", ".")
            self.git("commit", "--quiet", "--message", "entries")

    def program(self, name: str, text: str) -> None:
        program = self.work / name
        program.parent.mkdir(exist_ok=True, parents=True)
        program.write_text(text)
        program.chmod(0o755)

    def write(self, hosts: str, slices: str) -> None:
        (self.module / "host.json").write_text(hosts)
        (self.module / "slice.json").write_text(slices)

    def git(self, *arguments: str) -> None:
        subprocess.run(
            [str(shutil.which("git")), "-C", self.work / "repo", *arguments],
            check=True,
            env=self.environment,
        )

    def commit_slices(self, slices: dict[str, str]) -> None:
        self.write(HOSTS[-1], json.dumps(slices))
        self.git("commit", "--all", "--quiet", "--message", "slices")

    def run_on(self, *arguments: str) -> subprocess.CompletedProcess[str]:
        ended = subprocess.run(
            [self.module / "scripts/test/changed", *arguments],
            capture_output=True,
            check=False,
            env=self.environment,
            text=True,
            timeout=60,
        )
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        return ended

    def ends(self, status: int, *arguments: str) -> str:
        ended = self.run_on(*arguments)
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout

    def changed(self, *arguments: str) -> dict[str, dict[str, bool]]:
        printed = self.ends(0, *arguments).split()
        lines = (line.partition("=") for line in printed)
        return {
            name: {one[name[:-1]]: one["changed"] for one in json.loads(found)}
            for name, _, found in lines
        }

    def test_it_compares_the_commit_it_is_given(self) -> None:
        hosts = {"r2d2": False, "vader": False}
        slices = {"boot": False, "disks": False, "home": False}
        self.assertEqual(
            self.changed("HEAD"), {"hosts": hosts, "slices": slices}
        )
        self.assertEqual(
            self.changed("HEAD^"),
            {"hosts": hosts | {"vader": True}, "slices": slices},
        )
        self.assertEqual(
            self.changed("HEAD~2"),
            {
                "hosts": {"r2d2": True, "vader": True},
                "slices": slices | {"disks": True, "home": True},
            },
        )

    def test_what_is_not_known_to_pass_is_changed(self) -> None:
        hosts = {"r2d2": False, "vader": False}
        slices = {"boot": False, "disks": False, "home": False}
        same = {"hosts": hosts, "slices": slices}
        self.assertEqual(self.changed("HEAD", "null"), same)
        self.assertNotIn("not known to pass", self.run_on("HEAD").stderr)
        green = {"host": ["r2d2", "vader"], "slice": ["boot", "disks", "home"]}
        self.assertEqual(self.changed("HEAD", json.dumps(green)), same)
        green = {"host": ["disks", "vader"], "slice": ["boot", "home", "r2d2"]}
        self.assertEqual(
            self.changed("HEAD", json.dumps(green)),
            {
                "hosts": hosts | {"r2d2": True},
                "slices": slices | {"disks": True},
            },
        )
        green["host"] = []
        said = self.run_on("HEAD^", json.dumps(green)).stderr
        for test in ("host r2d2", "slice disks"):
            self.assertRegex(
                said,
                f"(?m)^changed: {test} is as at commit [0-9a-f]{{40}}, but not"
                " known to pass there: it counts as changed$",
            )
        self.assertNotIn("vader", said)

    def test_a_green_that_says_nothing_is_no_answer(self) -> None:
        self.assertEqual(self.ends(64, "HEAD", ""), "")
        self.assertIn("GREEN is empty", self.run_on("HEAD", "").stderr)
        self.assertEqual(self.ends(64, "HEAD", "null", "more"), "")
        for green in ("{", "{}", '{"host":["vader"]}'):
            self.assertEqual(self.ends(70, "HEAD", green), "")

    def test_it_reads_what_is_not_committed(self) -> None:
        self.write('{"r2d2": "3"}', '{"boot": "2"}')
        self.assertEqual(
            self.changed("HEAD"),
            {"hosts": {"r2d2": True}, "slices": {"boot": False}},
        )

    def test_with_nothing_to_compare_every_one_is_changed(self) -> None:
        hosts = {"r2d2": True, "vader": True}
        slices = {"boot": True, "disks": True, "home": True}
        self.assertEqual(self.changed(""), {"hosts": hosts, "slices": slices})
        self.assertEqual(
            self.changed("HEAD~4"),
            {"hosts": hosts | {"r2d2": False}, "slices": slices},
        )
        self.assertEqual(
            self.changed("HEAD~5"), {"hosts": hosts, "slices": slices}
        )
        self.assertIn(
            "test-slice does not evaluate at commit HEAD~4",
            self.run_on("HEAD~4").stderr,
        )
        self.assertIn("git cannot read monados", self.run_on("HEAD~5").stderr)
        cut = f'#!/usr/bin/env bash\n"{shutil.which("tar")}" "$@"\nexit 2\n'
        self.program("bin/tar", cut)
        self.assertEqual(
            self.changed("HEAD"), {"hosts": hosts, "slices": slices}
        )

    def test_what_does_not_evaluate_now_is_no_answer(self) -> None:
        self.assertEqual(self.ends(64, "gone"), "")
        clone = f"in the clone of: {self.work}/repo\n"
        self.assertIn(clone, self.run_on("gone").stderr)
        self.write("", SLICES[-1])
        self.assertEqual(self.ends(70, "HEAD"), "")
        self.write(HOSTS[-1], "")
        self.assertEqual(self.ends(70, "HEAD"), "")
        self.write(HOSTS[-1], '{"boot": "silent"}')
        self.assertEqual(self.ends(70, "HEAD"), "")

    def test_every_slice_of_every_group_is_compared(self) -> None:
        self.commit_slices(MANY)
        other = {"slice-00": "2", "slice-07": "2", "slice-11": "2"}
        self.write(HOSTS[-1], json.dumps(MANY | other | {"slice-12": "1"}))
        self.assertEqual(
            self.changed("HEAD")["slices"],
            {name: name in other for name in MANY} | {"slice-12": True},
        )

    def test_a_commit_that_evaluates_in_part_is_no_comparison(self) -> None:
        self.commit_slices(MANY | {"slice-03": "broken"})
        self.write(HOSTS[-1], json.dumps(MANY))
        self.assertEqual(
            self.changed("HEAD"),
            {
                "hosts": {"r2d2": False, "vader": False},
                "slices": dict.fromkeys(MANY, True),
            },
        )
        self.assertIn(
            "test-slice does not evaluate at commit HEAD, so each slice counts"
            " as changed: nix ended with status 1\n",
            self.run_on("HEAD").stderr,
        )

    def test_a_group_that_does_not_evaluate_now_is_no_answer(self) -> None:
        self.commit_slices(MANY)
        self.write(HOSTS[-1], json.dumps(MANY | {"slice-11": "broken"}))
        self.assertEqual(self.ends(70, "HEAD"), "")
        said = self.run_on("HEAD").stderr
        self.assertIn(
            f"test-slice does not evaluate in {self.module}: nix ended with"
            " status 1\n",
            said,
        )
        self.assertNotIn("command exited", said)

    def test_an_evaluation_killed_is_said(self) -> None:
        self.commit_slices({"boot": "killed"})
        killed = "nix ended with status 137, killed: the memory ran out\n"
        for boot in ("1", "killed"):
            self.write(HOSTS[-1], json.dumps({"boot": boot}))
            ended = self.run_on("HEAD")
            self.assertIn(killed, ended.stderr)
            self.assertEqual(ended.returncode, 0 if boot == "1" else 70)

    def test_three_evaluations_run_at_once(self) -> None:
        self.commit_slices(MANY)
        self.environment["WAITS"] = "200"
        self.ends(0, "HEAD")
        most = running = 0
        for line in (self.work / "log").read_text().split():
            running += 1 if line == "+" else -1
            most = max(most, running)
        self.assertEqual((most, running), (3, 0))

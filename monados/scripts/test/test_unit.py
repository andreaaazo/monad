# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import itertools
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

UNIT = Path(__file__).resolve().parent / "unit"
SHARED = ("frame.bash", "pinned.bash")
SUITES = (
    "monados/benchmarks/test_trial.py",
    "monados/modules/one/benchmark/test_trial.py",
    "scripts/ci/test_second.py",
    "scripts/ci/test_trial.py",
    "tools/checks/scripts/go/test_trial.py",
)
LEFT_OUT = (
    "papers/source/test_trial.py",
    "tools/checks/scripts/test_trial.py",
    "tools/checks/scripts/toml/test_trial.py",
    "tools/maps/scripts/test_trial.py",
)
BUILDS = (
    "test-monad-disks",
    "test-installer",
    "cloud",
    "test-users-password",
    "test-disks-cards",
)
TOOLS = (
    "bashInteractive^out",
    "coreutils^out",
    "curl^bin",
    "diffutils^out",
    "gawk^out",
    "gitMinimal^out",
    "gnugrep^out",
    "gnused^out",
    "gnutar^out",
    "jq^bin",
    "util-linux^bin",
)
STARTED = ("bash", "cat", "env", "grep", "mktemp", "sleep", "timeout", "touch")
AT_ONCE = 4
BUILDS_OF_NIX = "".join(
    f'{{ name = "{name}"; fault = "its fault: whole"; }} ' for name in BUILDS
)
TESTS_OF_NIX = """{
  audio = {
    test01 = 1;
    test02 = 2;
    test03 = 3;
    test04 = 4;
    test05 = 5;
    test06 = throw "red, and listed";
  };
  boot = {
    test07 = 7;
    test08 = 8;
    test09 = 9;
    test10 = 10;
    test11 = 11;
  };
}"""
NIX = {
    "nix-unit/1": [
        *(f"audio.test{number:02}" for number in range(1, 7)),
        *(f"boot.test{number:02}" for number in range(7, 11)),
    ],
    "nix-unit/2": ["boot.test11"],
}
PARTS = {*SUITES, *BUILDS, *NIX}
AGAIN = ["nix-unit/1"] * len(NIX["nix-unit/1"])
RUNNER = 16
FLAGS = "--extra-experimental-features nix-command flakes --flake-registry "
INPUTS = f"nix {FLAGS} flake prefetch-inputs --no-update-lock-file"
LIST = f"nix {FLAGS} eval --raw --no-update-lock-file"
BUILD = f"nix {FLAGS} build --no-link --no-update-lock-file --print-build-logs"
PROGRAM = """#!/usr/bin/env bash
set -o pipefail
part=${{0##*/}}
if [[ ${{part}} == nix ]]; then
  part=${{!#}}
  if [[ $* == *' --inputs-from path:{work}/repo/monados nixpkgs#'* ]]; then
    echo "{work}/${{part}}"
    exit
  fi
  [[ ${{0}} == '{work}/nixpkgs#nix^out/bin/nix' ]] || exit 3
  part=${{part##*#}}
  [[ $* != *' flake prefetch-inputs '* ]] || part=inputs
elif [[ $* == *' --attr '* ]]; then
  part=nix-unit/${{!#}}
  if [[ ${{part}} == *.test* ]]; then
    part=nix-unit/$(((10#${{part##*.test}} + 9) / 10))
  fi
else
  part=nix-unit/1
fi
if [[ $* == *' eval '* ]]; then
  echo "${{0##*/}} ${{*:1:$#-1}}" >>'{work}/asked'
  [[ $* == *'#lib.builds '* ]] || BUILDS_OF_NIX=${{TESTS_OF_NIX}}
  nix-instantiate --eval --strict --json \\
    --expr "(${{!#}}) (${{BUILDS_OF_NIX}})" | jq --join-output .
  exit
fi
echo "${{0##*/}} $*" >>'{work}/asked'
if [[ ${{part}} == nix-unit* ]]; then
  echo "${{GC_MAXIMUM_HEAP_SIZE}}" >>'{work}/heaps'
fi
echo "${{part}}" >>'{work}/ran'
[[ ${{part}} == inputs ]] || source '{work}/during'
[[ " ${{RED}} " != *" ${{part}} "* ]]
"""
SUITE = """import json
import os
import shutil
import subprocess
import unittest


class Trial(unittest.TestCase):
    def test_trial(self) -> None:
        with open({ran!r}, "a") as ran:
            print({name!r}, file=ran)
        found = {{
            name: os.environ[name] for name in ("MACHINE_CURL", "PATH")
        }} | {{
            name: os.path.realpath(str(shutil.which(name)))
            for name in ("mise", "nix", "nix-instantiate")
        }}
        with open({found!r}, "w") as file:
            json.dump(found, file)
        environment = os.environ | {{"part": {name!r}}}
        subprocess.run(["bash", {during!r}], check=True, env=environment)
        self.assertNotIn({name!r}, os.environ["RED"].split())
        self.assertEqual(os.environ["HTTPS_PROXY"], "http://127.0.0.1:9")
        self.assertEqual(os.environ["NO_PROXY"], "")
"""


class Trial(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.repo = self.work / "repo"
        self.unit = self.write("monados/scripts/test/unit", UNIT.read_text())
        for name in SHARED:
            text = (UNIT.parents[1] / name).read_text()
            self.write(f"monados/scripts/{name}", text)
        self.write("monados/flake.lock", "{}")
        (self.work / "during").touch()
        (self.work / "tmp").mkdir()
        for name in (*SUITES, *LEFT_OUT):
            self.suite(name)
        for name in ("monados/papers", "papers"):
            self.write(f"{name}/.gitattributes", "* -check\n")
        attributes = self.work / "git/attributes"
        attributes.parent.mkdir()
        attributes.write_text("* -check\n")
        nix = PROGRAM.format(work=self.work)
        python = f"#!/usr/bin/env bash\nexec '{sys.executable}' \"$@\"\n"
        other = "#!/usr/bin/env bash\nexit 3\n"
        for name, text in (
            ("bin/nix", nix),
            ("bin/curl", other),
            ("bin/mise", other),
            ("bin/nix-unit", other),
            ("bin/python3", other),
            ("nixpkgs#nix^out/bin/nix", nix),
            ("nixpkgs#nix^out/bin/nix-instantiate", other),
            ("nixpkgs#nix-unit/bin/nix-unit", nix),
            ("nixpkgs#python3^out/bin/python3", python),
        ):
            program = self.work / name
            program.parent.mkdir(exist_ok=True, parents=True)
            program.write_text(text)
            program.chmod(0o755)
        tools = self.work / "nixpkgs#coreutils^out/bin"
        tools.mkdir(parents=True)
        for name in STARTED:
            (tools / name).symlink_to(str(shutil.which(name)))
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "BUILDS_OF_NIX": f"[ {BUILDS_OF_NIX}]",
            "TESTS_OF_NIX": TESTS_OF_NIX,
            "PATH": f"{self.work}/bin:{os.environ['PATH']}",
            "RED": "",
            "TMPDIR": str(self.work / "tmp"),
            "XDG_CONFIG_HOME": str(self.work),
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
        files = {
            file: str(self.work / file) for file in ("during", "found", "ran")
        }
        self.write(name, SUITE.format(name=name, **files))

    def git(self, *arguments: str) -> None:
        git = shutil.which("git")
        self.assertIsNotNone(git)
        subprocess.run(
            [str(git), "-C", self.repo, *arguments],
            check=True,
            env=self.environment,
        )

    def within(self, seconds: int, happens: Callable[[], bool]) -> None:
        late = time.monotonic() + seconds
        while not happens():
            self.assertLess(time.monotonic(), late)
            time.sleep(0.05)

    def ends(self, status: int, red: set[str], *share: str) -> list[str]:
        ended = subprocess.run(
            [self.unit, *share],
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
        self.told = ended.stdout
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
        first, *parts = (self.work / "ran").read_text().split()
        self.assertEqual(first, "inputs")
        return sorted(parts)


class Unit(Trial):
    def test_every_part_runs_once(self) -> None:
        self.assertEqual(self.ends(0, set()), sorted(PARTS))
        flake = f"git+file://{self.repo}?dir=monados&exportIgnore=1&shallow=1"
        tests = f"{flake}#lib.tests"
        self.assertEqual(
            sorted((self.work / "asked").read_text().splitlines()),
            sorted(
                [
                    f"{INPUTS} {flake}",
                    f"{LIST} {flake}#lib.builds --apply",
                    f"{LIST} {tests} --apply",
                    *(f"{BUILD} {flake}#{build}" for build in BUILDS),
                    *(
                        f"nix-unit {FLAGS} --flake {tests} --attr "
                        + " --attr ".join(piece)
                        for piece in NIX.values()
                    ),
                ]
            ),
        )

    def test_a_test_finds_the_pinned_tools_and_no_other_program(self) -> None:
        self.ends(0, set(), "python")
        found = json.loads((self.work / "found").read_text())
        links, *folders = found.pop("PATH").split(":")
        self.assertEqual(Path(links).name, "machine")
        self.assertEqual(Path(links).parents[1], self.work / "tmp")
        self.assertEqual(
            folders, [f"{self.work}/nixpkgs#{tool}/bin" for tool in TOOLS]
        )
        self.assertEqual(
            found,
            {
                "MACHINE_CURL": f"{self.work}/bin/curl",
                "mise": f"{self.work}/bin/mise",
                "nix": f"{self.work}/bin/nix",
                "nix-instantiate": (
                    f"{self.work}/nixpkgs#nix^out/bin/nix-instantiate"
                ),
            },
        )

    def test_the_four_shares_are_every_part_and_have_none_in_common(
        self,
    ) -> None:
        for share, parts, asks in (
            ("builds", BUILDS[1:], ["#lib.builds"]),
            ("longest", BUILDS[:1], ["#lib.builds"]),
            ("nix", [*NIX], ["#lib.tests"]),
            ("python", SUITES, []),
        ):
            with self.subTest(share):
                self.assertEqual(self.ends(0, set(), share), sorted(parts))
                asked = (self.work / "asked").read_text()
                self.assertEqual(re.findall(r" eval .*(#\S+)", asked), asks)
                for file in ("asked", "ran"):
                    (self.work / file).unlink()

    def test_a_share_that_is_not_one_is_refused(self) -> None:
        for shares in (["programs"], ["nix", "python"], ["nix", "nix"]):
            with self.subTest(shares):
                ended = subprocess.run(
                    [self.unit, *shares],
                    capture_output=True,
                    check=False,
                    env=self.environment,
                    text=True,
                )
                self.assertEqual(ended.returncode, 64)
                self.assertIn(
                    f"unexpected argument: {shares[-1]}", ended.stderr
                )
                self.assertFalse((self.work / "ran").exists())

    def test_nix_tests_that_do_not_list_run_whole(self) -> None:
        self.environment["TESTS_OF_NIX"] = 'throw "broken"'
        self.assertEqual(
            self.ends(1, {"nix-unit/1"}),
            sorted(PARTS - {*NIX} | {"nix-unit/1"}),
        )
        asked = (self.work / "asked").read_text().splitlines()
        whole = f"git+file://{self.repo}?dir=monados&exportIgnore=1&shallow=1#lib.tests"
        self.assertIn(f"nix-unit {FLAGS} --flake {whole}", asked)

    def test_a_file_of_nix_tests_that_is_broken_stops_no_other(self) -> None:
        self.environment["TESTS_OF_NIX"] = (
            '{ "1" = throw "broken"; "2" = { }; "3".test01 = 1; }'
        )
        groups = {"nix-unit/1", "nix-unit/2", "nix-unit/3"}
        self.assertEqual(
            self.ends(1, {"nix-unit/1"}), sorted(PARTS - {*NIX} | groups)
        )
        self.assertIn("std::bad_alloc", self.said)

    def test_the_nix_tests_that_run_at_once_fit_in_a_runner(self) -> None:
        self.ends(0, set())
        heaps = (self.work / "heaps").read_text().split()
        self.assertEqual(len(heaps), len(NIX))
        for heap in heaps:
            self.assertRegex(heap, r"^\d+G$")
            self.assertLess(AT_ONCE * int(heap[:-1]), RUNNER)

    def test_a_part_that_is_killed_is_red(self) -> None:
        (self.work / "during").write_text(
            "[[ $part != test-installer ]] || kill -KILL $PPID\n"
        )
        self.assertEqual(self.ends(1, {"test-installer"}), sorted(PARTS))

    def test_four_parts_run_at_once_even_when_four_end_together(self) -> None:
        at, go = self.work / "at", self.work / "go"
        at.touch()
        (self.work / "during").write_text(
            f"""echo 1 >>'{at}'
[[ ! -e '{go}' ]] || sleep 0.5
until [[ -e '{go}' ]]; do sleep 0.05; done
echo -1 >>'{at}'
"""
        )
        running = subprocess.Popen(
            [self.unit],
            env=self.environment,
            stderr=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL,
        )
        self.addCleanup(running.wait, 20)
        self.addCleanup(running.terminate)
        self.addCleanup(running.send_signal, signal.SIGCONT)
        self.within(20, lambda: len(at.read_text().split()) == AT_ONCE)
        running.send_signal(signal.SIGSTOP)
        go.touch()
        time.sleep(1)
        running.send_signal(signal.SIGCONT)
        self.assertEqual(running.wait(timeout=30), 0)
        steps = map(int, at.read_text().split())
        self.assertEqual(max(itertools.accumulate(steps)), AT_ONCE)

    def test_the_longest_builds_start_first_the_nix_tests_last(self) -> None:
        names = " ".join(f"test{number:02} = 1;" for number in range(1, 41))
        self.environment["TESTS_OF_NIX"] = f"{{ audio = {{ {names} }}; }}"
        order = self.work / "order"
        order.touch()
        after = "".join(
            f"  {part}) after={before} ;;\n"
            for before, part in itertools.pairwise(BUILDS)
        )
        (self.work / "during").write_text(
            f"""after=
case $part in
{after}  nix-unit/*) after={max(SUITES)} ;;
  */*) after={BUILDS[-1]} ;;
esac
if [[ -n $after ]]; then
  timeout 20 bash -c "until grep -qx '$after' '{order}'; do
    sleep 0.05
  done" || exit 1
fi
echo "$part" >>'{order}'
"""
        )
        self.ends(0, set())

    def test_each_part_is_told_as_it_ends(self) -> None:
        said = self.work / "said"
        (self.work / "during").write_text(
            f"""[[ $part == nix-unit/1 ]] || return 0 2>/dev/null || exit 0
for told in 'unit: test-users-password, ' 'unit: test-installer failed'; do
  timeout 20 bash -c "until grep -q '$told' '{said}'; do sleep 0.1; done" \\
    || exit 1
done
"""
        )
        with said.open("w") as file:
            ended = subprocess.run(
                [self.unit],
                check=False,
                env=self.environment | {"RED": "test-installer"},
                stderr=file,
                stdout=file,
            )
        self.assertEqual(ended.returncode, 1)
        named = re.findall(r"unit: error: (\S+): ", said.read_text())
        self.assertEqual(named, ["test-installer"])

    def test_each_log_is_whole_and_the_first_red_is_the_last(self) -> None:
        (self.work / "during").write_text(
            f"""cat
for line in 1 2 3; do
  echo "$part says $line" >&"$((line % 2 + 1))"
  sleep 0.05
done
while [[ $part == nix-unit/2 && ! -e '{self.work}/first' ]]; do
  sleep 0.1
done
[[ $part != nix-unit/2 ]] || sleep 0.5
[[ $part != test-installer ]] || touch '{self.work}/first'
"""
        )
        ended = subprocess.run(
            [self.unit],
            check=False,
            env=self.environment | {"RED": "test-installer nix-unit/2"},
            input="typed says nothing",
            stderr=subprocess.STDOUT,
            stdout=subprocess.PIPE,
            text=True,
        )
        lines = ended.stdout.splitlines()
        said = [line for line in lines if " says " in line]
        whole = [
            f"{part} says {line}"
            for part, _ in itertools.groupby(said, lambda one: one.split()[0])
            for line in (1, 2, 3)
        ]
        self.assertEqual(said, whole)
        self.assertEqual(len(said), 3 * len(PARTS))
        self.assertEqual(said[-4], "nix-unit/2 says 3")
        self.assertEqual(said[-1], "test-installer says 3")
        titles = re.findall(
            r"^unit: (\S+), \d+ s\n\1 says 1$", ended.stdout, re.MULTILINE
        )
        self.assertEqual(sorted(titles), sorted(PARTS))
        last = [line.split(": ")[2] for line in lines[-2:]]
        self.assertEqual(last, ["nix-unit/2", "test-installer"])

    def test_what_stops_it_stops_every_part(self) -> None:
        pids, told = self.work / "pids", self.work / "told"
        immune = "$([[ $part == nix-unit/2 ]] || echo --ignore-signal=TERM)"
        names = " ".join(f"test{number:02} = 1;" for number in range(1, 41))
        self.environment["TESTS_OF_NIX"] = f"{{ audio = {{ {names} }}; }}"
        for stop, status, child, share in (
            (signal.SIGHUP, 129, "sleep 60", ()),
            (signal.SIGINT, 130, f"env {immune} sleep 20", ()),
            (signal.SIGTERM, 143, "sleep 60", ()),
            (signal.SIGTERM, 143, "sleep 60", ("nix",)),
        ):
            with self.subTest(stop.name, share=share):
                pids.write_text("")
                told.write_text("")
                (self.work / "during").write_text(
                    f"""mktemp
trap 'sleep 0.5; echo $$ >>{told}; exit' TERM
{child} &
echo $$ $! >>'{pids}'
wait
"""
                )
                running = subprocess.Popen(
                    ["/usr/bin/env", "--default-signal", self.unit, *share],
                    env=self.environment,
                    stderr=subprocess.DEVNULL,
                    stdout=subprocess.DEVNULL,
                )
                self.addCleanup(running.wait, 20)
                self.addCleanup(running.terminate)
                self.within(
                    20, lambda: len(pids.read_text().split()) == 2 * AT_ONCE
                )
                began = time.monotonic()
                running.send_signal(stop)
                time.sleep(0.3)
                running.send_signal(stop)
                self.assertEqual(running.wait(timeout=20), status)
                self.assertLess(time.monotonic() - began, 5)
                every = pids.read_text().split()
                self.assertEqual(
                    sorted(told.read_text().split()), sorted(every[::2])
                )
                for pid in every:
                    self.within(
                        2, lambda pid=pid: not Path("/proc", pid).exists()
                    )
                self.assertEqual(list((self.work / "tmp").iterdir()), [])

    def test_what_stops_it_shows_the_reds_and_what_still_ran(self) -> None:
        at = self.work / "at"
        at.touch()
        (self.work / "during").write_text(
            f"""echo "$part speaks"
if [[ $part != test-monad-disks ]]; then
  echo "$part" >>'{at}'
  sleep 20
fi
"""
        )
        running = subprocess.Popen(
            ["/usr/bin/env", "--default-signal", self.unit],
            env=self.environment | {"RED": "test-monad-disks"},
            stderr=subprocess.STDOUT,
            stdout=subprocess.PIPE,
            text=True,
        )
        self.addCleanup(running.wait, 20)
        self.addCleanup(running.terminate)
        self.within(20, lambda: len(at.read_text().split()) == AT_ONCE)
        running.send_signal(signal.SIGTERM)
        said, _ = running.communicate(timeout=20)
        named = re.findall(r"^unit: error: (\S+): (.*)$", said, re.MULTILINE)
        self.assertEqual(
            sorted(named[:-1]),
            sorted(
                (part, "stopped before its end")
                for part in at.read_text().split()
            ),
        )
        self.assertEqual(named[-1][0], "test-monad-disks")
        for part, _ in named:
            self.assertRegex(said, rf"\nunit: {part}, \d+ s\n{part} speaks\n")
        self.assertRegex(
            said, rf"\nunit: {AT_ONCE + 1} parts in \d+ s, the longest: \d+ s "
        )

    def test_a_new_part_runs_with_no_list_to_change(self) -> None:
        new = "monados/modules/new/test_trial.py"
        self.suite(new)
        self.git("add", ".")
        self.assertIn(new, self.ends(0, set()))

    def test_each_red_is_named_and_stops_no_other_part(self) -> None:
        for red in ({part} for part in PARTS):
            with self.subTest(red=red):
                (self.work / "ran").unlink(missing_ok=True)
                again = AGAIN if red == {"nix-unit/1"} else []
                self.assertEqual(self.ends(1, red), sorted([*PARTS, *again]))

    def test_no_part_runs_when_the_inputs_do_not_come(self) -> None:
        self.assertEqual(self.ends(69, {"inputs"}), [])
        self.assertIn("no test ran: the network failed, or", self.said)

    def test_all_reds_are_named(self) -> None:
        self.assertEqual(self.ends(1, PARTS), sorted([*PARTS, *AGAIN]))


class ListOfBuilds(Trial):
    def test_a_red_build_is_told_with_the_fault_its_list_gives(self) -> None:
        self.ends(1, {"test-disks-cards"}, "builds")
        self.assertIn(
            "\nunit: error: test-disks-cards: its fault: whole\n", self.said
        )

    def test_with_no_list_each_share_of_the_builds_is_red(self) -> None:
        self.environment["BUILDS_OF_NIX"] = "[ ]"
        for share in ("builds", "longest"):
            with self.subTest(share):
                self.assertEqual(self.ends(1, {"lib.builds"}, share), [])
                (self.work / "ran").unlink()

    def test_with_no_list_of_builds_it_is_red_and_the_rest_runs(self) -> None:
        for builds in ('throw "broken"', "[ ]"):
            with self.subTest(builds):
                (self.work / "ran").unlink(missing_ok=True)
                self.environment["BUILDS_OF_NIX"] = builds
                self.assertEqual(
                    self.ends(1, {"lib.builds"}), sorted(PARTS - {*BUILDS})
                )

    def test_a_fault_that_is_broken_is_red_and_every_build_runs(self) -> None:
        for fault in ('fault = abort "broken";', "fault = { }.lost;", ""):
            with self.subTest(fault):
                (self.work / "ran").unlink(missing_ok=True)
                self.environment["BUILDS_OF_NIX"] = (
                    f'[ {BUILDS_OF_NIX}{{ name = "test-wrong"; {fault} }} ]'
                )
                self.assertEqual(
                    self.ends(1, {"lib.builds"}),
                    sorted([*PARTS, "test-wrong"]),
                )


class Times(Trial):
    def setUp(self) -> None:
        super().setUp()
        (self.work / "during").write_text(
            """case $part in
  test-installer) sleep 2.2 ;;
  cloud) sleep 1.1 ;;
esac
"""
        )

    def warned(self, budget: int, actions: str) -> list[str]:
        text = UNIT.read_text()
        self.assertIn("\nreadonly BUDGET=600\n", text)
        text = text.replace("BUDGET=600", f"BUDGET={budget}")
        self.write("monados/scripts/test/unit", text)
        self.environment["GITHUB_ACTIONS"] = actions
        self.ends(1, {"test-installer"}, "builds")
        (self.work / "ran").unlink()
        return re.findall(r"^::warning title=.*$", self.told, re.MULTILINE)

    def test_the_longest_parts_are_told_from_the_longest(self) -> None:
        self.assertEqual(self.warned(600, "true"), [])
        self.assertRegex(
            self.told,
            rf"\nunit: {len(BUILDS) - 1} parts in \d+ s, the longest: "
            r"[2-9] s test-installer, [1-8] s cloud, \d s test-\S+\n",
        )

    def test_github_warns_of_a_time_past_the_budget(self) -> None:
        [warning] = self.warned(1, "true")
        self.assertRegex(
            warning,
            r"They took \d+ s, past their budget of 1: .* the longest, "
            r"[2-9] s test-installer, [1-8] s cloud, ",
        )

    def test_a_pc_gets_no_warning(self) -> None:
        self.assertEqual(self.warned(1, ""), [])


class NixTestsAgain(Trial):
    def setUp(self) -> None:
        super().setUp()
        self.environment |= {"ALONE": "none", "ENDS": "fallen"}
        (self.work / "during").write_text(
            """falls() {
  printf '☢️ %s\nstd::bad_alloc\n\n' "$1" >&2
}
if [[ $part == nix-unit/* && $# -gt 8 ]]; then
  printf '✅ audio.test%s\n' 01 02AndMore 03 05
  [[ $ENDS != killed ]] || kill -KILL $$
  falls audio.test02
  falls boot.test07
  printf '✅ boot.test%s\n' 08 09 10
  [[ $ENDS != late ]] || printf '✅ %s\n' "$@"
  exit 1
elif [[ $part == nix-unit/* && ${!#} == *"$ALONE" ]]; then
  if [[ $ENDS == slow ]]; then
    sleep 0.7
    exit
  fi
  if [[ $ENDS == hung ]]; then
    echo $$ >"${BASH_SOURCE[0]%/*}/hung"
    exec sleep 60
  fi
  [[ $ENDS != wrong ]] || printf '❌ %s\n1 is not 2\n' "${!#}" >&2
  [[ $ENDS == wrong ]] || falls "${!#}"
  exit 1
fi
"""
        )

    def ran_alone(self) -> list[str]:
        asked = (self.work / "asked").read_text().splitlines()
        return [
            line.rpartition(" ")[2]
            for line in asked
            if line.startswith("nix-unit ") and line.count(" --attr ") == 1
        ]

    def test_what_did_not_pass_in_a_piece_runs_again_alone(self) -> None:
        fallen = ["audio.test02", "audio.test04", "audio.test06", "boot.test07"]
        killed = [*fallen, "boot.test08", "boot.test09", "boot.test10"]
        for ends, again in (("fallen", fallen), ("killed", killed)):
            with self.subTest(ends):
                self.environment["ENDS"] = ends
                parts = [*NIX, *["nix-unit/1"] * len(again)]
                self.assertEqual(self.ends(0, set(), "nix"), sorted(parts))
                self.assertEqual(
                    sorted(self.ran_alone()), [*again, "boot.test11"]
                )
                status = 137 if ends == "killed" else 1
                why = f"its piece ended with status {status}, and it had not"
                for name in again:
                    told = f"\nunit: {name} runs again alone, within 2G of"
                    self.assertIn(f"{told} memory: {why} passed\n", self.told)
                heaps = (self.work / "heaps").read_text().split()
                self.assertEqual(
                    sorted(heaps), ["2G"] * len(again) + ["3G"] * len(NIX)
                )
                for file in ("asked", "heaps", "ran"):
                    (self.work / file).unlink()

    def test_what_fails_alone_is_red_and_runs_no_more(self) -> None:
        for alone, red in (("02", "nix-unit/1"), ("11", "nix-unit/2")):
            with self.subTest(alone):
                self.environment["ALONE"] = f"test{alone}"
                self.ends(1, {red}, "nix")
                self.assertIn("it needs over 2G of memory", self.said)
                again = [name[-2:] for name in self.ran_alone()]
                self.assertEqual(again.count(alone), 1)
                for file in ("asked", "ran"):
                    (self.work / file).unlink()

    def test_a_wrong_value_is_red_again_with_its_error(self) -> None:
        self.environment |= {"ALONE": "test02", "ENDS": "wrong"}
        self.ends(1, {"nix-unit/1"}, "nix")
        self.assertIn("❌ audio.test02\n1 is not 2\n", self.told)
        self.assertEqual(self.ran_alone().count("audio.test02"), 1)

    def limit(self, seconds: int) -> None:
        text = UNIT.read_text()
        self.assertIn("\nreadonly AGAIN_FOR=300\n", text)
        text = text.replace("AGAIN_FOR=300", f"AGAIN_FOR={seconds}")
        self.write("monados/scripts/test/unit", text)

    def test_what_has_no_time_to_run_again_is_red(self) -> None:
        self.limit(1)
        self.environment |= {"ALONE": "", "ENDS": "slow"}
        self.ends(1, {"nix-unit/1"}, "nix")
        self.assertNotIn("boot.test07", self.ran_alone())
        self.assertIn("\nunit: boot.test07 did not run again: ", self.told)

    def test_what_hangs_alone_is_cut_and_red(self) -> None:
        self.limit(2)
        self.environment |= {"ALONE": "test02", "ENDS": "hung"}
        began = time.monotonic()
        self.ends(1, {"nix-unit/1"}, "nix")
        self.assertLess(time.monotonic() - began, 20)
        self.assertNotIn("audio.test04", self.ran_alone())
        self.assertIn(
            "\nunit: audio.test04 did not run again: the 2 s", self.told
        )

    def test_a_stop_ends_the_one_that_runs_again(self) -> None:
        hung = self.work / "hung"
        running = subprocess.Popen(
            ["/usr/bin/env", "--default-signal", self.unit, "nix"],
            env=self.environment | {"ALONE": "test02", "ENDS": "hung"},
            stderr=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL,
        )
        self.addCleanup(running.wait, 20)
        self.addCleanup(running.terminate)
        self.within(20, lambda: hung.exists() and hung.read_text())
        running.send_signal(signal.SIGTERM)
        self.assertEqual(running.wait(timeout=20), 143)
        pid = hung.read_text().strip()
        self.within(2, lambda: not Path("/proc", pid).exists())

    def test_a_piece_that_fails_with_every_test_passed_is_red(self) -> None:
        self.environment["ENDS"] = "late"
        self.assertEqual(self.ends(1, {"nix-unit/1"}, "nix"), sorted(NIX))

    def test_with_no_names_it_is_red(self) -> None:
        self.environment["TESTS_OF_NIX"] = 'throw "broken"'
        self.environment["ALONE"] = "#lib.tests"
        self.assertEqual(self.ends(1, {"nix-unit/1"}, "nix"), ["nix-unit/1"])


if __name__ == "__main__":
    unittest.main()

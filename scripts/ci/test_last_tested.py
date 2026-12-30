# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import ThreadingUnixStreamServer
from tempfile import TemporaryDirectory
from types import MappingProxyType
from typing import TYPE_CHECKING, NamedTuple, override
from urllib.parse import parse_qsl, urlsplit

if TYPE_CHECKING:
    from collections.abc import Iterable, Mapping
    from collections.abc import Set as AbstractSet

ROOT = Path(__file__).resolve().parents[2]
NAME = "andreaaazo/monad"
API = f"/repos/{NAME}/actions"
SCRIPT = "scripts/ci/last-tested"
CHANGED = "monados/scripts/test/changed"
COMPARED = (
    CHANGED,
    "monados/flake.lock",
    "monados/scripts/frame.bash",
    "monados/scripts/pinned.bash",
    "monados/tests/changed.nix",
)
SUBJECTS = (
    "green",
    "first",
    "red",
    "fallen",
    "cancelled",
    "running",
    "last",
)
ALL = ", so every host and slice is tested."
NONE = f"No commit whose CI ended was found{ALL}"
NOTHING = 'commit=\ngreen={"host":[],"slice":[]}\n'
SILENT = f"GitHub did not list the runs of ci.yml{ALL}"
GREEN = (("VM (hosts) (true, vader)", "success"),)
FALLEN = (
    ("List the hosts and the slices", "failure"),
    ("VM (hosts)", "skipped"),
    ("VM (slices)", "skipped"),
    ("Gate", "failure"),
)
RED = (
    ("Checks", "success"),
    ("VM (hosts) (true, r2d2)", "cancelled"),
    ("VM (hosts) (true, vader)", "success"),
    ("VM (slices) (true, boot)", "success"),
    ("VM (slices) (true, disks)", "failure"),
    ("VM (slices) (false, home)", "success"),
    ("VM (slices) (false, r2d2)", "success"),
    ("VM (slices) (true, ssh)", "skipped"),
    ("VM (slices) (false, vader)", None),
    ("Gate", "failure"),
)
PAGE = 3
LATE = (
    ("VM (slices) (true, boot)", "failure"),
    ("VM (slices) (true, home)", "failure"),
    ("VM (hosts) (true, r2d2)", "failure"),
    ("VM (slices) (false, r2d2)", "cancelled"),
)
NIX = """#!/usr/bin/env bash
if [[ " $* " == *' build '* ]]; then
  echo "${WORK}"
  exit
fi
for word; do
  if [[ ${word} =~ ^path:(/.*)#test-(host|slice)\\.entries$ ]]; then
    found=$(<"${BASH_REMATCH[1]}/${BASH_REMATCH[2]}.json")
  fi
done
exec nix-instantiate --eval --strict --json --argstr found "${found}" \\
  --expr "{ found }: (${*: -1}) (builtins.mapAttrs (_: drvPath: {
    inherit drvPath;
  }) (builtins.fromJSON found))"
"""


class Run(NamedTuple):
    commit: str
    ended: str | None
    jobs: Iterable[tuple[str, str | None]] = GREEN
    branch: str = "main"
    event: str = "push"
    began: int = 0
    over: int = 0


class Push(NamedTuple):
    subject: str
    again: AbstractSet[str]
    changes: Mapping[str, str] = MappingProxyType({})
    red: AbstractSet[str] = frozenset()
    lost: AbstractSet[str] = frozenset()
    ended: str = "success"
    listed: bool = True
    going: bool = False
    after: tuple[str, ...] = ()


BOTH = {"host boot", "slice boot"}
SLICES = {"slice boot", "slice disks", "slice home"}
CHAIN = (
    Push("the first", BOTH | SLICES, dict.fromkeys(BOTH | SLICES, "1")),
    Push("docs after a green", set()),
    Push("boot breaks", {"slice boot"}, {"slice boot": "2"}, {"slice boot"}),
    Push("docs after a red", {"slice boot"}, red={"slice boot"}),
    Push(
        "disks changes while boot is red",
        {"slice boot", "slice disks"},
        {"slice disks": "2"},
        {"slice boot"},
    ),
    Push("boot is repaired", {"slice boot"}, {"slice boot": "3"}),
    Push("docs after the repair", set()),
    Push(
        "home changes, and its run is cancelled",
        {"slice home"},
        {"slice home": "2"},
        ended="cancelled",
    ),
    Push("docs after a cancelled run", {"slice home"}),
    Push(
        "disks changes, and the list falls",
        set(),
        {"slice disks": "3"},
        listed=False,
    ),
    Push("docs after a list that fell", {"slice disks"}),
    Push("docs, and the slices get no job", set(), lost=SLICES),
    Push("docs after half a run", SLICES),
    Push("the host breaks", {"host boot"}, {"host boot": "2"}, {"host boot"}),
    Push("docs after a red host", {"host boot"}),
    Push("a slice is added", {"slice ssh"}, {"slice ssh": "1"}),
    Push("boot goes back", {"slice boot"}, {"slice boot": "1"}),
    Push("docs once boot is back", set()),
    Push(
        "boot changes, and its run goes on",
        {"slice boot"},
        {"slice boot": "4"},
        going=True,
    ),
    Push(
        "docs while boot runs, and boot fails",
        {"slice boot"},
        red={"slice boot"},
        going=True,
    ),
    Push(
        "docs once boot passed",
        set(),
        after=("boot changes, and its run goes on",),
    ),
    Push(
        "docs once boot failed too",
        {"slice boot"},
        after=("docs while boot runs, and boot fails",),
    ),
    Push("docs once boot passed again", set()),
    Push(
        "home breaks, and its run goes on",
        {"slice home"},
        {"slice home": "3"},
        {"slice home"},
        going=True,
    ),
    Push("home is repaired", {"slice home"}, {"slice home": "4"}),
    Push(
        "docs once the old home failed",
        set(),
        after=("home breaks, and its run goes on",),
    ),
    Push(
        "disks changes, and its run goes on",
        {"slice disks"},
        {"slice disks": "4"},
        going=True,
    ),
    Push(
        "docs, cancelled once disks failed",
        {"slice disks"},
        red={"slice disks"},
        ended="cancelled",
    ),
    Push(
        "docs once disks passed",
        {"slice disks"},
        after=("disks changes, and its run goes on",),
    ),
    Push("docs at the end", set()),
)


def moment(second: int) -> str:
    return f"2026-12-30T00:{second // 60:02}:{second % 60:02}Z"


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        url = urlsplit(self.path)
        if url.path.endswith(self.server.silent) and self.server.closing.wait(
            60
        ):
            return
        asked = dict(parse_qsl(url.query))
        page = asked.pop("page", "1")
        found, more = self.server.read(url.path, asked, page)
        self.send_response(500 if url.path.endswith(self.server.down) else 200)
        self.send_header("Content-Type", "application/json")
        if more:
            link = f"https://api.github.com{self.path}&page=2"
            self.send_header("Link", f'<{link}>; rel="next"')
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(ThreadingUnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.closing = threading.Event()
        self.down = self.silent = "none"
        self.runs: list[Run] = []

    def read(
        self, path: str, asked: dict[str, str], page: str
    ) -> tuple[dict[str, object], bool]:
        if path == f"{API}/workflows/ci.yml/runs":
            found = [
                {
                    "conclusion": run.ended,
                    "created_at": moment(run.began),
                    "head_sha": run.commit,
                    "id": place,
                    "updated_at": moment(run.over),
                }
                for place, run in enumerate(self.runs)
                if run.ended
                and asked
                == {
                    "branch": run.branch,
                    "event": run.event,
                    "per_page": "100",
                    "status": "completed",
                }
            ]
            return {"workflow_runs": found[::-1]}, False
        place = path.removeprefix(f"{API}/runs/").removesuffix("/jobs")
        jobs = [
            {"conclusion": ended, "name": name, "run_id": int(place)}
            for name, ended in self.runs[int(place)].jobs
            if asked == {"filter": "latest", "per_page": "100"}
        ]
        shown = {"1": jobs[:PAGE], "2": jobs[PAGE:]}
        return {"jobs": shown[page]}, page == "1" and shown["2"] != []


class Case(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        self.repo = self.work / "repo"
        self.repo.mkdir()
        (self.work / "bin").mkdir()
        self.program(
            "mise",
            "#!/usr/bin/env bash\n"
            f'[[ $1 == -C && $2 == "{self.repo}" ]] || exit 1\n'
            f'exec "{shutil.which("mise")}" -C "{ROOT}" "${{@:3}}"\n',
        )
        self.program(
            "timeout",
            "#!/usr/bin/env bash\n"
            "[[ $1 == 60 ]] || exit 1\n"
            f'exec "{shutil.which("timeout")}" 2 "${{@:2}}"\n',
        )
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GIT_", "GITHUB_"))
        } | {
            "GH_CONFIG_DIR": str(self.work),
            "GH_REPO": NAME,
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "GITHUB_EVENT_NAME": "push",
            "GITHUB_STEP_SUMMARY": str(self.work / "summary"),
            "GIT_AUTHOR_EMAIL": "a@b",
            "GIT_AUTHOR_NAME": "a",
            "GIT_COMMITTER_EMAIL": "a@b",
            "GIT_COMMITTER_NAME": "a",
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": f"{self.work}/bin:{os.environ['PATH']}",
            "WORK": str(self.work),
        }
        self.git("init", "--quiet")
        self.github = GitHub(self.work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)
        self.addCleanup(self.github.closing.set)

    def program(self, name: str, text: str) -> None:
        program = self.work / "bin" / name
        program.write_text(text)
        program.chmod(0o755)

    def copy(self, *names: str) -> None:
        for name in names:
            file = self.repo / name
            file.parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(ROOT / name, file)

    def git(self, *arguments: str) -> str:
        return subprocess.run(
            [str(shutil.which("git")), "-C", self.repo, *arguments],
            check=True,
            env=self.environment,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout.strip()

    def commit(self, subject: str) -> str:
        self.git("add", ".")
        self.git("commit", "--allow-empty", "--quiet", "--message", subject)
        return self.git("rev-parse", "HEAD")

    def ends(
        self, *command: str, status: int = 0, **more: str
    ) -> subprocess.CompletedProcess[str]:
        name, *arguments = command or (SCRIPT,)
        ended = subprocess.run(
            [self.repo / name, *arguments],
            capture_output=True,
            check=False,
            env=self.environment | more,
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended

    def summary(self) -> str:
        return (self.work / "summary").read_text()


class LastTestedTest(Case):
    def setUp(self) -> None:
        super().setUp()
        self.before = self.commit("before the script")
        self.copy(SCRIPT)
        self.commits = {name: self.commit(name) for name in SUBJECTS}
        self.github.runs = [
            Run(self.before, "success", over=9),
            Run(self.commits["green"], "failure", LATE, over=4),
            Run(self.commits["red"], "failure", RED, began=5, over=7),
            Run(self.commits["fallen"], "failure", FALLEN),
            Run(self.commits["cancelled"], "cancelled"),
            Run(self.commits["cancelled"], "success", event="pull_request"),
            Run(self.commits["cancelled"], "success", branch="side"),
            Run(self.commits["running"], None),
            Run(self.commits["last"], "success"),
            Run("f" * 40, "success"),
        ]

    def test_the_last_run_that_ended_counts_even_red(self) -> None:
        ended = self.ends()
        red = self.commits["red"]
        self.assertEqual(
            ended.stdout,
            f"commit={red}\n"
            'green={"host":["vader"],"slice":["boot","home","r2d2"]}\n',
        )
        self.assertEqual(
            self.summary(),
            f"A red here covers each merge since {red}, the last commit "
            "whose CI ended:\n\n"
            "- last\n- running\n- cancelled\n- fallen\n\n"
            "Not green there, so tested again, and a merge before it can have "
            "broken them:\n\n"
            "- VM (hosts) (true, r2d2): cancelled\n"
            "- VM (slices) (true, disks): failure\n"
            "- VM (slices) (true, ssh): skipped\n"
            "- VM (slices) (false, vader): not over\n",
        )
        self.assertIn(
            f"the run 3 of {self.commits['fallen']} was cancelled, or has no "
            "job of a test: the one before it is read\n",
            ended.stderr,
        )

    def test_a_red_that_the_run_did_not_see_counts(self) -> None:
        green = self.commits["green"]
        self.github.runs[1] = Run(green, "failure", LATE, over=5)
        self.assertIn('"slice":["boot","r2d2"]}', self.ends().stdout)
        said = "in the run 1, which that run did not see\n"
        self.assertIn(
            f"- VM (slices) (false, home): failure {said}", self.summary()
        )
        self.github.down = "/1/jobs"
        self.assertEqual(self.ends().stdout, NOTHING)
        self.github.down = "none"
        cancelled = self.commits["cancelled"]
        self.github.runs[4] = Run(cancelled, "cancelled", LATE)
        self.assertIn('"slice":["r2d2"]}', self.ends().stdout)

    def test_only_a_green_or_a_red_run_is_compared_with(self) -> None:
        for ended in ("startup_failure", "timed_out"):
            with self.subTest(ended):
                cancelled = self.commits["cancelled"]
                self.github.runs[4] = Run(cancelled, ended)
                self.assertIn(
                    f"commit={self.commits['red']}\n", self.ends().stdout
                )

    def test_the_newest_run_of_a_commit_counts(self) -> None:
        red = self.commits["red"]
        self.github.runs.append(Run(red, "success", began=5, over=7))
        self.assertEqual(
            self.ends().stdout,
            f'commit={red}\ngreen={{"host":["vader"],"slice":[]}}\n',
        )
        self.assertTrue(self.summary().endswith("- cancelled\n- fallen\n"))

    def test_with_no_run_that_ended_everything_is_tested(self) -> None:
        del self.github.runs[1:3]
        self.assertEqual(self.ends().stdout, NOTHING)
        self.assertEqual(self.summary(), f"{NONE}\n")

    def test_when_github_does_not_answer_everything_is_tested(self) -> None:
        jobs = f"GitHub did not list the jobs of the run 4{ALL}"
        for path, said in (("/runs", SILENT), ("/jobs", jobs)):
            with self.subTest(path):
                self.github.down, self.github.silent = path, "none"
                ended = self.ends(GITHUB_STEP_SUMMARY="")
                self.assertEqual(ended.stdout, NOTHING)
                self.assertIn(said, ended.stderr)
                self.github.down, self.github.silent = "none", path
                ended = self.ends(GITHUB_STEP_SUMMARY="")
                self.assertEqual(ended.stdout, NOTHING)
                self.assertIn(said, ended.stderr)

    def test_without_the_history_everything_is_tested(self) -> None:
        self.git("checkout", "--orphan", "alone", "--quiet")
        self.commit("alone")
        ended = self.ends()
        self.assertEqual(ended.stdout, NOTHING)
        self.assertIn("git finds no commit before this one", ended.stderr)

    def test_a_pull_request_is_compared_with_what_it_enters(self) -> None:
        self.github.down = "/runs"
        self.git("checkout", "--quiet", "-b", "side", self.commits["first"])
        self.commit("side")
        self.git("checkout", "--quiet", "--detach", self.commits["last"])
        self.git("merge", "--no-ff", "--quiet", "side")
        ended = self.ends(GITHUB_EVENT_NAME="pull_request")
        self.assertEqual(
            ended.stdout, f"commit={self.commits['last']}\ngreen=null\n"
        )
        self.assertFalse((self.work / "summary").exists())
        self.git("checkout", "--orphan", "alone", "--quiet")
        self.commit("alone")
        ended = self.ends(status=70, GITHUB_EVENT_NAME="pull_request")
        self.assertEqual(ended.stdout, "")


class ChainTest(Case):
    def setUp(self) -> None:
        super().setUp()
        self.program("nix", NIX)
        (self.work / "bin/nix-instantiate").symlink_to(
            str(shutil.which("nix-instantiate"))
        )
        self.copy(SCRIPT, *COMPARED)
        self.clock = 0
        self.going: dict[str, tuple[int, Run]] = {}
        self.tests: dict[str, str] = {}
        self.passed: set[tuple[str, str]] = set()

    def matrix(self, commit: str, green: str) -> dict[str, bool]:
        lines = self.ends(CHANGED, commit, green).stdout.splitlines()
        return {
            f"{name.removesuffix('s')} {entry[name.removesuffix('s')]}": entry[
                "changed"
            ]
            for name, _, found in (line.partition("=") for line in lines)
            for entry in json.loads(found)
        }

    def tick(self) -> int:
        self.clock += 1
        return self.clock

    def end(self, subject: str) -> None:
        place, run = self.going.pop(subject)
        self.github.runs[place] = run._replace(over=self.tick())

    def write(self, kind: str) -> None:
        entries = {
            test.removeprefix(f"{kind} "): derivation
            for test, derivation in self.tests.items()
            if test.startswith(f"{kind} ")
        }
        (self.repo / f"monados/{kind}.json").write_text(json.dumps(entries))

    def push(self, push: Push) -> set[str]:
        for subject in push.after:
            self.end(subject)
        began = self.tick()
        self.tests |= push.changes
        self.write("host")
        self.write("slice")
        commit = self.commit(push.subject)
        said = dict(
            line.split("=", 1) for line in self.ends().stdout.splitlines()
        )
        if not push.listed:
            fallen = Run(commit, "failure", FALLEN, began=began)
            self.github.runs.append(fallen._replace(over=self.tick()))
            return set()
        matrix = self.matrix(said["commit"], said["green"])
        again = {test for test, changed in matrix.items() if changed}
        ends = {
            test: "success"
            if test not in again
            else "failure"
            if test in push.red
            else push.ended
            for test in {*matrix} - push.lost
        }
        whole = {*ends.values()} == {"success"} and not push.lost
        run = Run(
            commit,
            push.ended if whole or push.ended == "cancelled" else "failure",
            [
                (f"VM ({kind}s) ({str(test in again).lower()}, {name})", end)
                for test, end in ends.items()
                for kind, _, name in (test.partition(" "),)
            ],
            began=began,
        )
        self.going[push.subject] = (len(self.github.runs), run)
        self.github.runs.append(run._replace(ended=None))
        if not push.going:
            self.end(push.subject)
        self.assertLessEqual(
            {(test, self.tests[test]) for test in {*matrix} - again},
            self.passed,
        )
        self.passed |= {
            (test, self.tests[test])
            for test in again
            if ends.get(test) == "success"
        }
        return again

    def test_each_push_tests_what_is_not_known_to_pass(self) -> None:
        for push in CHAIN:
            with self.subTest(push.subject):
                self.assertEqual(self.push(push), push.again)

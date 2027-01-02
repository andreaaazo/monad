# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import unittest
from functools import cache
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import UnixStreamServer
from typing import override
from urllib.parse import parse_qsl, urlsplit

MODULE = Path(__file__).resolve().parents[2]
NAME = "andreaaazo/monad"
LATE = "2026-12-24T00:30:00+01:00"
COMMIT = "696badce81d2ab2603783d25f7804ffb4f44dede"
TAG = "monados-20261223.696badce81d2"
RELEASE = (
    "POST",
    "/releases",
    {
        "body": "To install a machine with this version: "
        "<https://github.com/andreaaazo/monad/blob/"
        "monados-20261223.696badce81d2/monados/installer/README.md>.",
        "draft": False,
        "generate_release_notes": True,
        "name": "monados-20261223.696badce81d2",
        "prerelease": False,
        "tag_name": "monados-20261223.696badce81d2",
        "target_commitish": "696badce81d2ab2603783d25f7804ffb4f44dede",
    },
)
MOVE = (
    "PATCH",
    "/git/refs/heads/stable",
    {"force": False, "sha": "696badce81d2ab2603783d25f7804ffb4f44dede"},
)
OLD, GREEN, FORK, RED, UNCHECKED, SIDE, NEWEST = (
    letter * 40 for letter in "abcdef0"
)
LONGEST_PAGE = 30
MEASURED = "Benchmark (disks-server) / Measure"
JUDGED = "Speed judged"
PAST = "Speed past the common limits"
SKIPPED = {MEASURED: "success", JUDGED: "skipped", PAST: "skipped"}
ATTEMPTS = {
    "judged": {**SKIPPED, JUDGED: "success"},
    "judged by a runner that failed": {**SKIPPED, JUDGED: "failure"},
    "not judged": SKIPPED,
    "past": {**SKIPPED, PAST: "success"},
    "red": {**SKIPPED, MEASURED: "failure"},
    "older": {MEASURED: "success"},
    "older red": {MEASURED: "failure"},
}


def run(*command: str | Path, **settings: object) -> str:
    return subprocess.run(
        command, check=True, stdout=subprocess.PIPE, text=True, **settings
    ).stdout


@cache
def pinned(package: str) -> Path:
    asked = 'source "$1"; use_pinned "$2" "$3"; printf %s "$pinned"'
    shared = MODULE / "scripts/pinned.bash"
    return Path(
        run("bash", "-c", asked, "test", shared, package, f"path:{MODULE}")
    )


def finished(
    commit: str,
    *,
    branch: str = "main",
    conclusion: str = "success",
    event: str = "push",
) -> dict[str, str]:
    return {
        "conclusion": conclusion,
        "event": event,
        "head_branch": branch,
        "head_sha": commit,
        "status": "completed",
    }


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def answer(self) -> None:
        length = int(self.headers.get("Content-Length", "0"))
        sent = json.loads(self.rfile.read(length) or "null")
        asked = urlsplit(self.path)
        path = asked.path.removeprefix(f"/repos/{NAME}")
        self.server.asked.append(path)
        fault = self.server.faults.pop(0) if self.server.faults else 0
        if fault is None:
            return
        if fault:
            status, found = fault, {"message": "A fault of the trial"}
        elif path == "/graphql":
            repository = {"nameWithOwner": NAME, "release": None}
            status, found = 200, {"data": {"repository": repository}}
        elif self.command == "GET":
            status, found = self.server.read(path, dict(parse_qsl(asked.query)))
        else:
            status, found = self.server.write(self.command, path, sent)
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    do_GET = do_PATCH = do_POST = answer  # ruff: ignore[N815]  # The names that http.server calls.

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(UnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.asked: list[str] = []
        self.written: list[tuple[str, str, object]] = []
        self.refs = {"heads/stable": OLD, "heads/stable-before": OLD}
        self.released: set[str] = set()
        self.immutable = True
        self.refused = ""
        self.refusal = 422, "Refused"
        self.workflows: dict[str, dict[str, str]] = {}
        self.runs: dict[str, list[dict[str, str]]] = {}
        self.attempts: dict[str, tuple[str, ...]] = {}
        self.silent = ""
        self.faults: list[int | None] = []

    @override
    def handle_error(self, request: object, client_address: object) -> None:
        if not isinstance(sys.exception(), BrokenPipeError):
            super().handle_error(request, client_address)

    def read(self, path: str, query: dict[str, str]) -> tuple[int, object]:
        folder, _, name = path.rpartition("/")
        if path.startswith("/git/matching-refs/"):
            asked = path.removeprefix("/git/matching-refs/")
            return 200, [
                {"object": {"sha": commit}, "ref": f"refs/{ref}"}
                for ref, commit in self.refs.items()
                if ref.startswith(asked)
            ]
        held = self.workflows.get(query.get("ref", ""))
        if path == "/contents/.github/workflows" and held is not None:
            return 200, [
                {"path": f".github/workflows/{name}", "sha": content}
                for name, content in held.items()
            ]
        if folder == "/releases/tags" and name in self.released:
            return 200, {"immutable": self.immutable, "tag_name": name}
        if folder == "/actions/workflows":
            number = list(self.runs).index(name) + 1
            return 200, {"id": number, "name": name, "state": "active"}
        if answer := {"jobs": self.jobs, "runs": self.found}.get(name):
            return answer(int(folder.rpartition("/")[2]), query)
        return 404, {"message": "Not Found"}

    def jobs(self, number: int, query: dict[str, str]) -> tuple[int, object]:
        commit = self.runs["monados.yml"][number]["head_sha"]
        if commit == self.silent:
            return 500, {"message": "Server Error"}
        if int(query["per_page"]) > LONGEST_PAGE:
            return 502, {"message": "Server Error"}
        attempts = enumerate(self.attempts.get(commit, ("judged",)), 1)
        newest_first = sorted(attempts, reverse=True)
        return 200, {
            "jobs": [
                {"conclusion": end, "name": job, "run_attempt": attempt}
                for attempt, ended in newest_first[
                    : None if query.get("filter") == "all" else 1
                ]
                for job, end in (
                    ("Benchmark (disks) / Measure", "failure"),
                    *ATTEMPTS[ended].items(),
                )
            ]
        }

    def found(self, number: int, query: dict[str, str]) -> tuple[int, object]:
        fields = {
            "branch": "head_branch",
            "event": "event",
            "status": "conclusion",
        }
        return 200, {
            "workflow_runs": [
                {**run, "id": id_}
                for id_, run in enumerate(list(self.runs.values())[number - 1])
                if all(
                    run[field] == query.get(asked, run[field])
                    for asked, field in fields.items()
                )
            ]
        }

    def write(
        self, method: str, path: str, sent: dict[str, str]
    ) -> tuple[int, object]:
        self.written.append((method, path, sent))
        if path == self.refused:
            status, message = self.refusal
            return status, {"message": message}
        if path == "/releases":
            self.released.add(sent["tag_name"])
            return 201, {"html_url": f"https://github.com/{NAME}/releases/new"}
        return 200, {}


class ReleaseTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.module = self.work / "repo/monados"
        shutil.copytree(
            MODULE / "scripts/release", self.module / "scripts/release"
        )
        shutil.copy(
            MODULE / "scripts/frame.bash", self.module / "scripts/frame.bash"
        )
        for file in ("mise.lock", "mise.toml"):
            shutil.copy(MODULE.parent / file, self.module.parent / file)
        gh = run("mise", "-C", MODULE.parent, "which", "gh").strip()
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GITHUB_", "GIT_"))
        } | {
            "GH_CONFIG_DIR": str(self.work),
            "GH_NO_UPDATE_NOTIFIER": "1",
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "GIT_AUTHOR_DATE": LATE,
            "GIT_COMMITTER_DATE": LATE,
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "MISE_TRUSTED_CONFIG_PATHS": str(self.work),
            "PATH": ":".join(
                (
                    str(Path(gh).parent),
                    f"{pinned('gitMinimal')}/bin",
                    os.environ["PATH"],
                )
            ),
            "XDG_CONFIG_HOME": "/dev/null",
        }
        self.git("init", "--quiet", "--initial-branch=main")
        self.git("remote", "add", "origin", f"https://github.com/{NAME}")
        self.git(
            "-c",
            "user.name=trial",
            "-c",
            "user.email=trial@example.org",
            "commit",
            "--quiet",
            "--allow-empty",
            "--message=trial",
        )
        self.said = ""
        self.github = GitHub(self.work / "socket")
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def refuse(self, program: str) -> None:
        other = self.work / "bin" / program
        other.parent.mkdir(exist_ok=True)
        other.write_text(f"#!/bin/sh\necho not this {program} >&2\nexit 9\n")
        other.chmod(0o755)
        path = self.environment["PATH"]
        self.environment["PATH"] = f"{other.parent}:{path}"

    def git(self, *arguments: str) -> None:
        git = pinned("gitMinimal") / "bin/git"
        run(git, "-C", self.work / "repo", *arguments, env=self.environment)

    def ends(self, script: str, status: int, *messages: str) -> str:
        ended = subprocess.run(
            [self.module / "scripts/release" / script],
            capture_output=True,
            check=False,
            cwd=self.module if script == "choose" else self.work,
            env=self.environment,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.said = ended.stderr
        for message in messages:
            self.assertIn(message, self.said)
        return ended.stdout


class PublishTest(ReleaseTest):
    def setUp(self) -> None:
        super().setUp()
        self.refuse("gh")
        self.refuse("nix")

    def was_published(self) -> None:
        self.github.refs[f"tags/{TAG}"] = COMMIT
        self.github.released.add(TAG)

    def test_a_commit_is_released_with_no_file_then_stable_moves(self) -> None:
        said = self.ends("publish", 0)
        self.assertIn(f"https://github.com/{NAME}/releases/new\n", said)
        self.assertEqual(self.github.written, [RELEASE, MOVE])

    def test_a_released_commit_only_moves_stable(self) -> None:
        self.was_published()
        self.ends("publish", 0)
        self.assertEqual(self.github.written, [MOVE])

    def test_the_first_release_makes_stable(self) -> None:
        del self.github.refs["heads/stable"]
        self.ends("publish", 0)
        made = {"ref": "refs/heads/stable", "sha": COMMIT}
        self.assertEqual(
            self.github.written, [RELEASE, ("POST", "/git/refs", made)]
        )

    def test_a_tag_with_no_release_stops_it(self) -> None:
        self.github.refs[f"tags/{TAG}"] = COMMIT
        self.ends("publish", 65, f"finds no release for the tag {TAG}")
        self.assertEqual(self.github.written, [])

    def test_a_release_that_can_change_never_moves_stable(self) -> None:
        self.github.immutable = False
        self.ends("publish", 78, f"{TAG} is published, but not signed")
        self.assertEqual(self.github.written, [RELEASE])
        self.github.written.clear()
        self.was_published()
        self.ends("publish", 78, f"{TAG} is published, but not signed")
        self.assertEqual(self.github.written, [])

    def is_refused(self, **commit: str) -> None:
        self.github.refused = "/releases"
        self.github.refusal = 403, "Resource not accessible by integration"
        self.github.workflows = {
            "main": {"ci.yml": "new", "labels.yml": "one", "new.yml": "new"},
            "stable": {"ci.yml": "old", "labels.yml": "one"},
            COMMIT: {f"{name}.yml": held for name, held in commit.items()},
        }

    def test_a_release_whose_workflows_main_changed_names_them(self) -> None:
        ci, gone, labels = (
            f".github/workflows/{name}.yml" for name in ("ci", "gone", "labels")
        )
        for commit, lost in (
            ({"ci": "old", "labels": "one"}, ci),
            ({"ci": "one", "labels": "one"}, ci),
            (
                {"ci": "new", "gone": "new", "labels": "two"},
                f"{gone}, {labels}",
            ),
        ):
            with self.subTest(lost=lost):
                self.github.written.clear()
                self.is_refused(**commit)
                self.ends(
                    "publish",
                    69,
                    "HTTP 403: Resource not accessible by integration",
                    f"main no longer holds these of {COMMIT} as they are: "
                    f"{lost}. "
                    "Start monadOS Release again once a newer commit is green",
                )
                self.assertEqual(self.github.written, [RELEASE])

    def test_a_release_whose_workflows_main_holds_blames_none(self) -> None:
        self.is_refused(ci="new", labels="one")
        self.ends(
            "publish",
            69,
            "HTTP 403: Resource not accessible by integration",
            f"main holds each workflow of {COMMIT}, so they are not why",
        )
        self.assertNotIn("no longer holds", self.said)
        self.assertEqual(self.github.written, [RELEASE])

    def test_another_answer_never_blames_the_workflows(self) -> None:
        for refusal in (
            (401, "Bad credentials"),
            (403, "You have exceeded a secondary rate limit"),
            (422, "Repository rule violations found"),
            (502, "Server Error"),
        ):
            with self.subTest(refusal=refusal):
                self.github.written.clear()
                self.is_refused(ci="between")
                self.github.refusal = refusal
                self.ends(
                    "publish",
                    69,
                    f"HTTP {refusal[0]}: {refusal[1]}",
                    f"gh release create failed for {TAG}",
                    "goes on if the release was made after all",
                )
                self.assertNotIn("workflows", self.said)
                self.assertEqual(self.github.written, [RELEASE])

    def test_a_refusal_that_github_does_not_explain_is_still_said(self) -> None:
        self.is_refused(ci="new")
        del self.github.workflows[COMMIT]
        self.ends("publish", 70, "HTTP 403: Resource not accessible")
        self.assertEqual(self.github.written, [RELEASE])

    def test_a_refused_move_fails(self) -> None:
        self.github.refused = "/git/refs/heads/stable"
        self.ends("publish", 69, "the machines stay on the release before")
        self.assertEqual(self.github.written, [RELEASE, MOVE])

    def test_no_gh_of_the_root_asks_nothing(self) -> None:
        (self.module.parent / "mise.toml").unlink()
        self.ends("publish", 69, "gh is not pinned or not installed for: ")
        self.assertEqual(self.github.asked, [])

    def test_no_token_asks_nothing(self) -> None:
        self.environment["GH_TOKEN"] = ""
        self.ends("publish", 78, "GH_TOKEN is missing")
        del self.environment["GH_TOKEN"]
        self.ends("publish", 78, "GH_TOKEN is missing")
        self.assertEqual(self.github.asked, [])


class ChoiceTest(ReleaseTest):
    def setUp(self) -> None:
        super().setUp()
        self.refuse("nix")
        sleep = self.work / "bin/sleep"
        sleep.write_text(f'#!/bin/sh\necho "$1" >>{self.work}/slept\n')
        sleep.chmod(0o755)
        self.github.runs = {
            "ci.yml": [
                finished(SIDE, branch="side"),
                finished(UNCHECKED, conclusion="failure"),
                finished(RED),
                finished(FORK, event="pull_request"),
                finished(GREEN),
                finished(OLD),
            ],
            "monados.yml": [
                finished(SIDE, branch="side"),
                finished(UNCHECKED),
                finished(RED, conclusion="failure"),
                finished(FORK, event="pull_request"),
                finished(GREEN),
                finished(OLD),
            ],
        }

    def slept(self) -> list[str]:
        log = self.work / "slept"
        return log.read_text().split() if log.exists() else []


class AskTest(ChoiceTest):
    def test_a_run_that_github_does_not_show_stops_it(self) -> None:
        self.github.silent = GREEN
        said = (
            "try 3 of 3 for the jobs of the run 4: gh: Server Error (HTTP 500)",
            "GitHub did not answer for the jobs of the run 4, so which ",
            "is not known: start monadOS Release again",
        )
        self.assertEqual(self.ends("choose", 69, *said), "")
        self.assertNotIn("no commit of main", self.said)
        self.assertEqual(self.slept(), ["5", "5"])

    def test_each_question_that_github_drops_is_asked_again(self) -> None:
        self.ends("choose", 0)
        questions = len(self.github.asked)
        for before in range(questions):
            for fault in (502, None):
                with self.subTest(before=before, fault=fault):
                    self.github.asked.clear()
                    (self.work / "slept").unlink(missing_ok=True)
                    self.github.faults = [0] * before + [fault]
                    found = self.ends("choose", 0, "try 1 of 3 for the ")
                    self.assertEqual(found, f"commit={GREEN}\n")
                    self.assertEqual(self.slept(), ["5"])

    def test_only_the_runs_that_can_change_the_answer_are_read(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        self.github.attempts = {GREEN: ("past",), RED: ("not judged",)}
        for speed, read in (("judged", [4]), ("past", [4, 2, 1, 5])):
            with self.subTest(speed=speed):
                self.github.asked.clear()
                self.github.attempts[GREEN] = (speed,)
                self.github.attempts[UNCHECKED] = ("not judged",)
                self.assertEqual(self.ends("choose", 0), f"commit={GREEN}\n")
                runs = [
                    int(path.split("/")[3])
                    for path in self.github.asked
                    if path.endswith("/jobs")
                ]
                self.assertEqual(runs, read)

    def test_a_question_with_no_end_is_cut_and_asked_again(self) -> None:
        cut = self.work / "bin/timeout"
        cut.write_text(f'#!/bin/sh\necho "$1" >>{self.work}/cut\nexit 124\n')
        cut.chmod(0o755)
        said = "try 3 of 3 for the runs of ci.yml: no answer within 60 s"
        self.assertEqual(self.ends("choose", 69, said, "did not answer"), "")
        self.assertEqual((self.work / "cut").read_text().split(), ["60"] * 3)

    def test_what_github_refuses_is_not_asked_again(self) -> None:
        for refusal in (401, 403, 404, 429):
            with self.subTest(refusal=refusal):
                self.github.asked.clear()
                self.github.faults = [refusal]
                said = "GitHub refused the runs of ci.yml, and its answer is"
                self.assertEqual(self.ends("choose", 69, said), "")
                self.assertEqual(len(self.github.asked), 1)
                self.assertEqual(self.slept(), [])


class ChooseTest(ChoiceTest):
    def newest(self, newest: str = "success", red: str = "failure") -> None:
        self.github.runs["ci.yml"][1] = finished(NEWEST)
        self.github.runs["monados.yml"][1] = finished(NEWEST, conclusion=newest)
        self.github.runs["monados.yml"][2] = finished(RED, conclusion=red)

    def speeds(self, **ended: str) -> None:
        commits = {"newest": NEWEST, "red": RED, "green": GREEN}
        self.github.attempts = {
            commits[name]: tuple(attempts.split(", then "))
            for name, attempts in ended.items()
        }

    def test_the_last_push_to_main_green_in_both_is_chosen(self) -> None:
        for passed, last in (
            (GREEN, GREEN),
            (NEWEST, GREEN),
            (UNCHECKED, UNCHECKED),
        ):
            with self.subTest(passed=passed):
                self.github.runs["ci.yml"].insert(0, finished(passed))
                self.assertEqual(self.ends("choose", 0), f"commit={last}\n")

    def test_nothing_is_chosen_when_stable_is_there(self) -> None:
        self.github.refs["heads/stable"] = GREEN
        said = self.ends("choose", 0, "stable is already on the last green")
        self.assertEqual(said, "")

    def test_a_run_that_did_not_judge_its_speed_is_not_chosen(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        for speed in ("not judged", "judged by a runner that failed"):
            with self.subTest(speed=speed):
                self.speeds(green=speed)
                said = f"{GREEN} is not chosen"
                found = self.ends("choose", 0, said)
                self.assertEqual(found, f"commit={OLD}\n")

    def test_stable_behind_runs_not_judged_is_said(self) -> None:
        self.newest()
        self.speeds(newest="not judged", red="not judged", green="not judged")
        said = ("stable stays behind", "of the run 1 again")
        self.assertEqual(self.ends("choose", 69, *said), "")

    def test_stable_never_goes_back(self) -> None:
        self.github.refs["heads/stable"] = GREEN
        self.speeds(green="not judged")
        said = "stable is already on the last green"
        self.assertEqual(self.ends("choose", 0, said), "")

    def test_a_run_older_than_the_job_that_says_it_was_judged(self) -> None:
        for older in ("older", "older red, then older"):
            with self.subTest(older=older):
                self.speeds(green=older)
                self.assertEqual(self.ends("choose", 0), f"commit={GREEN}\n")

    def test_a_run_past_the_common_limits_takes_no_red_away(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        self.newest()
        for newest, red, green, last in (
            ("past", "not judged", "judged", NEWEST),
            ("past", "not judged", "past", NEWEST),
            ("past", "judged", "red", NEWEST),
            ("past", "red, then judged", "red", NEWEST),
            ("past", "not judged", "red, then judged", NEWEST),
            ("judged, then past", "red", "judged", NEWEST),
            ("red, then judged", "red", "judged", NEWEST),
            ("past", "red", "judged", GREEN),
            ("past", "older red", "judged", GREEN),
            ("past", "judged, then red", "judged", GREEN),
            ("past", "red, then not judged", "judged", GREEN),
            ("red, then past", "not judged", "judged", GREEN),
            ("judged, then red, then past", "judged", "judged", GREEN),
            ("past", "not judged", "red, then past", OLD),
        ):
            with self.subTest(newest=newest, red=red, green=green):
                self.speeds(newest=newest, red=red, green=green)
                self.assertEqual(self.ends("choose", 0), f"commit={last}\n")

    def test_a_red_after_a_run_past_the_common_limits_holds_it(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        self.newest(newest="failure")
        for red, last in (("not judged", OLD), ("judged", GREEN)):
            with self.subTest(red=red):
                self.speeds(newest="red", red=red, green="past")
                self.assertEqual(self.ends("choose", 0), f"commit={last}\n")

    def test_a_run_past_the_common_limits_and_red_elsewhere_is_left(
        self,
    ) -> None:
        self.speeds(newest="past", red="not judged")
        for checked, tested in (("success", "failure"), ("failure", "success")):
            with self.subTest(checked=checked, tested=tested):
                self.newest(newest=tested)
                self.github.runs["ci.yml"][1] = finished(
                    NEWEST, conclusion=checked
                )
                self.assertEqual(self.ends("choose", 0), f"commit={GREEN}\n")

    def test_a_red_that_holds_no_run_says_nothing(self) -> None:
        self.newest(newest="failure")
        self.speeds(newest="red", red="not judged")
        self.assertEqual(self.ends("choose", 0), f"commit={GREEN}\n")
        self.assertEqual(self.said, "")

    def test_a_red_that_runs_again_or_was_cancelled_still_counts(self) -> None:
        self.speeds(newest="past", red="red")
        said = (
            "its run 1 does not take away the red of disks-server in the run 2"
        )
        for end in ("failure", "cancelled", ""):
            with self.subTest(end=end):
                self.newest(red=end)
                found = self.ends(
                    "choose", 0, f"{NEWEST} is not chosen: {said}"
                )
                self.assertEqual(found, f"commit={GREEN}\n")

    def test_a_run_past_the_common_limits_stops_at_stable(self) -> None:
        self.newest()
        self.speeds(newest="past", red="not judged", green="past")
        for stable in (GREEN, OLD):
            with self.subTest(stable=stable):
                self.github.refs["heads/stable"] = stable
                self.assertEqual(self.ends("choose", 0), f"commit={NEWEST}\n")

    def history(self, told: str) -> list[str]:
        ends = [run.split("-") for run in told.split()]
        commits = [str(place) * 40 for place in range(len(ends))]
        self.github.refs["heads/stable"] = commits[-1]
        self.github.attempts = {
            commit: (speed,)
            for commit, (_, speed) in zip(commits, ends, strict=True)
        }
        self.github.runs["monados.yml"] = [
            finished(commit, conclusion=end)
            for commit, (end, _) in zip(commits, ends, strict=True)
        ]
        self.github.runs["ci.yml"] = [finished(commit) for commit in commits]
        return commits

    def test_only_the_nearest_red_or_judged_run_counts(self) -> None:
        for told, chosen in (
            ("failure-judged success-past failure-red success-past", None),
            ("failure-judged failure-red success-past", None),
            ("success-past failure-red failure-judged success-past", 3),
            ("failure-red failure-judged success-past", 2),
        ):
            with self.subTest(told=told):
                commits = self.history(f"{told} success-judged")
                found = self.ends("choose", 69 if chosen is None else 0)
                self.assertEqual(
                    found,
                    "" if chosen is None else f"commit={commits[chosen]}\n",
                )

    def test_stable_behind_a_red_that_no_run_took_away_is_said(self) -> None:
        self.newest()
        for newest, red, green in (
            ("past", "red", "not judged"),
            ("past", "not judged", "red"),
            ("red, then past", "not judged", "not judged"),
            ("red, then past", "not judged", "red, then past"),
        ):
            with self.subTest(newest=newest, red=red, green=green):
                self.speeds(newest=newest, red=red, green=green)
                said = (
                    f"{NEWEST} is not chosen: its run 1 does not take",
                    "stable stays behind",
                    "of the run 1 again",
                )
                self.assertEqual(self.ends("choose", 69, *said), "")

    def test_stable_whose_run_is_red_now_never_goes_back(self) -> None:
        self.github.refs["heads/stable"] = RED
        self.speeds(red="red")
        said = "stable is already on the last green"
        self.assertEqual(self.ends("choose", 0, said), "")

    def test_no_green_commit_stops_it(self) -> None:
        for runs in ([finished(RED, conclusion="failure")], []):
            with self.subTest(runs=len(runs)):
                self.github.runs["monados.yml"] = runs
                self.assertEqual(
                    self.ends("choose", 69, "no commit of main"), ""
                )
        del self.github.refs["heads/stable"]
        self.assertEqual(self.ends("choose", 69, "no commit of main"), "")

    def test_no_judged_commit_stops_it(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        self.github.attempts = dict.fromkeys((GREEN, OLD), ("not judged",))
        self.assertEqual(self.ends("choose", 69, "with its speed judged"), "")


if __name__ == "__main__":
    unittest.main()

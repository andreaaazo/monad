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
OLD, GREEN, FORK, RED, UNCHECKED, SIDE = (letter * 40 for letter in "abcdef")


def run(*command: str | Path, **settings: object) -> str:
    return subprocess.run(
        command, check=True, stdout=subprocess.PIPE, text=True, **settings
    ).stdout


@cache
def pinned(package: str) -> Path:
    return Path(
        run(
            "nix",
            "--extra-experimental-features",
            "nix-command flakes",
            "build",
            "--no-link",
            "--print-out-paths",
            "--inputs-from",
            f"path:{MODULE}",
            f"nixpkgs#{package}",
        ).strip()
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
        if path == "/graphql":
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
        self.runs: dict[str, list[dict[str, str]]] = {}
        self.speeds: dict[str, str] = {}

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
        if folder == "/releases/tags" and name in self.released:
            return 200, {"immutable": self.immutable, "tag_name": name}
        if folder == "/actions/workflows":
            number = list(self.runs).index(name) + 1
            return 200, {"id": number, "name": name, "state": "active"}
        if name == "jobs":
            number = int(folder.rpartition("/")[2])
            commit = self.runs["monados.yml"][number]["head_sha"]
            speed = self.speeds.get(commit, "success")
            jobs = [("monadOS Gate", "success"), ("Speed judged", speed)]
            return 200, {
                "jobs": [
                    {"conclusion": end, "name": job} for job, end in jobs if end
                ]
            }
        if name == "runs":
            number = int(folder.rpartition("/")[2])
            return 200, {"workflow_runs": self.found(number, query)}
        return 404, {"message": "Not Found"}

    def found(self, number: int, query: dict[str, str]) -> list[dict[str, str]]:
        fields = {
            "branch": "head_branch",
            "event": "event",
            "status": "conclusion",
        }
        return [
            {**run, "id": id_}
            for id_, run in enumerate(list(self.runs.values())[number - 1])
            if all(
                run[field] == query.get(asked, run[field])
                for asked, field in fields.items()
            )
        ]

    def write(
        self, method: str, path: str, sent: dict[str, str]
    ) -> tuple[int, object]:
        self.written.append((method, path, sent))
        if path == self.refused:
            return 422, {"message": "Refused"}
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
        for file in ("flake.lock", "flake.nix"):
            shutil.copy(MODULE / file, self.module / file)
        programs = (pinned("gh^out"), pinned("gitMinimal"))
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
            "PATH": ":".join(
                (
                    *(f"{program}/bin" for program in programs),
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
        self.github = GitHub(self.work / "socket")
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def git(self, *arguments: str) -> None:
        git = pinned("gitMinimal") / "bin/git"
        run(git, "-C", self.work / "repo", *arguments, env=self.environment)

    def ends(self, script: str, status: int, message: str = "") -> str:
        ended = subprocess.run(
            [self.module / "scripts/release" / script],
            capture_output=True,
            check=False,
            cwd=self.module,
            env=self.environment,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.assertIn(message, ended.stderr)
        return ended.stdout


class PublishTest(ReleaseTest):
    def was_published(self) -> None:
        self.github.refs[f"tags/{TAG}"] = COMMIT
        self.github.released.add(TAG)

    def test_a_commit_is_released_with_no_file_then_stable_moves(self) -> None:
        self.ends("publish", 0)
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

    def test_a_refused_release_never_moves_stable(self) -> None:
        self.github.refused = "/releases"
        self.ends("publish", 70, "release create")
        self.assertEqual(self.github.written, [RELEASE])

    def test_a_refused_move_fails(self) -> None:
        self.github.refused = "/git/refs/heads/stable"
        self.ends("publish", 69, "the machines stay on the release before")
        self.assertEqual(self.github.written, [RELEASE, MOVE])

    def test_no_token_asks_nothing(self) -> None:
        del self.environment["GH_TOKEN"]
        self.ends("publish", 78, "GH_TOKEN is missing")
        self.assertEqual(self.github.asked, [])


class ChooseTest(ReleaseTest):
    def setUp(self) -> None:
        super().setUp()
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

    def test_the_last_push_to_main_green_in_both_is_chosen(self) -> None:
        self.assertEqual(self.ends("choose", 0), f"commit={GREEN}\n")

    def test_nothing_is_chosen_when_stable_is_there(self) -> None:
        self.github.refs["heads/stable"] = GREEN
        said = self.ends("choose", 0, "stable is already on the last green")
        self.assertEqual(said, "")

    def test_a_run_that_did_not_judge_its_speed_is_not_chosen(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        for speed in ("skipped", "cancelled"):
            with self.subTest(speed=speed):
                self.github.speeds = {GREEN: speed}
                said = f"{GREEN} is not chosen"
                found = self.ends("choose", 0, said)
                self.assertEqual(found, f"commit={OLD}\n")

    def test_stable_behind_runs_not_judged_is_said(self) -> None:
        self.github.runs["ci.yml"][1] = finished(UNCHECKED)
        self.github.speeds = {UNCHECKED: "skipped", GREEN: "skipped"}
        for said in ("stable stays behind", "of the run 1 again"):
            with self.subTest(said=said):
                self.assertEqual(self.ends("choose", 69, said), "")

    def test_stable_never_goes_back(self) -> None:
        self.github.refs["heads/stable"] = GREEN
        self.github.speeds = {GREEN: "skipped"}
        said = "stable is already on the last green"
        self.assertEqual(self.ends("choose", 0, said), "")

    def test_a_run_older_than_the_job_that_says_it_was_judged(self) -> None:
        self.github.speeds = {GREEN: ""}
        self.assertEqual(self.ends("choose", 0), f"commit={GREEN}\n")

    def test_no_green_commit_stops_it(self) -> None:
        self.github.runs["monados.yml"] = [finished(RED, conclusion="failure")]
        self.assertEqual(self.ends("choose", 69, "no commit of main"), "")

    def test_no_judged_commit_stops_it(self) -> None:
        self.github.refs["heads/stable"] = SIDE
        self.github.speeds = {GREEN: "skipped", OLD: "skipped"}
        self.assertEqual(self.ends("choose", 69, "with its speed judged"), "")


if __name__ == "__main__":
    unittest.main()

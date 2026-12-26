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
from socketserver import UnixStreamServer
from tempfile import TemporaryDirectory
from typing import override
from urllib.parse import parse_qsl, urlsplit

ROOT = Path(__file__).resolve().parents[2]
NAME = "andreaaazo/monad"
RUNS = f"/repos/{NAME}/actions/workflows/ci.yml/runs"
SUBJECTS = (
    "old",
    "green",
    "first",
    "red",
    "second",
    "third",
    "running",
    "last",
)
ALL = ", so every host and slice is tested."
NONE = f"No commit whose CI passed was found{ALL}"
SILENT = f"GitHub did not list the green runs of ci.yml{ALL}"


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        if self.server.closing.wait(self.server.silence):
            return
        url = urlsplit(self.path)
        asked = dict(parse_qsl(url.query))
        runs = [
            {"head_sha": commit}
            for commit, status, branch, event in self.server.runs
            if url.path == RUNS
            and asked
            == {
                "branch": branch,
                "event": event,
                "per_page": "100",
                "status": status,
            }
        ]
        self.send_response(500 if self.server.down else 200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps({"workflow_runs": runs}).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(UnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.down = False
        self.silence = 0.0
        self.closing = threading.Event()
        self.runs: list[tuple[str, str, str, str]] = []


class LastTestedTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        self.repo = self.work / "repo"
        self.script = self.repo / "scripts/ci/last-tested"
        self.script.parent.mkdir(parents=True)
        shutil.copy(ROOT / "scripts/ci/last-tested", self.script)
        programs = self.work / "bin"
        programs.mkdir()
        mise = programs / "mise"
        mise.write_text(
            "#!/usr/bin/env bash\n"
            f'[[ $1 == -C && $2 == "{self.repo}" ]] || exit 1\n'
            f'exec "{shutil.which("mise")}" -C "{ROOT}" "${{@:3}}"\n'
        )
        mise.chmod(0o755)
        timeout = programs / "timeout"
        timeout.write_text(
            "#!/usr/bin/env bash\n"
            "[[ $1 == 60 ]] || exit 1\n"
            f'exec "{shutil.which("timeout")}" 2 "${{@:2}}"\n'
        )
        timeout.chmod(0o755)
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
            "PATH": f"{programs}:{os.environ['PATH']}",
        }
        self.git("init", "--quiet")
        self.before = self.commit("before the script")
        self.git("add", "scripts")
        self.commits = {name: self.commit(name) for name in SUBJECTS}
        self.github = GitHub(self.work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)
        self.addCleanup(self.github.closing.set)
        self.github.runs = [
            ("f" * 40, "success", "main", "push"),
            (self.commits["last"], "success", "main", "push"),
            (self.commits["running"], "in_progress", "main", "push"),
            (self.commits["red"], "success", "main", "pull_request"),
            (self.commits["red"], "success", "side", "push"),
            (self.commits["red"], "failure", "main", "push"),
            *(
                (self.commits[name], "cancelled", "main", "push")
                for name in ("first", "second", "third")
            ),
            (self.before, "success", "main", "push"),
            (self.commits["green"], "success", "main", "push"),
            (self.commits["old"], "success", "main", "push"),
        ]

    def git(self, *arguments: str) -> str:
        return subprocess.run(
            [str(shutil.which("git")), "-C", self.repo, *arguments],
            check=True,
            env=self.environment,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout.strip()

    def commit(self, subject: str) -> str:
        self.git("commit", "--allow-empty", "--quiet", "--message", subject)
        return self.git("rev-parse", "HEAD")

    def ends(
        self, status: int = 0, **more: str
    ) -> subprocess.CompletedProcess[str]:
        ended = subprocess.run(
            [self.script],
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

    def test_only_a_green_push_to_main_counts(self) -> None:
        green = self.commits["green"]
        self.assertEqual(self.ends().stdout, f"commit={green}\n")
        self.assertEqual(
            self.summary(),
            f"A red here covers each merge since {green}, the last commit "
            "whose CI passed:\n\n"
            "- last\n- running\n- third\n- second\n- red\n- first\n",
        )

    def test_without_a_green_commit_everything_is_tested(self) -> None:
        self.github.runs = self.github.runs[:-2]
        self.assertEqual(self.ends().stdout, "commit=\n")
        self.assertEqual(self.summary(), f"{NONE}\n")

    def test_when_github_does_not_answer_everything_is_tested(self) -> None:
        self.github.down = True
        self.assertEqual(self.ends().stdout, "commit=\n")
        self.assertEqual(self.summary(), f"{SILENT}\n")
        self.github.down = False
        self.github.silence = 60
        ended = self.ends(GITHUB_STEP_SUMMARY="")
        self.assertEqual(ended.stdout, "commit=\n")
        self.assertIn(SILENT, ended.stderr)

    def test_without_the_history_everything_is_tested(self) -> None:
        self.git("checkout", "--orphan", "alone", "--quiet")
        self.commit("alone")
        ended = self.ends()
        self.assertEqual(ended.stdout, "commit=\n")
        self.assertIn("git finds no commit before this one", ended.stderr)

    def test_a_pull_request_is_compared_with_what_it_enters(self) -> None:
        self.github.down = True
        self.git("checkout", "--quiet", "-b", "side", self.commits["old"])
        self.commit("side")
        self.git("checkout", "--quiet", "--detach", self.commits["last"])
        self.git("merge", "--no-ff", "--quiet", "side")
        ended = self.ends(GITHUB_EVENT_NAME="pull_request")
        self.assertEqual(ended.stdout, f"commit={self.commits['last']}\n")
        self.assertFalse((self.work / "summary").exists())
        self.git("checkout", "--orphan", "alone", "--quiet")
        self.commit("alone")
        ended = self.ends(70, GITHUB_EVENT_NAME="pull_request")
        self.assertEqual(ended.stdout, "")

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

ROOT = Path(__file__).resolve().parents[2]
NAME = "andreaaazo/monad"
SCRIPTS = ("scripts/ci/label", "tools/commits/scripts/type")


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        found = self.server.pages.get(self.path)
        self.answer(404 if found is None else 200, found)

    def do_POST(self) -> None:
        sent = self.rfile.read(int(self.headers["Content-Length"]))
        self.server.written.append((self.path, json.loads(sent)))
        self.answer(403 if self.server.refuses else 200, [])

    def answer(self, status: int, content: object) -> None:
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(content).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(UnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.pages: dict[str, object] = {
            f"/repos/{NAME}/labels/{kind}": {"name": kind}
            for kind in ("ci", "feat")
        }
        self.refuses = False
        self.written: list[tuple[str, object]] = []


class LabelTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.repo = self.work / "repo"
        for script in SCRIPTS:
            (self.repo / script).parent.mkdir(parents=True)
            shutil.copy(ROOT / script, self.repo / script)
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        programs = self.work / "bin"
        programs.mkdir()
        mise = programs / "mise"
        mise.write_text(
            "#!/usr/bin/env bash\n"
            f'[[ $1 == -C && $2 == "{self.repo}" ]] || exit 1\n'
            f'exec "{shutil.which("mise")}" -C "{ROOT}" "${{@:3}}"\n'
        )
        mise.chmod(0o755)
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GIT_", "GITHUB_"))
        } | {
            "GH_CONFIG_DIR": str(self.work),
            "GH_NO_UPDATE_NOTIFIER": "1",
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "GITHUB_REPOSITORY": NAME,
            "GIT_AUTHOR_EMAIL": "a@b",
            "GIT_AUTHOR_NAME": "a",
            "GIT_COMMITTER_EMAIL": "a@b",
            "GIT_COMMITTER_NAME": "a",
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "PATH": f"{programs}:{os.environ['PATH']}",
        }
        self.git("init", "--quiet")
        self.github = GitHub(self.work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def git(self, *arguments: str) -> str:
        return subprocess.run(
            [str(shutil.which("git")), "-C", self.repo, *arguments],
            check=True,
            env=self.environment,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout.strip()

    def commit(self, header: str, *merged_by: int) -> str:
        self.git("commit", "--allow-empty", "--quiet", "--message", header)
        commit = self.git("rev-parse", "HEAD")
        self.github.pages[f"/repos/{NAME}/commits/{commit}/pulls"] = [
            {"number": number} for number in merged_by
        ]
        return commit

    def titled(self, number: int, title: str) -> None:
        self.github.pages[f"/repos/{NAME}/pulls/{number}"] = {"title": title}

    def ends(
        self, status: int, commit: str
    ) -> subprocess.CompletedProcess[str]:
        ended = subprocess.run(
            [self.repo / SCRIPTS[0]],
            capture_output=True,
            check=False,
            cwd=self.work,
            env=self.environment | {"GITHUB_SHA": commit},
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended

    def labelled(self, number: int, kind: str) -> None:
        self.assertEqual(
            self.github.written,
            [
                (
                    f"/repos/{NAME}/issues/{number}/labels",
                    {"labels": [kind]},
                )
            ],
        )

    def test_the_number_of_the_header_is_labelled_by_its_title(self) -> None:
        commit = self.commit("feat(repo): add (#4) a part (#7)")
        self.titled(7, "ci(repo): add a part")
        self.ends(0, commit)
        self.labelled(7, "ci")

    def test_a_commit_with_no_pull_request_is_green(self) -> None:
        header = "ci(repo): add a part"
        commit = self.commit(header)
        self.assertEqual(
            self.ends(0, commit).stdout,
            f"label: no pull request merged {commit},"
            f" so nothing to label: {header}\n",
        )
        self.assertEqual(self.github.written, [])

    def test_a_pull_request_only_github_names_is_labelled(self) -> None:
        commit = self.commit("ci(repo): add a part", 9)
        self.commit("ci(repo): add another")
        self.titled(9, "feat(repo): add the parts")
        self.ends(0, commit)
        self.labelled(9, "feat")

    def test_a_question_github_does_not_answer_is_red(self) -> None:
        commit = self.commit("ci(repo): add a part")
        del self.github.pages[f"/repos/{NAME}/commits/{commit}/pulls"]
        self.assertIn(
            f"GitHub does not say which pull request merged {commit}",
            self.ends(69, commit).stderr,
        )

    def test_two_pull_requests_of_one_commit_are_red(self) -> None:
        commit = self.commit("ci(repo): add a part", 7, 9)
        self.titled(7, "ci(repo): add a part")
        self.titled(9, "ci(repo): add a part")
        self.assertIn("by hand: 7, 9\n", self.ends(65, commit).stderr)
        self.assertEqual(self.github.written, [])

    def test_a_pull_request_that_keeps_no_label_is_red(self) -> None:
        commit = self.commit("ci(repo): add a part (#7)")
        self.assertIn(
            "GitHub does not show pull request 7", self.ends(69, commit).stderr
        )
        for title, status, said in (
            ("Add a part", 65, "edit the title"),
            ("docs(repo): add a part", 69, "no label docs"),
        ):
            with self.subTest(title):
                self.titled(7, title)
                self.assertIn(said, self.ends(status, commit).stderr)
        self.assertEqual(self.github.written, [])
        self.titled(7, "ci(repo): add a part")
        self.github.refuses = True
        self.assertIn("refused the label ci", self.ends(69, commit).stderr)

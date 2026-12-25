# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import UnixStreamServer
from tempfile import TemporaryDirectory
from typing import Any, override

SCRIPT = Path(__file__).resolve().parent / "alert"
NAME = "andreaaazo/monad"
JOBS = f"/repos/{NAME}/actions/runs/5/jobs?per_page=100"
SITE = f"https://github.com/{NAME}"
RUN = f"{SITE}/actions/runs/5"
TABLE = f"{SITE}/blob/main/CONTRIBUTING.md#when-a-check-fails"
ENDS = (
    "failure",
    "timed_out",
    "cancelled",
    "success",
    "skipped",
    "neutral",
    None,
)
FAILED = "Failed jobs: failure, timed_out, cancelled."
LABELS = ("ci", "red")
UNLISTED = "GitHub did not list its failed jobs."


def opened(title: str, said: str, jobs: str = FAILED) -> tuple[str, ...]:
    body = (
        f"{said}: {RUN}. {jobs} What to do for each job: {TABLE}. Close this "
        "issue once it is green again; until then, each red adds a comment."
    )
    return ("createIssue", title, body, "LABEL red")


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        jobs = [{"conclusion": end, "name": str(end)} for end in ENDS]
        lost = self.path != JOBS or self.server.refused == "jobs"
        self.reply(404 if lost else 200, {"jobs": jobs})

    def do_POST(self) -> None:
        sent = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        found = self.server.answer(sent["query"], sent.get("variables") or {})
        self.reply(200, found)

    def reply(self, status: int, found: object) -> None:
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(UnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.open = {1: "CI is red on main-2", 2: "Labels is red on main"}
        self.refused = ""
        self.written: list[tuple[str, ...]] = []

    def answer(self, query: str, variables: dict[str, Any]) -> object:
        if self.refused and self.refused in query:
            return {"errors": [{"message": "Refused"}]}
        if "__type(" in query:
            return {"data": {"SearchType": {"enumValues": []}}}
        if "search(" in query:
            return {"data": self.search(variables["query"].split())}
        if "(input: $input)" in query:
            return {"data": self.write(variables["input"])}
        if "labels(" in query:
            nodes = [{"id": f"LABEL {name}", "name": name} for name in LABELS]
            page = {"hasNextPage": False}
            labels = {"nodes": nodes, "pageInfo": page}
            return {"data": {"repository": {"labels": labels}}}
        id_ = f"ISSUE {variables.get('number')}"
        issue = {"__typename": "Issue", "id": id_, "url": ""}
        repository = {"hasIssuesEnabled": True, "id": "", "issue": issue}
        return {"data": {"repository": repository}}

    def search(self, words: list[str]) -> object:
        asked = {f"repo:{NAME}", "label:red", "state:open", "type:issue"}
        nodes = [
            {"number": number, "title": title}
            for number, title in self.open.items()
            if asked <= set(words)
        ]
        page = {"endCursor": None, "hasNextPage": False}
        found = {"issueCount": len(nodes), "nodes": nodes, "pageInfo": page}
        return {"repository": {"hasIssuesEnabled": True}, "search": found}

    def write(self, sent: dict[str, Any]) -> object:
        if "subjectId" in sent:
            self.written.append(("addComment", sent["subjectId"], sent["body"]))
            node = {"node": {"url": ""}}
            return {"addComment": {"commentEdge": node}}
        self.written.append(
            ("createIssue", sent["title"], sent["body"], *sent["labelIds"])
        )
        self.open[7] = sent["title"]
        return {"createIssue": {"issue": {"id": "ISSUE 7", "url": ""}}}


class AlertTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        work = Path(folder.name).resolve()
        (work / "config.yml").write_text(f"http_unix_socket: {work}/socket\n")
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GITHUB_"))
        } | {
            "GH_CONFIG_DIR": str(work),
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "GITHUB_REF": "refs/heads/main",
            "GITHUB_REPOSITORY": NAME,
            "GITHUB_RUN_ID": "5",
            "GITHUB_SERVER_URL": "https://github.com",
            "GITHUB_WORKFLOW": "CI",
        }
        self.github = GitHub(work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def ends(self, status: int, **more: str) -> str:
        ended = subprocess.run(
            [SCRIPT],
            capture_output=True,
            check=False,
            env=self.environment | more,
            text=True,
            timeout=15,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stderr

    def test_the_first_red_opens_an_issue_and_each_later_one_comments_it(
        self,
    ) -> None:
        for _ in range(3):
            self.ends(0)
        again = ("addComment", "ISSUE 7", f"Red again: {RUN}. {FAILED}")
        first = opened("CI is red on main", "CI failed on main")
        self.assertEqual(self.github.written, [first, again, again])

    def test_a_pull_request_has_an_issue_of_its_own(self) -> None:
        self.ends(0, GITHUB_REF="refs/pull/9/merge")
        title = "CI is red on pull request #9"
        said = "CI failed on pull request #9"
        self.assertEqual(self.github.written, [opened(title, said)])

    def test_failed_jobs_that_are_not_listed_do_not_stop_it(self) -> None:
        self.github.refused = "jobs"
        self.assertIn("did not list the failed jobs", self.ends(0))
        first = opened("CI is red on main", "CI failed on main", UNLISTED)
        self.assertEqual(self.github.written, [first])

    def test_a_refusal_of_github_is_red(self) -> None:
        self.github.open[7] = "CI is red on main"
        for refused, message, workflow in (
            ("search(", "does not list the open issues", "CI"),
            ("addComment", "refused the comment on issue 7", "CI"),
            ("createIssue", "refused the issue", "Settings"),
        ):
            with self.subTest(refused):
                self.github.refused = refused
                said = self.ends(69, GITHUB_WORKFLOW=workflow)
                self.assertIn(message, said)
        self.assertIn("GH_TOKEN is missing", self.ends(78, GH_TOKEN=""))
        self.assertEqual(self.github.written, [])

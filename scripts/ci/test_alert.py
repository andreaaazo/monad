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
from typing import Any, NamedTuple, override
from urllib.parse import parse_qs, urlsplit

SCRIPT = Path(__file__).resolve().parent / "alert"
NAME = "andreaaazo/monad"
JOBS = f"/repos/{NAME}/actions/runs/5/jobs?per_page=100"
SITE = f"https://github.com/{NAME}"
RUN = f"{SITE}/actions/runs/5"
TABLE = f"{SITE}/blob/main/CONTRIBUTING.md#when-a-check-fails"
RED = ("failure", "timed_out", "cancelled")
ENDS = (*RED, "success", "skipped", "neutral", None)
FAILED = "Failed jobs: failure, timed_out, cancelled."
LABELS = ("ci", "red")
UNLISTED = "GitHub did not list its failed jobs."
BOT = "github-actions"
MAIN = "CI is red on main"
PULL = "CI is red on pull request #9"
GREEN = f"Green again: {RUN}."


class Issue(NamedTuple):
    title: str
    author: str = BOT
    label: str = "red"
    said: tuple[tuple[str, int], ...] = ((BOT, 4),)
    state: str = "OPEN"


def opened(place: str, jobs: str = FAILED) -> tuple[str, ...]:
    body = (
        f"CI failed on {place}: {RUN}. {jobs} What to do for each job: "
        f"{TABLE}. This issue closes by itself once CI is green again on "
        f"{place}; until then, each red adds a comment."
    )
    return ("createIssue", f"CI is red on {place}", body, "LABEL red")


def closed(number: int, said: str) -> list[tuple[str, ...]]:
    id_ = f"ISSUE {number}"
    return [("addComment", id_, said), ("closeIssue", id_)]


def left_open(why: str, number: int) -> str:
    return (
        f"{why}, so issue {number} stays open until a later run closes it; by "
        f"hand: gh issue close {number} --repo {NAME}\n"
    )


class Answer(BaseHTTPRequestHandler):
    next: str = ""
    server: GitHub

    def do_GET(self) -> None:
        found = self.server.read(self.path)
        if isinstance(found, list) and "&page=2" not in self.path:
            found = found[:1]
            self.next = f"https://api.github.com{self.path}&page=2"
        self.reply(404 if found is None else 200, found)

    def do_POST(self) -> None:
        sent = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        found = self.server.answer(sent["query"], sent.get("variables") or {})
        self.reply(200, found)

    def reply(self, status: int, found: object) -> None:
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        if self.next:
            self.send_header("Link", f'<{self.next}>; rel="next"')
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(UnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.issues = {
            1: Issue("CI is red on main-2"),
            2: Issue("Labels is red on main"),
            3: Issue(MAIN, author="andreaaazo"),
            4: Issue(MAIN, label="ci"),
        }
        self.ended: dict[int, str | None] = {}
        self.refused = ""
        self.written: list[tuple[str, ...]] = []

    def read(self, address: str) -> object:
        if self.refused and self.refused in address:
            return None
        if address == JOBS:
            return {
                "jobs": [{"conclusion": end, "name": str(end)} for end in ENDS]
            }
        path, _, number = urlsplit(address).path.partition("/issues/")
        if number:
            merged = {"merged_at": self.ended.get(int(number))}
            state = "closed" if int(number) in self.ended else "open"
            return {"pull_request": merged, "state": state}
        asked = {k: v[0] for k, v in parse_qs(urlsplit(address).query).items()}
        if path != f"/repos/{NAME}/issues" or asked.pop("per_page") != "100":
            return None
        rest = asked.pop("page", "1") == "2"
        listed = [
            {"number": number, "title": issue.title}
            for number, issue in self.issues.items()
            if asked.items()
            <= {
                "creator": issue.author.replace(BOT, f"{BOT}[bot]"),
                "labels": issue.label,
                "state": "open",
            }.items()
        ]
        return listed[1:] if rest else listed

    def answer(self, query: str, variables: dict[str, Any]) -> object:
        if self.refused and self.refused in query:
            return {"errors": [{"message": "Refused"}]}
        if "(input: $input)" in query:
            return {"data": self.write(query, variables["input"])}
        if "labels(" in query:
            nodes = [{"id": f"LABEL {name}", "name": name} for name in LABELS]
            page = {"hasNextPage": False}
            labels = {"nodes": nodes, "pageInfo": page}
            return {"data": {"repository": {"labels": labels}}}
        found = {"hasIssuesEnabled": True, "id": ""}
        if "number" in variables:
            found["issue"] = self.show(variables["number"])
        return {"data": {"repository": found}}

    def show(self, number: int) -> object:
        issue = self.issues[number]
        (_, first), *more = issue.said
        return {
            "__typename": "Issue",
            "body": f"CI failed: {SITE}/actions/runs/{first}. Failed jobs: 9.",
            "comments": {
                "nodes": [
                    {
                        "author": {"login": author},
                        "body": f"Again: {SITE}/actions/runs/{run}. Jobs: 9.",
                    }
                    for author, run in more
                ],
                "pageInfo": {"hasNextPage": False},
            },
            "id": f"ISSUE {number}",
            "number": number,
            "state": issue.state,
            "title": issue.title,
            "url": "",
        }

    def write(self, query: str, sent: dict[str, Any]) -> object:
        if "subjectId" in sent:
            self.written.append(("addComment", sent["subjectId"], sent["body"]))
            node = {"node": {"url": ""}}
            return {"addComment": {"commentEdge": node}}
        if "closeIssue" in query:
            id_ = sent["issueId"]
            self.written.append(("closeIssue", id_))
            number = int(id_.removeprefix("ISSUE "))
            self.issues[number] = self.issues[number]._replace(state="CLOSED")
            return {"closeIssue": {"issue": {"id": id_}}}
        self.written.append(
            ("createIssue", sent["title"], sent["body"], *sent["labelIds"])
        )
        self.issues[7] = Issue(sent["title"])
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

    def ends(self, status: int, results: str = "failure", **more: str) -> str:
        ended = subprocess.run(
            [SCRIPT],
            capture_output=True,
            check=False,
            env=self.environment | {"RESULTS": results} | more,
            text=True,
            timeout=15,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout + ended.stderr

    def test_the_first_red_opens_an_issue_each_later_comments_it(self) -> None:
        for results in ("failure", "failure skipped", "success cancelled"):
            self.ends(0, results)
        again = ("addComment", "ISSUE 7", f"Red again: {RUN}. {FAILED}")
        self.assertEqual(self.github.written, [opened("main"), again, again])

    def test_a_pull_request_has_an_issue_of_its_own(self) -> None:
        self.ends(0, GITHUB_REF="refs/pull/9/merge")
        self.assertEqual(self.github.written, [opened("pull request #9")])

    def test_failed_jobs_that_are_not_listed_do_not_stop_it(self) -> None:
        self.github.refused = "/jobs"
        self.assertIn("did not list the failed jobs", self.ends(0))
        self.assertEqual(self.github.written, [opened("main", UNLISTED)])

    def test_a_green_run_closes_the_issue_of_its_place_alone(self) -> None:
        self.ends(0, "success")
        self.assertEqual(self.github.written, [])
        self.github.issues |= {7: Issue(MAIN), 8: Issue(PULL)}
        self.ends(0, "success success")
        self.assertEqual(self.github.written, closed(7, GREEN))
        self.ends(0, "success", GITHUB_REF="refs/pull/9/merge")
        self.assertEqual(self.github.written[2:], closed(8, GREEN))

    def test_a_run_whose_jobs_are_skipped_says_nothing(self) -> None:
        self.github.issues[7] = Issue(MAIN)
        for results in ("skipped", "success skipped", "skipped success"):
            self.ends(0, results)
        self.assertEqual(self.github.written, [])

    def test_a_green_run_older_than_a_red_closes_nothing(self) -> None:
        for said in (((BOT, 10),), ((BOT, 4), (BOT, 10), (BOT, 3))):
            self.github.issues[7] = Issue(MAIN, said=said)
            told = self.ends(0, "success")
            self.assertIn("issue 7 stays open: run 10 is red", told)
        self.assertEqual(self.github.written, [])
        said = ((BOT, 4), (BOT, 5), ("andreaaazo", 10))
        self.github.issues[7] = Issue(MAIN, said=said)
        self.ends(0, "success")
        self.assertEqual(self.github.written, closed(7, GREEN))

    def test_an_issue_ends_with_its_pull_request(self) -> None:
        self.github.issues |= {
            5: Issue(PULL, author="andreaaazo"),
            6: Issue("CI is red on pull request #90"),
            7: Issue(PULL),
            8: Issue("CI is red on pull request #10"),
        }
        self.github.ended = {9: "2026-12-24T08:00:01Z", 10: None}
        self.ends(0, "failure", GITHUB_REF="refs/heads/main-2")
        again = ("addComment", "ISSUE 1", f"Red again: {RUN}. {FAILED}")
        merged = closed(7, "Pull request #9 is merged.")
        left = closed(8, "Pull request #10 is closed.")
        self.assertEqual(self.github.written, [again, *merged, *left])

    def test_a_pull_request_that_opens_again_keeps_its_issue(self) -> None:
        self.github.issues[7] = Issue(PULL)
        self.ends(0, GITHUB_REF="refs/pull/9/merge")
        self.ends(0, "success")
        again = ("addComment", "ISSUE 7", f"Red again: {RUN}. {FAILED}")
        self.assertEqual(self.github.written, [again])

    def test_an_issue_that_a_merge_has_closed_is_no_error(self) -> None:
        self.github.issues |= {
            7: Issue(MAIN, state="CLOSED"),
            8: Issue(PULL, state="CLOSED"),
        }
        self.github.ended = {9: None}
        self.ends(0, "success")
        self.assertEqual(self.github.written, [])

    def test_an_issue_left_open_stops_no_other(self) -> None:
        self.github.issues |= {
            7: Issue(MAIN),
            8: Issue(PULL),
            9: Issue("CI is red on pull request #10"),
        }
        self.github.ended = {9: None, 10: None}
        self.github.refused = "issues/9"
        said = self.ends(69, "success")
        self.assertIn(left_open("request 9", 8), said)
        last = closed(9, "Pull request #10 is closed.")
        self.assertEqual(self.github.written, closed(7, GREEN) + last)
        self.github.issues[7] = Issue(MAIN)
        self.github.refused = "closeIssue"
        said = self.ends(69, "success")
        for number in (7, 8):
            self.assertIn(left_open("to close it", number), said)

    def test_a_refusal_of_github_is_red(self) -> None:
        self.github.issues |= {7: Issue(MAIN), 8: Issue(PULL)}
        for refused, message, results, workflow in (
            ("creator=", "does not list the open issues", "success", "CI"),
            ("addComment", "refused the comment on issue 7", "failure", "CI"),
            ("createIssue", "refused the issue", "failure", "Settings"),
            ("comments(", left_open("last red run", 7), "success", "CI"),
            ("closeIssue", left_open("to close it", 7), "success", "CI"),
            ("issues/9", left_open("request 9", 8), "success", "Settings"),
        ):
            with self.subTest(refused):
                self.github.refused = refused
                said = self.ends(69, results, GITHUB_WORKFLOW=workflow)
                self.assertIn(message, said)
        self.github.refused = ""
        for missing in ("GH_TOKEN", "RESULTS"):
            said = self.ends(78, **{missing: ""})
            self.assertIn(f"{missing} is missing", said)
        self.assertEqual(
            self.github.written, [("addComment", "ISSUE 7", GREEN)]
        )

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import re
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import ThreadingUnixStreamServer
from tempfile import TemporaryDirectory
from typing import NamedTuple, override
from urllib.parse import parse_qs, urlsplit

SCRIPT = Path(__file__).resolve().parent / "ask-for-limits"
BENCHMARK = SCRIPT.parents[2] / "monados/modules/disks/benchmark/server.py"
NAME = "andreaaazo/monad"
SITE = f"https://github.com/{NAME}/actions/runs"
BOT = "github-actions[bot]"
ARTIFACT = "disks-server-not-judged-6-173"
TITLE = (
    "disks-server has the runs that set the limits of CPU family 6, model 173"
)


class Kept(NamedTuple):
    run: int
    name: str = ARTIFACT
    branch: str = "main"
    fork: bool = False
    expired: bool = False


class Issue(NamedTuple):
    title: str = TITLE
    author: str = BOT
    state: str = "open"
    pull: bool = False


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        url = urlsplit(self.path)
        asked = {name: value[0] for name, value in parse_qs(url.query).items()}
        rest = asked.pop("page", "1") == "2"
        found, key = self.server.read(url.path, asked)
        self.send_response(404 if found is None else 200)
        if found and not rest:
            link = f"https://api.github.com{self.path}&page=2"
            self.send_header("Link", f'<{link}>; rel="next"')
        page = (found or [])[1:] if rest else (found or [])[:1]
        self.say({key: page} if key else page)

    def do_POST(self) -> None:
        sent = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.send_response(200)
        if "createIssue" not in sent["query"]:
            found = {"hasIssuesEnabled": True, "id": ""}
            self.say({"data": {"repository": found}})
        elif self.server.refused == "createIssue":
            self.say({"errors": [{"message": "Refused"}]})
        else:
            issue = sent["variables"]["input"]
            self.server.written.append((issue["title"], issue["body"]))
            opened = {"issue": {"id": "", "url": "the new issue"}}
            self.say({"data": {"createIssue": opened}})

    def say(self, found: object) -> None:
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(ThreadingUnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.issues: list[Issue] = []
        self.kept: list[Kept] = []
        self.refused = ""
        self.written: list[tuple[str, str]] = []

    def read(
        self, path: str, asked: dict[str, str]
    ) -> tuple[list[dict[str, object]] | None, str]:
        asked.pop("per_page")
        path = path.removeprefix(f"/repos/{NAME}/")
        if path == self.refused:
            return None, ""
        if path == "issues":
            return [
                {"title": issue.title}
                | ({"pull_request": {}} if issue.pull else {})
                for issue in self.issues
                if asked == {"creator": issue.author, "state": issue.state}
            ], ""
        return [
            {
                "expired": kept.expired,
                "workflow_run": {
                    "head_branch": kept.branch,
                    "head_repository_id": 2 if kept.fork else 1,
                    "id": kept.run,
                    "repository_id": 1,
                },
            }
            for kept in self.kept
            if path == "actions/artifacts" and asked == {"name": kept.name}
        ], "artifacts"


class AskForLimits(unittest.TestCase):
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
            "GITHUB_REPOSITORY": NAME,
            "GITHUB_RUN_ID": "10",
            "GITHUB_SERVER_URL": "https://github.com",
        }
        self.github = GitHub(work / "socket")
        self.github.kept = [Kept(10), Kept(9)]
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def ends(
        self, status: int = 0, artifact: str = ARTIFACT, **more: str
    ) -> str:
        ended = subprocess.run(
            [SCRIPT, artifact],
            capture_output=True,
            check=False,
            env=self.environment | more,
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout + ended.stderr

    def counts(self, runs: int) -> str:
        said = self.ends()
        counted = f"disks-server did not judge {runs} runs on CPU family 6, "
        self.assertIn(counted, said)
        return said

    def test_two_runs_open_nothing(self) -> None:
        self.counts(2)
        self.assertEqual(self.github.written, [])

    def test_the_third_opens_an_issue_with_the_runs_the_oldest_first(
        self,
    ) -> None:
        self.github.kept.append(Kept(8))
        self.assertIn("the new issue", self.counts(3))
        ((title, body),) = self.github.written
        self.assertEqual(title, TITLE)
        listed = "\n".join(f"- {SITE}/{run}" for run in (8, 9, 10))
        self.assertTrue(body.endswith(f" says:\n\n{listed}"), body)
        self.assertIn(
            "Once a later commit of main is green with Speed judged green, set"
            " them from the first 3 of these runs",
            body,
        )
        self.assertIn(
            f"the first 3 of these runs, each in the artifact `{ARTIFACT}`",
            body,
        )

    def test_this_run_counts_before_github_lists_it(self) -> None:
        self.github.kept = [Kept(9), Kept(8)]
        self.counts(3)
        self.github.kept = []
        self.counts(1)

    def test_only_a_run_of_main_on_that_generation_counts(self) -> None:
        self.github.kept += [
            Kept(1, name="disks-server-not-judged-6-17"),
            Kept(2, name="disks-not-judged-6-173"),
            Kept(3, branch="side"),
            Kept(4, fork=True),
            Kept(5, expired=True),
        ]
        self.counts(2)
        self.assertEqual(self.github.written, [])

    def test_only_an_open_issue_of_the_bot_stops_another(self) -> None:
        self.github.kept.append(Kept(8))
        self.github.issues = [
            Issue(title=f"{TITLE}0"),
            Issue(author="andreaaazo"),
            Issue(state="closed"),
            Issue(pull=True),
        ]
        self.ends()
        self.assertEqual(len(self.github.written), 1)
        self.github.issues.append(Issue())
        self.assertIn("An open issue already asks", self.ends())
        self.assertEqual(len(self.github.written), 1)

    def test_a_refusal_of_github_is_an_error(self) -> None:
        self.github.kept.append(Kept(8))
        for refused, said in (
            (
                "actions/artifacts",
                f"does not list the runs that kept: {ARTIFACT}",
            ),
            ("issues", "does not list the open issues"),
            ("createIssue", "refused the issue"),
        ):
            with self.subTest(refused=refused):
                self.github.refused = refused
                self.assertIn(said, self.ends(69))
        self.assertEqual(self.github.written, [])

    def test_what_is_missing_or_wrong_is_named(self) -> None:
        self.assertIn("GH_TOKEN is missing", self.ends(78, GH_TOKEN=""))
        for wrong in ("disks-server", f"{ARTIFACT}-1", "disks-not-judged-6-"):
            self.assertIn(f"not judged: {wrong}\n", self.ends(64, wrong))

    def test_it_waits_for_as_many_runs_as_the_benchmark(self) -> None:
        needed = [
            re.findall(rf"^{start}NEEDED_RUNS ?= ?(\d+)$", text, re.MULTILINE)
            for start, text in (
                ("readonly ", SCRIPT.read_text(encoding="utf-8")),
                ("", BENCHMARK.read_text(encoding="utf-8")),
            )
        ]
        self.assertEqual(needed, [["3"], ["3"]])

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

SCRIPT = Path(__file__).resolve().parent / "count-runs"
BENCHMARK = SCRIPT.parents[2] / "monados/modules/disks/benchmark/server.py"
NAME = "andreaaazo/monad"
SITE = f"https://github.com/{NAME}/actions/runs"
BOT = "github-actions[bot]"
XEON = "INTEL(R) XEON(R) PLATINUM 8573C"
OTHER = "INTEL(R) XEON(R) PLATINUM 8573C+"
TITLE = f"disks-server has the runs to set its limits on {XEON}"


class Kept(NamedTuple):
    commit: str
    run: int
    name: str = f"disks-server-run-1-{XEON}"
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
        if self.refused and path == self.refused:
            return None, ""
        if path == "issues":
            return [
                {"number": number, "title": issue.title}
                | ({"pull_request": {}} if issue.pull else {})
                for number, issue in enumerate(self.issues, 7)
                if asked == {"creator": issue.author, "state": issue.state}
            ], ""
        return [
            {
                "expired": kept.expired,
                "name": kept.name,
                "workflow_run": {"head_sha": kept.commit * 40, "id": kept.run},
            }
            for kept in self.kept
            if path == f"actions/runs/{kept.run}/artifacts"
            or (path == "actions/artifacts" and asked == {"name": kept.name})
        ], "artifacts"


class CountRuns(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        work = Path(folder.name).resolve()
        (work / "config.yml").write_text(f"http_unix_socket: {work}/socket\n")
        self.runs = work / "runs.csv"
        self.holds("a", "b")
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GITHUB_"))
        } | {
            "GH_CONFIG_DIR": str(work),
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "GITHUB_REPOSITORY": NAME,
            "GITHUB_RUN_ID": "5",
            "GITHUB_SERVER_URL": "https://github.com",
            "GITHUB_SHA": "e" * 40,
        }
        self.github = GitHub(work / "socket")
        self.github.kept = [
            Kept("e", 5, name=f"audio-run-1-{XEON}"),
            Kept("b", 2),
            Kept("c", 3),
            Kept("e", 5),
        ]
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def holds(self, *commits: str) -> None:
        columns = ["table", "measure", "limit from", f"{'9' * 8} {OTHER} plain"]
        for commit in commits:
            run = f"{commit * 8} {XEON}"
            columns += [f"{run} plain", f"{run} monados"]
        self.runs.write_text(f"{','.join(columns)}\n{'1,' * len(columns)}\n")

    def ends(self, status: int = 0, **more: str) -> str:
        ended = subprocess.run(
            [SCRIPT, "disks-server", self.runs],
            capture_output=True,
            check=False,
            env=self.environment | more,
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stdout + ended.stderr

    def counts(self, runs: int, known: int) -> str:
        said = self.ends()
        counted = f"run {runs} times on {XEON}, {known} of them in {self.runs}"
        self.assertIn(counted, said)
        return said

    def test_four_runs_open_nothing(self) -> None:
        self.counts(4, 2)
        self.assertEqual(self.github.written, [])

    def test_the_fifth_opens_an_issue_with_the_runs_to_add(self) -> None:
        self.github.kept[1:1] = [Kept("d", 4), Kept("0", 1), Kept("f", 6)]
        self.assertIn("the new issue", self.counts(7, 2))
        ((title, body),) = self.github.written
        self.assertEqual(title, TITLE)
        added = "\n".join(
            f"- `{commit * 8}`: {SITE}/{run}"
            for commit, run in (
                ("0", 1),
                ("c", 3),
                ("d", 4),
                ("e", 5),
                ("f", 6),
            )
        )
        self.assertIn(f"\n{added}\n\nThe pull request", body)
        self.assertIn(f"`{self.runs}` holds 2 of them", body)

    def test_the_table_with_five_runs_opens_nothing(self) -> None:
        self.holds("a", "b", "c", "d", "f")
        self.counts(6, 5)
        self.holds("a", "b", "c", "d")
        self.counts(5, 4)
        self.assertEqual(len(self.github.written), 1)

    def test_an_expired_run_and_another_processor_do_not_count(self) -> None:
        self.github.kept += [
            Kept("d", 4, expired=True),
            Kept("f", 6, name=f"disks-server-run-1-{OTHER}"),
            Kept("f", 6, name=f"disks-run-1-{XEON}"),
        ]
        self.counts(4, 2)
        self.assertEqual(self.github.written, [])

    def test_a_second_attempt_counts_when_it_is_this_run(self) -> None:
        second = f"disks-server-run-2-{XEON}"
        self.github.kept[-1:] = [Kept("e", 5, name=second)]
        self.counts(4, 2)
        self.github.kept.append(Kept("e", 5))
        self.counts(4, 2)

    def test_only_an_open_issue_of_the_bot_stops_another(self) -> None:
        self.github.kept.append(Kept("d", 4))
        self.github.issues = [
            Issue(title=f"{TITLE}+"),
            Issue(author="andreaaazo"),
            Issue(state="closed"),
            Issue(pull=True),
        ]
        self.ends()
        self.assertEqual(len(self.github.written), 1)
        self.github.issues.append(Issue())
        self.assertIn("Issue 11, still open", self.ends())
        self.assertEqual(len(self.github.written), 1)

    def test_a_run_with_no_result_says_so(self) -> None:
        self.github.kept = [
            Kept("e", 5, name="disks-server-run-1"),
            Kept("e", 5, name=f"disks-run-1-{XEON}"),
        ]
        self.assertIn("kept no result of disks-server", self.ends())
        self.assertEqual(self.github.written, [])

    def test_a_refusal_of_github_is_an_error(self) -> None:
        self.github.kept.append(Kept("d", 4))
        for refused, said in (
            ("actions/runs/5/artifacts", "does not list the results of run: 5"),
            ("actions/artifacts", "does not list the runs of disks-server"),
            ("issues", "does not list the open issues"),
            ("createIssue", "refused the issue"),
        ):
            with self.subTest(refused=refused):
                self.github.refused = refused
                self.assertIn(said, self.ends(69))
        self.assertEqual(self.github.written, [])

    def test_what_is_missing_is_named(self) -> None:
        self.assertIn("GITHUB_SHA is missing", self.ends(78, GITHUB_SHA=""))
        self.runs.unlink()
        self.assertIn(f"file not found: {self.runs}", self.ends(66))

    def test_it_waits_for_as_many_runs_as_the_benchmark(self) -> None:
        needed = [
            re.findall(rf"^{start}NEEDED_RUNS ?= ?(\d+)$", text, re.MULTILINE)
            for start, text in (
                ("readonly ", SCRIPT.read_text(encoding="utf-8")),
                ("", BENCHMARK.read_text(encoding="utf-8")),
            )
        ]
        self.assertEqual(needed, [["5"], ["5"]])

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
from socketserver import UnixStreamServer
from tempfile import TemporaryDirectory
from typing import override
from urllib.parse import unquote

ROOT = Path(__file__).resolve().parents[2]
NAME = "andreaaazo/monad"
SCRIPT = "scripts/ci/label"
LINT = ROOT / "tools/commits/scripts/lint"
TYPES = (
    *("build", "chore", "ci", "docs", "feat", "fix"),
    *("perf", "refactor", "revert", "style", "test"),
)
PRODUCTS = ("armorer", "monados")
GONE = (404, {"message": "Label does not exist"})
LIMIT = (403, {"message": "You have exceeded a secondary rate limit."})
REFUSED = (403, {"message": "Resource not accessible by integration"})
PAGE = 100
LABELS = re.compile(rf"/repos/{NAME}/issues/(\d+)/labels(?:/(.+))?")
HOSTILE = (
    "$(touch hacked)",
    "`touch hacked`",
    '"; touch hacked; "',
    "'; touch hacked; '",
    "feat(monados): a\nadd 1 red",
    "a\nfeat(monados): a",
    "red(monados): a",
    "fix (red): a",
    "red",
    "feat: a",
    "",
)


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        self.server.asked += 1
        names = [{"name": name} for name in self.server.labels]
        self.answer(200, names)

    def do_POST(self) -> None:
        self.server.asked += 1
        length = int(self.headers["Content-Length"])
        sent = json.loads(self.rfile.read(length))
        if self.path == "/graphql":
            self.answer(*self.server.listed(sent["variables"]))
        else:
            self.change("add", sent["labels"])

    def do_DELETE(self) -> None:
        self.server.asked += 1
        self.change("remove", [])

    def change(self, verb: str, names: list[str]) -> None:
        found = LABELS.fullmatch(unquote(self.path))
        if found is None:
            self.answer(404, {})
            return
        number = int(found[1])
        if number in self.server.refused:
            self.answer(*self.server.refused[number])
            return
        kept = self.server.pulls[number]["labels"]
        for name in names or [found[2]]:
            (kept.append if verb == "add" else kept.remove)(name)
            self.server.written.append((verb, number, name))
        self.answer(200, [])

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
        self.labels = [*TYPES, *PRODUCTS, "red"]
        self.pulls: dict[int, dict] = {}
        self.refused: dict[int, tuple[int, object]] = {}
        self.silent = ""
        self.asked = 0
        self.written: list[tuple[str, int, str]] = []

    def listed(self, asked: dict[str, str]) -> tuple[int, object]:
        if asked["state"] == self.silent:
            return 502, {}
        found = [
            {
                "number": number,
                "state": pull["state"],
                "title": pull["title"],
                "mergeCommit": pull["header"]
                and {"messageHeadline": pull["header"]},
                "labels": {"nodes": [{"name": x} for x in pull["labels"]]},
            }
            for number, pull in self.pulls.items()
            if pull["state"] == asked["state"]
        ]
        first = int(asked.get("endCursor") or 0)
        page = {
            "nodes": found[first : first + PAGE],
            "pageInfo": {
                "endCursor": str(first + PAGE),
                "hasNextPage": len(found) > first + PAGE,
            },
        }
        return 200, {"data": {"repository": {"pullRequests": page}}}


class LabelTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        programs = self.work / "bin"
        programs.mkdir()
        pause = programs / "sleep"
        pause.write_text(f'#!/bin/sh\necho "$1" >>"{self.work}/pauses"\n')
        pause.chmod(0o755)
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GITHUB_"))
        } | {
            "GH_CONFIG_DIR": str(self.work),
            "GH_NO_UPDATE_NOTIFIER": "1",
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "GITHUB_REPOSITORY": NAME,
            "PATH": f"{programs}:{os.environ['PATH']}",
        }
        self.github = GitHub(self.work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def pull(self, number: int, title: str, *labels: str) -> None:
        self.github.pulls[number] = {
            "header": None,
            "labels": list(labels),
            "state": "OPEN",
            "title": title,
        }

    def merged(
        self, number: int, header: str, title: str, *labels: str
    ) -> None:
        self.pull(number, title, *labels)
        self.github.pulls[number] |= {"header": header, "state": "MERGED"}

    def ends(self, status: int) -> subprocess.CompletedProcess[str]:
        ended = subprocess.run(
            [ROOT / SCRIPT],
            capture_output=True,
            check=False,
            cwd=self.work,
            env=self.environment,
            text=True,
            timeout=100,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended

    def labels(self, number: int) -> list[str]:
        return sorted(self.github.pulls[number]["labels"])

    def test_an_open_pull_request_has_the_labels_of_its_title(self) -> None:
        self.pull(1, "feat(monados): a")
        self.pull(2, "fix(armorer)!: a (feat): b", "red")
        self.pull(3, "docs(repo): a")
        self.pull(4, "fix(monados): a", "feat", "armorer", "dependencies")
        self.pull(5, "Add a part", "feat", "monados", "red")
        self.pull(6, "feat(armorer,monados): a", "armorer")
        self.pull(7, "chore(deps): a", "chore", "dependencies")
        said = self.ends(0).stdout
        for number, labels in (
            (1, ["feat", "monados"]),
            (2, ["armorer", "fix", "red"]),
            (3, ["docs"]),
            (4, ["dependencies", "fix", "monados"]),
            (5, ["red"]),
            (6, ["feat"]),
            (7, ["chore", "dependencies"]),
        ):
            with self.subTest(number):
                self.assertEqual(self.labels(number), labels)
        self.assertIn("label: pull request 1: add feat monados\n", said)
        self.assertIn("label: pull request 5: remove monados\n", said)
        written = list(self.github.written)
        self.assertEqual(self.ends(0).stdout, "")
        self.assertEqual(self.github.written, written)

    def test_a_merged_one_is_read_from_main_and_not_its_title(self) -> None:
        self.merged(1, "fix(monados): a (#1)", "fix(armorer): a", "feat")
        self.merged(2, "Update README.md", "feat(armorer): a", "fix")
        self.merged(3, "fix(monados): a (#3)", "", "fix", "monados")
        self.ends(0)
        self.assertEqual(self.labels(1), ["fix", "monados"])
        self.assertEqual(self.labels(2), ["fix"])
        self.assertEqual(self.labels(3), ["fix", "monados"])

    def test_a_hostile_title_is_only_text(self) -> None:
        for number, title in enumerate(HOSTILE, 1):
            self.pull(number, title)
        self.ends(0)
        self.assertEqual(
            self.github.written, [("add", 5, "feat"), ("add", 5, "monados")]
        )
        self.assertFalse((self.work / "hacked").exists())

    def test_each_title_commitlint_takes_has_its_type(self) -> None:
        titles = (
            "feat(monados): a",
            "fix(armorer)!: a: b (c)",
            "ci(monados,armorer): a",
            "docs(monados/armorer): a",
        )
        linting = [
            subprocess.Popen(
                [LINT, "--title", title, ROOT],
                env=os.environ | {"MISE_TRUSTED_CONFIG_PATHS": str(ROOT)},
            )
            for title in titles
        ]
        for number, title in enumerate(titles):
            self.pull(number, title)
        self.ends(0)
        for number, lint in enumerate(linting):
            with self.subTest(titles[number]):
                self.assertEqual(lint.wait(60), 0)
                kind = titles[number].partition("(")[0]
                self.assertIn(kind, self.labels(number))

    def test_a_thousand_open_are_read_in_ten_pages(self) -> None:
        for number in range(1000):
            self.pull(number, "feat(monados): a", "feat", "monados")
        self.ends(0)
        self.assertEqual(self.github.asked, 12)

    def test_a_run_makes_a_hundred_changes_a_second_apart(self) -> None:
        for number in range(130):
            self.pull(number, "feat(repo): a")
        said = self.ends(0).stdout
        self.assertIn("label: 30 more changes are left to the next run", said)
        self.assertEqual(len(self.github.written), 100)
        pauses = (self.work / "pauses").read_text()
        self.assertEqual(pauses, "1\n" * 100)
        self.assertNotIn("left to the next run", self.ends(0).stdout)
        self.assertEqual(len(self.github.written), 130)

    def test_a_refused_change_is_red_and_the_others_go_on(self) -> None:
        for number in range(1, 9):
            self.pull(number, "feat(repo): a")
        self.github.refused = dict.fromkeys(range(1, 7), REFUSED)
        said = self.ends(69).stderr
        self.assertIn("and of no other: 1 2 3 4 5 6\n", said)
        self.assertIn("pull request 1: gh: Resource not accessible", said)
        self.assertEqual([x[1] for x in self.github.written], [7, 8])

    def test_a_limit_of_github_stops_the_run_at_once(self) -> None:
        for number in range(1, 5):
            self.pull(number, "feat(repo): a")
        self.github.refused = {2: LIMIT}
        self.assertIn("the next run makes the rest\n", self.ends(69).stderr)
        self.assertEqual([x[1] for x in self.github.written], [1])
        self.github.refused = {}
        self.ends(0)
        self.assertEqual([x[1] for x in self.github.written], [1, 2, 3, 4])

    def test_a_label_a_person_took_away_first_is_no_fault(self) -> None:
        self.pull(1, "Add a part", "feat")
        self.pull(2, "feat(repo): a")
        self.github.refused = {1: GONE}
        self.ends(0)
        self.github.refused = {2: GONE}
        self.github.pulls[2]["labels"] = []
        self.assertIn("and of no other: 2\n", self.ends(69).stderr)

    def test_nothing_is_written_when_github_does_not_say(self) -> None:
        self.pull(1, "feat(monados): a")
        self.merged(2, "fix(monados): a (#2)", "")
        for state, said in (("OPEN", "open"), ("MERGED", "merged")):
            with self.subTest(state):
                self.github.silent = state
                self.assertIn(f"the {said} pull req", self.ends(69).stderr)
        self.github.silent = ""
        self.github.labels.remove("monados")
        self.assertIn("no label monados in", self.ends(69).stderr)
        self.assertEqual(self.github.written, [])

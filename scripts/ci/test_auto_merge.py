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
from typing import Any, override

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = Path(__file__).resolve().parent / "auto-merge"
BENCHMARKS = ROOT / ".github/workflows/monados-benchmarks.yml"
SETTINGS = ROOT / ".github/settings.json"
ENABLED = ("enablePullRequestAutoMerge", "SQUASH")
UPDATED = ("updatePullRequestBranch", None)
CLOSED = [("closePullRequest", None), ("DELETE", None), ("addComment", None)]
NUMBER = 7
WAIT = 25 * 60


def of_a_person(**changes: object) -> dict[str, object]:
    return {
        "author": {"id": "U", "login": "andreaaazo", "name": "Andrea"},
        "isCrossRepository": False,
        "isDraft": False,
        "mergeStateStatus": "BLOCKED",
        "number": 445,
    } | changes


def run(*command: str | Path) -> str:
    return subprocess.run(
        command, check=True, stdout=subprocess.PIPE, text=True
    ).stdout


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        if not self.path.endswith(f"/pulls/{NUMBER}"):
            self.send_error(404)
            return
        self.send_response(500 if self.server.refuses("diff") else 200)
        self.end_headers()
        self.wfile.write(self.server.diff.encode())

    def do_POST(self) -> None:
        sent = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        found = self.server.answer(sent["query"], sent.get("variables") or {})
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    def do_DELETE(self) -> None:
        if self.server.refuses("DELETE"):
            self.send_error(422)
            return
        self.server.deleted.append(self.path)
        self.server.written.append(("DELETE", None))
        self.send_response(204)
        self.end_headers()

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(UnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.written: list[tuple[str, str | None]] = []
        self.deleted: list[str] = []
        self.said: list[str] = []
        self.diff = "+| a | b | 1 s | 2 s | better |\n"
        self.refused: dict[str, int] = {}
        self.ends = {1: "MERGED"}
        self.others: dict[int, dict[str, object]] = {}

    def answer(self, query: str, variables: dict[str, Any]) -> object:
        if kinds := re.findall(r"(\w+): __type", query):
            return {"data": {kind: {"fields": []} for kind in kinds}}
        if change := re.search(r"\{(\w+)\(input: \$input\)", query):
            return self.write(change[1], variables["input"])
        if "pullRequests(" in query:
            return self.open(variables)
        if "{state," in query and self.refuses("state"):
            return {"errors": [{"message": "Lost"}]}
        if NUMBER not in variables.values():
            return {"errors": [{"message": "Another pull request"}]}
        pull_request = {
            "baseRef": {"compare": {"behindBy": 1}},
            "headRefName": "result",
            "headRefOid": "a" * 40,
            "id": "PR",
            "mergeStateStatus": "BLOCKED",
            "mergeable": "MERGEABLE",
            "number": NUMBER,
            "state": "CLOSED"
            if CLOSED[0] in self.written
            else self.ends.get(self.written.count(UPDATED), "OPEN"),
        }
        return {"data": {"repository": {"pullRequest": pull_request}}}

    def write(self, name: str, sent: dict[str, str]) -> object:
        if self.refuses(name):
            return {"errors": [{"message": "Refused"}]}
        self.written.append((name, sent.get("mergeMethod")))
        self.said += [sent["body"]] if "body" in sent else []
        return {"data": {name: {}}}

    def open(self, asked: dict[str, Any]) -> object:
        if self.refuses("pullRequests"):
            return {"errors": [{"message": "Lost"}]}
        other = self.others.get(self.written.count(UPDATED))
        found = [other] if other and asked["baseBranch"] == "main" else []
        page = {
            "nodes": found,
            "pageInfo": {"hasNextPage": False, "endCursor": ""},
            "totalCount": len(found),
        }
        return {"data": {"repository": {"pullRequests": page}}}

    def refuses(self, name: str) -> bool:
        left = self.refused.get(name, 0)
        self.refused[name] = left - 1
        return left > 0


class Trial(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.slept = self.work / "slept"
        self.slept.touch()
        sleep = self.work / "sleep"
        sleep.write_text(
            f"#!/usr/bin/env bash\necho \"${{1}}\" >>'{self.slept}'\n"
        )
        sleep.chmod(0o755)
        gh = Path(run("mise", "-C", ROOT, "which", "gh").strip())
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith(("GH_", "GITHUB_"))
        } | {
            "GH_CONFIG_DIR": str(self.work),
            "GH_NO_UPDATE_NOTIFIER": "1",
            "GH_REPO": "andreaaazo/monad",
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "PATH": f"{self.work}:{gh.parent}:{os.environ['PATH']}",
        }
        self.github = GitHub(self.work / "socket")
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def ends(
        self, status: int, *, waited: int = 0
    ) -> subprocess.CompletedProcess[str]:
        ended = subprocess.run(
            [SCRIPT, str(NUMBER)],
            capture_output=True,
            check=False,
            cwd=self.work,
            env=self.environment | {"SECONDS": str(waited)},
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended


class AutoMergeTest(Trial):
    def test_a_result_behind_main_is_updated_until_it_is_merged(self) -> None:
        self.github.ends = {2: "MERGED"}
        self.assertNotIn("::warning::", self.ends(0).stdout)
        self.assertEqual(self.github.written, [ENABLED, UPDATED, UPDATED])
        self.assertEqual(self.slept.read_text(), "10\n10\n")

    def test_a_result_that_is_closed_ends_the_wait(self) -> None:
        self.github.ends = {1: "CLOSED"}
        self.assertNotIn("::warning::", self.ends(0).stdout)
        self.assertEqual(self.github.written, [ENABLED, UPDATED])

    def test_an_answer_that_is_lost_does_not_end_the_wait(self) -> None:
        self.github.refused = {"state": 1, "updatePullRequestBranch": 1}
        self.ends(0)
        self.assertEqual(self.github.written, [ENABLED, UPDATED])

    def test_it_still_updates_a_moment_before_the_end(self) -> None:
        self.ends(0, waited=WAIT - 15)
        self.assertEqual(self.github.written, [ENABLED, UPDATED])

    def test_it_waits_no_more_after_the_end_and_says_so(self) -> None:
        said = self.ends(0, waited=WAIT + 1).stdout
        self.assertIn("::warning::Pull request 7 is still open", said)
        self.assertEqual(self.github.written, [ENABLED])

    def test_the_job_that_runs_it_outlives_the_wait(self) -> None:
        propose = BENCHMARKS.read_text().partition("\n  propose:\n")[2]
        minutes = re.search(r"\n    timeout-minutes: (\d+)\n", propose)
        self.assertGreaterEqual(int(minutes[1]) * 60, WAIT + 2 * 60)

    def test_a_refused_auto_merge_stops_it(self) -> None:
        self.github.refused = {"enablePullRequestAutoMerge": 1}
        said = self.ends(69).stderr
        self.assertIn("refused the auto-merge of pull request 7", said)
        self.assertEqual(self.github.written, [])

    def test_no_token_asks_nothing(self) -> None:
        del self.environment["GH_TOKEN"]
        self.assertIn("GH_TOKEN is missing", self.ends(78).stderr)
        self.assertEqual(self.github.written, [])


class GivingWayTest(Trial):
    def test_a_result_gives_way_to_a_person_and_says_when_it_returns(
        self,
    ) -> None:
        self.github.others = {0: of_a_person()}
        self.assertNotIn("::warning::", self.ends(0).stdout)
        self.assertEqual(self.github.written, [ENABLED, *CLOSED])
        self.assertIn("#445 is up to date", self.github.said[0])
        self.assertIn("opens this result again", self.github.said[0])
        self.assertNotIn("worse", self.github.said[0])
        self.assertEqual(
            self.github.deleted,
            ["/repos/andreaaazo/monad/git/refs/heads%2Fresult"],
        )

    def test_the_comment_carries_what_got_worse(self) -> None:
        self.github.others = {0: of_a_person()}
        self.github.diff += (
            "-| old | b | 1 s | 2 s | worse |\n"
            " | same | b | 1 s | 2 s | worse |\n"
            "+| read | b | 9 s (+2%) | 5 s | worse |\n"
            "+| write | b | 8 s | 4 s | worse |\n"
        )
        self.ends(0)
        self.assertTrue(
            self.github.said[0].endswith(
                "\n\nWhat got worse:\n\n"
                "| Measure | Where | Before | After | |\n"
                "| --- | --- | --- | --- | --- |\n"
                "| read | b | 9 s (+2%) | 5 s | worse |\n"
                "| write | b | 8 s | 4 s | worse |"
            ),
            self.github.said,
        )

    def test_a_lost_diff_sends_to_the_warning_of_the_run(self) -> None:
        self.github.others = {0: of_a_person()}
        self.github.refused = {"diff": 1}
        self.ends(0)
        self.assertIn("GitHub did not say: the run", self.github.said[0])

    def test_it_gives_way_to_a_person_who_comes_later(self) -> None:
        self.github.ends = {3: "MERGED"}
        self.github.others = {1: of_a_person()}
        self.ends(0)
        self.assertEqual(self.github.written, [ENABLED, UPDATED, *CLOSED])

    def test_it_gives_way_only_to_one_up_to_date(self) -> None:
        for state, gives in {
            "BEHIND": False,
            "BLOCKED": True,
            "CLEAN": True,
            "DIRTY": False,
            "HAS_HOOKS": True,
            "UNKNOWN": False,
            "UNSTABLE": True,
        }.items():
            with self.subTest(state=state):
                self.gives_way(of_a_person(mergeStateStatus=state), gives=gives)

    def test_it_gives_way_to_no_bot_no_fork_and_no_draft(self) -> None:
        for other in (
            {"author": {"login": "monad-deps"}},
            {"isCrossRepository": True},
            {"isDraft": True},
        ):
            with self.subTest(**other):
                self.gives_way(of_a_person(**other), gives=False)

    def gives_way(self, other: dict[str, object], *, gives: bool) -> None:
        self.github.written.clear()
        self.github.others = {0: other}
        self.ends(0)
        self.assertEqual(
            self.github.written,
            [ENABLED, *(CLOSED if gives else [UPDATED])],
        )

    def test_a_list_that_is_lost_once_warns_of_nothing(self) -> None:
        self.github.refused = {"pullRequests": 1}
        self.github.ends = {2: "MERGED"}
        self.assertNotIn("::warning::", self.ends(0).stdout)
        self.assertEqual(self.github.written, [ENABLED, UPDATED, UPDATED])

    def test_a_list_that_never_comes_merges_it_and_says_so(self) -> None:
        self.github.refused = {"pullRequests": 9}
        self.github.others = {0: of_a_person()}
        self.assertIn("::warning::GitHub did not list", self.ends(0).stdout)
        self.assertEqual(self.github.written, [ENABLED, UPDATED])

    def test_a_refused_close_says_nothing_until_it_closes(self) -> None:
        self.github.refused = {"closePullRequest": 1}
        self.github.others = {0: of_a_person(), 1: of_a_person()}
        self.github.ends = {3: "MERGED"}
        self.ends(0)
        self.assertEqual(self.github.written, [ENABLED, UPDATED, *CLOSED])

    def test_one_that_merges_after_a_refused_close_gets_no_comment(
        self,
    ) -> None:
        self.github.refused = {"closePullRequest": 1}
        self.github.others = {0: of_a_person()}
        self.ends(0)
        self.assertEqual(self.github.written, [ENABLED, UPDATED])

    def test_a_branch_that_stays_does_not_hide_why_it_closed(self) -> None:
        self.github.refused = {"DELETE": 1}
        self.github.others = {0: of_a_person()}
        self.ends(0)
        self.assertEqual(self.github.written[-1], CLOSED[-1])
        self.assertEqual(len(self.github.said), 1)

    def test_a_refused_comment_is_said_in_the_run(self) -> None:
        self.github.refused = {"addComment": 1}
        self.github.others = {0: of_a_person()}
        self.assertIn(
            "::warning::Pull request 7 closed to give way to #445",
            self.ends(0).stdout,
        )

    def test_a_result_closed_by_a_person_gets_no_comment(self) -> None:
        self.github.ends = {0: "CLOSED"}
        self.github.others = {0: of_a_person()}
        self.ends(0)
        self.assertEqual(self.github.written, [ENABLED])

    def test_main_still_takes_only_a_branch_up_to_date(self) -> None:
        strict = [
            rule["parameters"]["strict_required_status_checks_policy"]
            for ruleset in json.loads(SETTINGS.read_text())["rulesets"]
            if ruleset["name"] == "main-branch"
            for rule in ruleset["rules"]
            if rule["type"] == "required_status_checks"
        ]
        self.assertEqual(
            strict, [True], "no merge starts a check again: drop give_way"
        )


if __name__ == "__main__":
    unittest.main()

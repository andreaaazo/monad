# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import threading
import unittest
from contextlib import suppress
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import ThreadingUnixStreamServer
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
COMMAND = r"(?<![^\s`(])/[a-z][\w-]*(?![\w/-])"
UNLISTED = "GitHub did not list its failed jobs."
BOT = "github-actions"
MAIN = "CI is red on main"
PULL = "CI is red on pull request #9"
GREEN = f"Green again: {RUN}."
BOOT = "VM (slices) (boot)"
HOST = "VM (hosts) (r2d2)"
HOSTS = "VM (hosts)"
CHANGED = {"VM (slices) (true, boot)": True}
KEPT = {"VM (slices) (false, boot)": True}
OTHER = {"Test": True, "VM (slices) (true, ssh)": True}
LOG = """\
2026-12-25T13:16:46.1Z [9.1s] !!! Traceback (most recent call last):
2026-12-25T13:16:46.2Z [9.1s] !!!   File "<string>", line 9, in <module>
2026-12-25T13:16:47.1Z \x1b[1;31m[9.9s] !!! AssertionFailed: `grep it`\x1b[0m\r
2026-12-25T13:16:48.1Z [9.9s] !!!\x20
2026-12-25T13:16:48.2Z [9.9s] machine: the end of the machine
2026-12-25T13:16:49.1Z boot: failed in 277 s
2026-12-25T13:16:49.2Z slice: error: a test in a virtual machine failed
2026-12-25T13:16:49.3Z ##[error]Process completed with exit code 1.
"""
FELL = """

````text
[9.9s] !!! AssertionFailed: `grep it`
boot: failed in 277 s
````"""
OUTSIDE = """\
2026-12-25T13:16:46.1Z curl: (22) The requested URL returned error: 403
2026-12-25T13:16:46.2Z install-mise: error: cannot download: mise
"""
LATE = """\
2026-12-25T13:16:46.1Z [9.1s] machine: waiting for {} to appear on console
2026-12-25T13:16:47.1Z machine # [   13.3] systemd[1]: Started it.
2026-12-25T13:16:48.1Z [900.00s] timeout reached; test terminating...
2026-12-25T13:16:48.2Z [900.00s] machine: waiting for the end
2026-12-25T13:16:49.1Z boot: failed in 901 s
"""
NEAR = """\
2026-12-25T13:16:49.1Z \x1b[2m[820.9s]\x1b[0m (finished: it, in 9 seconds)
2026-12-25T13:16:49.1Z slice: error: {}
2026-12-25T13:16:49.1Z boot: failed in 821 s
2026-12-25T13:16:49.2Z slice: error: a test in a virtual machine failed
"""
TWO = """\
2026-12-25T13:16:41.1Z one
2026-12-25T13:16:41.2Z two
2026-12-25T13:16:42.1Z
2026-12-25T13:16:42.2Z three
2026-12-25T13:16:42.3Z four
2026-12-25T13:16:42.4Z five
2026-12-25T13:16:42.5Z six
2026-12-25T13:16:42.6Z seven
2026-12-25T13:16:42.7Z eight
2026-12-25T13:16:43.1Z monad-boot-seal: error: /dev/vdb1 has no PARTUUID
2026-12-25T13:16:44.1Z Failed to install bootloader
2026-12-25T13:16:45.1Z [  147.267648] reboot: Power down
2026-12-25T13:16:46.1Z [1.0s] start all machines
2026-12-25T13:16:46.2Z r2d2 # [    0.0] Linux version 7.1
2026-12-25T13:16:46.3Z [1.0s] !!! errors.MachineError: r2d2: QEMU exited
2026-12-25T13:16:47.1Z [1.0s] !!! The install of r2d2 failed. Log: here
2026-12-25T13:16:48.1Z r2d2: failed
2026-12-25T13:16:48.2Z nvme-vader-main does not read
2026-12-25T13:16:48.3Z [2.0s] !!! errors.MachineError: vader: QEMU exited
2026-12-25T13:16:48.4Z [2.0s] !!! The install of vader failed. Log: here
2026-12-25T13:16:49.1Z vader: failed
"""
START = """\
2026-12-25T13:16:45.1Z Traceback (most recent call last):
2026-12-25T13:16:45.2Z ValueError: of a build that goes on
2026-12-25T13:16:45.3Z [1.0s] start all machines
2026-12-25T13:16:46.1Z [1.0s] !!! errors.MachineError: r2d2: QEMU exited
2026-12-25T13:16:46.2Z [1.0s] !!! The keys of r2d2 could not be made
2026-12-25T13:16:46.3Z [1.0s] !!!\x20
2026-12-25T13:16:46.4Z [1.0s] cleanup
2026-12-25T13:16:46.5Z additionally exposed symbols:
2026-12-25T13:16:47.1Z r2d2: failed
2026-12-25T13:16:48.1Z [2.0s] !!! errors.MachineError: vader: QEMU exited
2026-12-25T13:16:48.2Z [2.0s] !!! qemu-system-x86_64: Cannot allocate memory
2026-12-25T13:16:48.3Z [2.0s] !!! mv: cannot stat it
2026-12-25T13:16:49.1Z vader: failed
2026-12-25T13:16:50.1Z [3.0s] cleanup
2026-12-25T13:16:50.2Z Traceback (most recent call last):
2026-12-25T13:16:50.3Z   File "<string>", line 9, in log_in
2026-12-25T13:16:50.4Z AssertionError: nobody gets in over SSH
2026-12-25T13:16:50.5Z fast: whole
2026-12-25T13:16:50.6Z
2026-12-25T13:16:50.7Z   large: not whole
2026-12-25T13:16:51.1Z bb8: failed
2026-12-25T13:16:52.1Z c3po # [    0.0] Linux version 7.1
2026-12-25T13:16:53.1Z c3po: failed
"""
SHORT = """\
2026-12-25T13:16:45.1Z these 2 derivations will be built:
2026-12-25T13:16:45.2Z building '/nix/store/it-test-host.drv'...
2026-12-25T13:16:45.3Z building the boot menu
2026-12-25T13:16:45.4Z r2d2 has no disk
2026-12-25T13:16:46.1Z [1.0s] !!! Traceback (most recent call last):
2026-12-25T13:16:46.2Z [1.0s] !!! errors.MachineError: r2d2: QEMU exited
2026-12-25T13:16:46.3Z [1.0s] !!! The install of r2d2 failed. Log: here
2026-12-25T13:16:47.1Z r2d2: failed
2026-12-25T13:16:48.1Z c-3po: passed
2026-12-25T13:16:49.1Z the keys: passed
2026-12-25T13:16:49.2Z main: passed over
2026-12-25T13:16:49.3Z vader has no disk
2026-12-25T13:16:50.1Z [2.0s] !!! The install of vader failed. Log: here
2026-12-25T13:16:51.1Z vader: failed
"""
LONGEST = 65536
BUILD = """\
2026-12-25T13:16:46.1Z error: Cannot build '/nix/store/it.drv'.
2026-12-25T13:16:47.1Z        > --- FAIL: TestReplace (3.36s)
2026-12-25T13:16:48.1Z        >     replace_test.go:154: run() = 1
2026-12-25T13:16:49.1Z        > FAIL
"""
ROOT = SCRIPT.parents[2]
RUNS_THE_TESTS = (
    ".github/actions/setup/action.yml",
    ".github/workflows/ci.yml",
    "Taskfile.yml",
    "mise.lock",
    "mise.toml",
    "monados/Taskfile.yml",
    "monados/scripts/frame.bash",
    "monados/scripts/pinned.bash",
    "monados/scripts/test/host",
    "monados/scripts/test/slice",
    "scripts/ci/raise-open-files",
)
RUNS_NO_TEST = (
    ".github/renovate.json",
    "monados/scripts/test/unit",
    "tools/checks/Taskfile.yml",
)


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


def checks(
    ends: dict[str, bool | str], *, more: bool = False
) -> dict[str, object]:
    nodes: list[dict[str, str]] = [{}]
    nodes += [
        {"conclusion": {True: "SUCCESS", False: "FAILURE"}.get(end, end)}
        | {"name": name}
        for name, end in ends.items()
    ]
    contexts = {"nodes": nodes, "pageInfo": {"hasNextPage": more}}
    return {"statusCheckRollup": {"contexts": contexts}}


def files(path: str, *, more: bool = False) -> dict[str, object]:
    nodes = [{"path": "README.md"}, {"path": path}]
    return {"nodes": nodes, "pageInfo": {"hasNextPage": more}}


def merge(
    number: int,
    pull: dict[str, bool] | None = None,
    main: dict[str, bool | str] | None = None,
    *,
    same: bool = False,
    more: bool = False,
    **known: object,
) -> dict[str, object]:
    tree = {"tree": {"oid": f"tree {number}"}}
    head = tree if same else {"tree": {"oid": "another"}}
    commit = head | (
        {"statusCheckRollup": None} if pull is None else checks(pull, more=more)
    )
    pulls = [
        {
            "commits": {"nodes": [{"commit": commit}]},
            "files": files("monados/README.md"),
            "number": number,
        }
        | known
    ]
    return (
        {
            "abbreviatedOid": f"abc{number}",
            "associatedPullRequests": {"nodes": pulls if number else []},
        }
        | tree
        | ({"statusCheckRollup": None} if main is None else checks(main))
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
        log = isinstance(found, str)
        self.send_header(
            "Content-Type", "text/plain" if log else "application/json"
        )
        if self.next:
            self.send_header("Link", f'<{self.next}>; rel="next"')
        text = str(found) if log else json.dumps(found)
        with suppress(BrokenPipeError):
            self.end_headers()
            self.wfile.write(text.encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(ThreadingUnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.issues = {
            1: Issue("CI is red on main-2"),
            2: Issue("Labels is red on main"),
            3: Issue(MAIN, author="andreaaazo"),
            4: Issue(MAIN, label="ci"),
        }
        self.asked: list[str] = []
        self.closing = threading.Event()
        self.ended: dict[int, str | None] = {}
        self.hides_pulls = False
        self.jobs = [(str(end), end) for end in ENDS]
        self.log = LOG
        self.merges: list[dict[str, object]] = []
        self.silent = ""
        self.refused = ""
        self.written: list[tuple[str, ...]] = []

    def wait(self, asked: str) -> None:
        self.asked.append(asked)
        if self.silent and self.silent in asked:
            self.closing.wait()

    def read(self, address: str) -> object:
        self.wait(address)
        if self.refused and self.refused in address:
            return None
        if address == JOBS:
            return {
                "jobs": [
                    {"conclusion": end, "id": id_, "name": name}
                    for id_, (name, end) in enumerate(self.jobs)
                ]
            }
        if address.startswith(f"/repos/{NAME}/actions/jobs/"):
            return self.log
        path, _, number = urlsplit(address).path.partition("/issues/")
        if number:
            merged = {"merged_at": self.ended.get(int(number))}
            state = "closed" if int(number) in self.ended else "open"
            return {"pull_request": merged, "state": state}
        asked = {k: v[0] for k, v in parse_qs(urlsplit(address).query).items()}
        if path != f"/repos/{NAME}/issues" or asked.pop("per_page") != "100":
            return None
        rest = asked.pop("page", "1") == "2"
        state = asked.pop("state")
        listed = [
            {"number": number, "title": issue.title}
            for number, issue in self.issues.items()
            if (state == "all" or issue.state == state.upper())
            and asked.items()
            <= {
                "creator": issue.author.replace(BOT, f"{BOT}[bot]"),
                "labels": issue.label,
            }.items()
        ]
        return listed[1:] if rest else listed

    def answer(self, query: str, variables: dict[str, Any]) -> object:
        self.wait(query)
        if self.refused and self.refused in query:
            return {"errors": [{"message": "Refused"}]}
        if "history(" in query:
            return self.tell_merges(variables)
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

    def tell_merges(self, variables: dict[str, Any]) -> object:
        asked = {"commit": "abc", "name": "monad", "owner": "andreaaazo"}
        pulls = variables.pop("pulls")
        nodes = [
            {
                name: value
                for name, value in merged.items()
                if pulls or name != "associatedPullRequests"
            }
            for merged in self.merges
        ]
        found = {"history": {"nodes": nodes}} if variables == asked else None
        told: dict[str, object] = {"data": {"repository": {"object": found}}}
        if self.hides_pulls and pulls:
            told["errors"] = [{"message": "Resource not accessible"}]
        return told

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
        for change, state in (
            ("closeIssue", "CLOSED"),
            ("reopenIssue", "OPEN"),
        ):
            if change in query:
                id_ = sent["issueId"]
                self.written.append((change, id_))
                number = int(id_.removeprefix("ISSUE "))
                self.issues[number] = self.issues[number]._replace(state=state)
                return {change: {"issue": {"id": id_}}}
        self.written.append(
            ("createIssue", sent["title"], sent["body"], *sent["labelIds"])
        )
        number = max(6, *self.issues) + 1
        self.issues[number] = Issue(sent["title"])
        issue = {"id": f"ISSUE {number}", "url": ""}
        return {"createIssue": {"issue": issue}}


class Trial(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        work = Path(folder.name).resolve()
        (work / "config.yml").write_text(f"http_unix_socket: {work}/socket\n")
        (work / "bin").mkdir()
        timeout = work / "bin/timeout"
        timeout.write_text(
            "#!/usr/bin/env bash\n"
            "[[ $1 == 60 ]] || exit 1\n"
            '[[ -z ${SILENT} || $* != *"${SILENT}"* ]] || set -- 0.5 "${@:2}"\n'
            f'exec "{shutil.which("timeout")}" "$@"\n'
        )
        timeout.chmod(0o755)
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
            "GITHUB_SHA": "abc",
            "GITHUB_WORKFLOW": "CI",
            "PATH": f"{work}/bin:{os.environ['PATH']}",
        }
        self.github = GitHub(work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)
        self.addCleanup(self.github.closing.set)

    def ends(self, status: int, results: str = "failure", **more: str) -> str:
        ended = subprocess.run(
            [SCRIPT],
            capture_output=True,
            check=False,
            env=self.environment
            | {"RESULTS": results, "SILENT": self.github.silent}
            | more,
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        for entry in self.github.written:
            self.assertNotRegex("\n".join(entry), COMMAND)
        return ended.stdout + ended.stderr


class AlertTest(Trial):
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


class MergesTest(Trial):
    def says(
        self, *merges: dict[str, object], test: str = BOOT, gate: str = "Gate"
    ) -> list[str]:
        self.github.jobs = [(test, "failure"), (gate, "failure")]
        self.github.merges = list(merges)
        self.github.written = []
        self.github.issues[7] = Issue(MAIN)
        self.ends(0)
        _, issue, said = self.github.written[0]
        self.assertEqual(issue, "ISSUE 7")
        first = f"Red again: {RUN}. Failed jobs: {test}, {gate}."
        self.assertEqual(said.split("\n")[:2], [first, ""])
        return said.split("\n")[2:]

    def test_a_red_of_main_names_the_merges_it_covers(self) -> None:
        for last, covered in (
            (merge(3, main={"Gate": True}), "#4, #5: the merges since #3"),
            (merge(3, main={"Gate": False}), "#3, #4, #5: the merges since #2"),
            (merge(3), "#3, #4, #5: the merges since #2"),
            (
                merge(3, pull={"Gate": True}, same=True),
                "#3, #4, #5: the merges since #2",
            ),
            (merge(0), "abc0, #4, #5: the merges since #2"),
        ):
            with self.subTest(covered, last=last):
                old = merge(2, main={"Gate": True, "monadOS Gate": True})
                said = self.says(
                    merge(5, main={"monadOS Gate": True}), merge(4), last, old
                )
                line = f"It covers {covered}, the last green one."
                self.assertEqual(said[0], line)
        self.assertEqual(
            self.says(merge(5), merge(4)),
            [
                "It covers more than 2 merges: none of the last 2 is green.",
                f"- {BOOT}: it passed at none of the last 2 merges.",
            ],
        )

    def test_a_run_that_judged_no_speed_is_not_the_last_green(self) -> None:
        measure = "Benchmark (disks-server) / Measure"
        memory = "Benchmark (memory) / Measure"
        green = {"monadOS Gate": True, measure: True, memory: True}
        for end, last in (("SKIPPED", "#2"), (True, "#3")):
            with self.subTest(end):
                said = self.says(
                    merge(5),
                    merge(4),
                    merge(3, main={**green, "Speed judged": end}),
                    merge(2, main={**green, "Speed judged": True}),
                    test=measure,
                    gate="monadOS Gate",
                )
                self.assertIn(f"the merges since {last}, the last", said[0])
                self.assertIn(f"{measure}: it passed at {last}.", said[1])
        said = self.says(
            merge(5),
            merge(3, main={**green, "Speed judged": "SKIPPED"}),
            test=memory,
            gate="monadOS Gate",
        )
        self.assertIn(f"{memory}: it passed at #3.", said[1])

    def test_a_red_test_names_the_merges_that_changed_it(self) -> None:
        old = merge(1, main={BOOT: True})
        both = merge(2, pull=CHANGED), merge(3, pull=KEPT)
        changed = "Changed since, so each can have broken it:"
        for head, said in (
            (merge(4, pull=CHANGED), f"{changed} #2 first, then #4."),
            (merge(4, pull=KEPT | OTHER), f"{changed} #2 first."),
            (
                merge(4, pull=CHANGED, files=files("Taskfile.yml")),
                f"{changed} #2 first, then #4.",
            ),
            (merge(4), "unknown"),
            (merge(4, pull=OTHER), "unknown"),
            (merge(4, pull=KEPT, more=True), "unknown"),
            (merge(4, pull=KEPT, files=files("a", more=True)), "unknown"),
            (merge(4, pull=KEPT, files=None), "unknown"),
            *(
                (merge(4, pull=KEPT, files=files(path)), "unknown")
                for path in RUNS_THE_TESTS
            ),
            *(
                (merge(4, pull=KEPT, files=files(path)), f"{changed} #2 first.")
                for path in RUNS_NO_TEST
            ),
        ):
            with self.subTest(said, head=head):
                unknown = (
                    "Not known which merge since changed it, so each can have "
                    "broken it: #2 first, then #3, #4."
                )
                told = said.replace("unknown", unknown)
                self.assertEqual(
                    self.says(head, *reversed(both), old)[1:],
                    [f"- {BOOT}: it passed at #1. {told}"],
                )
                self.assertEqual(len(self.github.written), 1)
        for path in RUNS_THE_TESTS + RUNS_NO_TEST:
            self.assertTrue((ROOT / path).is_file(), path)

    def test_a_test_passed_only_where_it_ran(self) -> None:
        for test, last, passed in (
            (BOOT, merge(2, main=CHANGED), "#2"),
            (BOOT, merge(2, pull=CHANGED, same=True), "#2"),
            (BOOT, merge(2, pull=CHANGED), "#1"),
            (BOOT, merge(2, main=KEPT), "#1"),
            (BOOT, merge(2, main={BOOT: False}), "#1"),
            (HOST, merge(2, main={HOSTS: True}), "#2"),
            (HOSTS, merge(2, main={HOST: True}), "#1"),
            (HOSTS, merge(2, main={"VM (hosts) (a)": True}), "#1"),
            ("Tests", merge(2, main={"Test": True}), "#1"),
        ):
            with self.subTest(test, last=last):
                old = merge(1, main=dict.fromkeys((BOOT, HOSTS, "Tests"), True))
                said = self.says(merge(3), last, old, test=test)[1]
                self.assertIn(f"- {test}: it passed at {passed}. ", said)
        host = {"VM (hosts) (false, r2d2)": True, "VM (hosts) (true, a)": True}
        said = self.says(merge(3, pull=host), old, test=HOSTS)[1]
        self.assertIn(
            "Changed since, so each can have broken it: #3 first.", said
        )

    def test_a_test_no_merge_changed_has_an_issue_its_cure_closes(self) -> None:
        merges = merge(3, pull=KEPT), merge(2, main={BOOT: True})
        told = (
            f"- {BOOT}: no merge changed it since it passed at #2. "
            "Intermittent, and counted in an issue of its own: boot."
        )
        self.assertEqual(self.says(*merges)[1:], [told])
        fault = (
            f"\n\nOn 2026-12-25, in {BOOT}, which no merge had changed since "
            f"it passed at #2:{FELL}"
        )
        body = (
            f"boot failed on main, in {RUN}.{fault}\n\nThe fault is in the "
            "test, in the code or in the runner, and to run the job again only "
            f"hides it. What to do for each job: {TABLE}. Each run where it "
            "fails adds a comment: they are the count. A green run does not "
            "close this issue: the pull request with the cure does."
        )
        first = ("createIssue", "boot is intermittent", body, "LABEL red")
        self.assertEqual(self.github.written[1:], [first])
        self.says(*merges, test="VM (slices) (true, boot)")
        again = ("addComment", "ISSUE 8", f"Again, in {RUN}.{fault}")
        self.assertEqual(self.github.written[1:], [again])
        self.github.written = []
        self.ends(0, "success")
        self.assertEqual(self.github.written, closed(7, GREEN))

    def test_a_wrong_cure_opens_the_same_issue_again(self) -> None:
        self.github.issues[8] = Issue("boot is intermittent", state="CLOSED")
        self.says(merge(3, pull=KEPT), merge(2, main={BOOT: True}))
        written = [entry[:2] for entry in self.github.written[1:]]
        again = [("addComment", "ISSUE 8"), ("reopenIssue", "ISSUE 8")]
        self.assertEqual(written, again)
        self.github.issues[8] = Issue("boot is intermittent", state="CLOSED")
        self.github.refused = "reopenIssue"
        self.assertIn("refused to open again issue 8", self.ends(69))

    def test_an_issue_is_of_the_test_that_the_log_names(self) -> None:
        titles = []
        self.github.log = TWO
        for test in (HOSTS, HOST):
            said = self.says(merge(2, main={HOSTS: True}), test=test)[1]
            self.assertIn("in an issue of its own: r2d2, vader.", said)
            titles += [
                entry[1]
                for entry in self.github.written
                if entry[0] == "createIssue"
            ]
        self.assertEqual(
            sorted(titles), ["r2d2 is intermittent", "vader is intermittent"]
        )
        faults = " ".join(entry[-1] for entry in self.github.written[1:])
        r2d2 = (
            "two\nthree\nfour\nfive\nsix\nseven\neight\n"
            "monad-boot-seal: error: /dev/vdb1 has no PARTUUID\n"
            "Failed to install bootloader\n"
            "[  147.267648] reboot: Power down\n"
            "[1.0s] !!! errors.MachineError: r2d2: QEMU exited\n"
            "[1.0s] !!! The install of r2d2 failed. Log: here\n"
            "r2d2: failed\n"
        )
        vader = (
            "nvme-vader-main does not read\n"
            "[2.0s] !!! errors.MachineError: vader: QEMU exited\n"
            "[2.0s] !!! The install of vader failed. Log: here\n"
            "vader: failed\n"
        )
        self.assertIn(f"````text\n{r2d2}````", faults)
        self.assertIn(f"````text\n{vader}````", faults)

    def test_a_short_install_is_told_alone_then_its_error(self) -> None:
        self.github.log = SHORT
        self.says(merge(2, main={HOSTS: True}), test=HOSTS)
        faults = " ".join(entry[2] for entry in self.github.written[1:])
        for fell in (
            """\
building the boot menu
r2d2 has no disk
[1.0s] !!! errors.MachineError: r2d2: QEMU exited
[1.0s] !!! The install of r2d2 failed. Log: here
r2d2: failed
""",
            """\
the keys: passed
main: passed over
vader has no disk
[2.0s] !!! The install of vader failed. Log: here
vader: failed
""",
        ):
            self.assertIn(f"````text\n{fell}````", faults)

    def test_a_machine_that_fails_says_why(self) -> None:
        self.github.log = START
        self.says(merge(2, main={HOSTS: True}), test=HOSTS)
        faults = " ".join(entry[2] for entry in self.github.written[1:])
        for fell in (
            """\
[1.0s] !!! errors.MachineError: r2d2: QEMU exited
[1.0s] !!! The keys of r2d2 could not be made
r2d2: failed
""",
            """\
[2.0s] !!! errors.MachineError: vader: QEMU exited
[2.0s] !!! qemu-system-x86_64: Cannot allocate memory
[2.0s] !!! mv: cannot stat it
vader: failed
""",
            "c3po: failed\n",
            """\
AssertionError: nobody gets in over SSH
fast: whole
  large: not whole
bb8: failed
""",
        ):
            self.assertIn(f"````text\n{fell}````", faults)

    def test_a_long_fault_fits_an_issue(self) -> None:
        at = "2026-12-25T13:16:50.1Z"
        for told in ("", "[9.9s] !!! "):
            long = f"{at} {told}{'word ' * 100}\n" * 200
            self.github.log = (
                f"{at} {told}Traceback (most recent call last):\n"
                f"{at} {told}Error: it says\n{long}"
                f"{at} boot: failed in 9 s\n"
            )
            self.says(merge(3, pull=KEPT), merge(2, main={BOOT: True}))
            body = self.github.written[1][2]
            self.assertIn(f"{told}Error: it says\n{told}word word", body)
            self.assertIn("\nboot: failed in 9 s\n", body)
            self.assertLess(len(body), LONGEST // 3)

    def test_two_faults_of_a_test_read_differently(self) -> None:
        for wait in ("a passphrase", "a login"):
            self.github.log = LATE.format(wait)
            self.says(merge(3, pull=KEPT), merge(2, main={BOOT: True}))
            fell = (
                f"[9.1s] machine: waiting for {wait} to appear on console\n"
                "[900.00s] timeout reached; test terminating...\n"
                "boot: failed in 901 s\n"
            )
            self.assertIn(f"````text\n{fell}````", self.github.written[1][2])

    def test_a_test_too_near_its_limit_is_not_intermittent(self) -> None:
        since = f"- {BOOT}: no merge changed it since it passed at #2. "
        ssh = "Intermittent, and counted in an issue of its own: ssh. "
        merges = merge(3, pull=KEPT), merge(2, main={BOOT: True})
        slow = "the test passed, but in 821 s, over nine tenths of its limit"
        lost = "the seconds of a test that passed are not in: /tmp/a/boot.log"
        for why in (slow, lost):
            near = NEAR.format(why)
            both = LOG.replace("boot:", "ssh:") + near
            for log, other, issues in (
                (near, "", []),
                (both, ssh, ["ssh is intermittent"]),
            ):
                told = f"{since}{other}Not intermittent, boot: {why}."
                with self.subTest(told):
                    self.github.log = log
                    self.github.issues.pop(8, None)
                    self.assertEqual(self.says(*merges)[1:], [told])
                    opened = [entry[1] for entry in self.github.written[1:]]
                    self.assertEqual(opened, issues)

    def test_each_job_tells_only_its_own_test_near_its_limit(self) -> None:
        ssh = "VM (slices) (ssh)"
        self.github.log = NEAR.format("the test passed, but late")
        self.github.jobs = [(BOOT, "failure"), (ssh, "failure")]
        self.github.jobs.append(("Gate", "failure"))
        self.github.merges = [merge(2, main={BOOT: True, ssh: True})]
        self.ends(0)
        ((_, _, said, _),) = self.github.written
        self.assertEqual(said.count("Not intermittent, boot: "), 2)

    def test_a_unit_test_of_the_build_has_the_issue(self) -> None:
        self.github.log = BUILD
        ssh = "VM (slices) (ssh)"
        self.github.jobs = [(BOOT, "failure"), (ssh, "failure")]
        self.github.jobs.append(("Gate", "failure"))
        self.github.merges = [merge(2, main={BOOT: True, ssh: True})]
        self.ends(0)
        _, (_, title, body, _) = self.github.written
        self.assertEqual(title, "TestReplace is intermittent")
        fell = (
            "--- FAIL: TestReplace (3.36s)\n    replace_test.go:154: run() = 1"
        )
        self.assertEqual(body.count(f"````text\n{fell}\n````"), 2)
        for test in (BOOT, ssh):
            self.assertIn(f"in {test}, which no merge had changed", body)

    def test_a_fault_from_outside_is_not_put_on_the_test(self) -> None:
        merges = merge(3, pull=KEPT), merge(2, main={BOOT: True})
        told = f"- {BOOT}: no merge changed it since it passed at #2"
        outside = "its log names no test that failed: it can be the build"
        hidden = "GitHub did not show its log: why it failed is not known."
        for log, refused, silent, why in (
            (OUTSIDE, "", "", f"and {outside}, the runner or the network."),
            (LOG, "/logs", "", f"but {hidden}"),
            (LOG, "", "/logs", f"but {hidden}"),
        ):
            with self.subTest(why, silent=silent):
                self.github.log = log
                self.github.refused = refused
                self.github.silent = silent
                self.assertEqual(self.says(*merges)[1:], [f"{told}, {why}"])
                self.assertEqual(len(self.github.written), 1)
        self.github.log = LOG.replace("!!!", "...")
        self.github.silent = ""
        self.says(*merges)
        fell = "\n\n````text\nboot: failed in 277 s\n````"
        self.assertIn(fell, self.github.written[1][2])

    def test_a_github_that_hangs_is_waited_for_once(self) -> None:
        jobs = [(f"VM (slices) ({name})", "failure") for name in "abc"]
        self.github.jobs = [*jobs, ("Gate", "failure")]
        self.github.merges = [merge(2, main={name: True for name, _ in jobs})]
        for refused, silent, times in (("", "/logs", 1), ("/logs", "", 3)):
            with self.subTest(silent):
                self.github.asked = []
                self.github.refused = refused
                self.github.silent = silent
                self.ends(0)
                asked = [one for one in self.github.asked if "/logs" in one]
                self.assertEqual(len(asked), times)
                said = self.github.written[-1][2]
                self.assertEqual(said.count("did not show its log"), 3)

    def test_merges_whose_pull_requests_are_hidden_are_all_named(self) -> None:
        self.github.hides_pulls = True
        old = merge(2, main={"Gate": True, BOOT: True})
        self.assertEqual(
            self.says(merge(4, pull=KEPT), merge(3, pull=KEPT), old),
            [
                (
                    "It covers abc3, abc4: the merges since abc2, the last "
                    "green one."
                ),
                (
                    f"- {BOOT}: it passed at abc2. Not known which merge since "
                    "changed it, so each can have broken it: abc3 first, then "
                    "abc4."
                ),
            ],
        )

    def test_a_red_is_told_when_github_hides_its_merges(self) -> None:
        unread = (
            "GitHub did not say which merges it covers: each since the last "
            "green run can have broken it."
        )
        for refused, silent in (("history(", ""), ("", "history(")):
            with self.subTest(refused):
                self.github.refused = refused
                self.github.silent = silent
                self.assertEqual(
                    self.says(merge(3)),
                    [unread],
                )

    def test_only_a_gate_of_main_covers_merges(self) -> None:
        self.github.merges = [merge(3)]
        self.ends(0)
        self.github.jobs = [("Gate", "failure")]
        self.ends(0, GITHUB_REF="refs/pull/9/merge")
        gate = "Failed jobs: Gate."
        self.assertEqual(
            self.github.written,
            [opened("main"), opened("pull request #9", gate)],
        )

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import re
import shutil
import subprocess
import threading
import unittest
from copy import deepcopy
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import ThreadingMixIn, UnixStreamServer
from tempfile import TemporaryDirectory
from typing import Any, override
from urllib.parse import unquote

ROOT = Path(__file__).resolve().parents[1]
FILES = (".github/settings.json", "mise.lock", "mise.toml", "scripts/settings")
MERGE = re.compile(r"allow_(?!forking)|delete_")
SECRET = {
    "actions_policies": "sees the Actions policies",
    "repository": "sees the merge settings",
    "rulesets": "sees the bypass lists of the rulesets",
}


def marked(value: object, path: str = "") -> object:
    if isinstance(value, dict):
        return {key: marked(one, f"{path}.{key}") for key, one in value.items()}
    if isinstance(value, list):
        return [marked(one, f"{path}.{at}") for at, one in enumerate(value)]
    return f"changed{path}"


def answers(has: dict[str, Any]) -> dict[str, object]:
    approval = has["actions"]["fork_pr_contributor_approval"]
    reporting = has["private_vulnerability_reporting"]
    policies, rulesets = has["actions_policies"], has["rulesets"]
    squash = {k: v for k, v in has["repository"].items() if "squash_m" in k}
    owner = "allow_merge_commit" in has["repository"]
    found: dict[str, object] = {
        "": {
            key: value
            for key, value in has["repository"].items()
            if owner or key not in squash
        },
        "graphql": {"data": {"repository": squash}},
        "actions/permissions": has["actions"],
        "actions/permissions/fork-pr-contributor-approval": {
            "approval_policy": approval
        },
        "actions/permissions/workflow": {},
        "actions/variables": {"variables": has["variables"]},
        "environments": {"environments": has["environments"]},
        "immutable-releases": has["immutable_releases"],
        "labels": has["labels"],
        "private-vulnerability-reporting": {"enabled": reporting},
        "rulesets": [{"id": at} for at in range(len(rulesets))],
    }
    found |= {f"rulesets/{at}": one for at, one in enumerate(rulesets)}
    found |= {
        f"environments/{one['name']}/deployment-branch-policies": {
            "branch_policies": one["branch_policies"]
        }
        for one in has["environments"]
    }
    if policies:
        ids = [{"id": at} for at in range(len(policies))]
        found["actions/policies"] = {"policies": ids}
    found |= {f"actions/policies/{at}": one for at, one in enumerate(policies)}
    if has["vulnerability_alerts"] is True:
        found["vulnerability-alerts"] = HTTPStatus.NO_CONTENT
    return found


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        path = unquote(self.path.partition("?")[0])
        name, _, asked = path.removeprefix("/repos/trial/").partition("/")
        self.answer(name, asked)

    def do_POST(self) -> None:
        sent = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.answer(str(sent["variables"]["name"]), self.path.strip("/"))

    def answer(self, name: str, asked: str) -> None:
        found = self.server.repositories[int(name)].get(
            asked, HTTPStatus.NOT_FOUND
        )
        alone = isinstance(found, HTTPStatus)
        self.send_response(found if alone else HTTPStatus.OK)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        if not alone:
            self.wfile.write(json.dumps(found).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(ThreadingMixIn, UnixStreamServer):
    daemon_threads = True

    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.repositories: list[dict[str, object]] = []


class SettingsTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        for name in FILES:
            file = self.work / name
            file.parent.mkdir(exist_ok=True)
            shutil.copy(ROOT / name, file)
        self.recorded = json.loads((ROOT / FILES[0]).read_text())
        (self.work / "config.yml").write_text(
            f"http_unix_socket: {self.work}/socket\n"
        )
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GH_")
        } | {
            "GH_CONFIG_DIR": str(self.work),
            "GH_TELEMETRY": "false",
            "GH_TOKEN": "a token of the trial",
            "MISE_TRUSTED_CONFIG_PATHS": str(self.work),
        }
        self.github = GitHub(self.work / "socket")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def only_reads(self) -> dict[str, Any]:
        seen = deepcopy(self.recorded)
        seen["actions_policies"] = []
        for key in filter(MERGE.match, self.recorded["repository"]):
            del seen["repository"][key]
        for ruleset in seen["rulesets"]:
            del ruleset["bypass_actors"]
        return seen

    def check(
        self, *options: str, has: dict[str, Any], lost: str | None = None
    ) -> subprocess.Popen[str]:
        found = answers(has)
        if lost is not None:
            found[lost] = HTTPStatus.INTERNAL_SERVER_ERROR
        self.github.repositories.append(found)
        name = f"trial/{len(self.github.repositories) - 1}"
        return subprocess.Popen(
            [self.work / "scripts/settings", "--check", *options],
            env=self.environment | {"GH_REPO": name},
            stderr=subprocess.STDOUT,
            stdout=subprocess.PIPE,
            text=True,
        )

    def as_app(
        self, lost: str | None = None, **changed: object
    ) -> subprocess.Popen[str]:
        has = self.only_reads() | changed
        return self.check("--read-only", has=has, lost=lost)

    def ends(self, status: int, run: subprocess.Popen[str]) -> str:
        said, _ = run.communicate(timeout=30)
        self.assertEqual(run.returncode, status, said)
        return said

    def test_the_settings_of_the_file_are_no_change(self) -> None:
        for run in (self.check(has=self.recorded), self.as_app()):
            self.ends(0, run)

    def test_each_setting_that_changed_is_shown(self) -> None:
        owner, app = marked(self.recorded), marked(self.only_reads())
        runs = ((owner, self.check(has=owner)), (app, self.as_app(**app)))
        for has, run in runs:
            said = self.ends(1, run)
            self.assertIn('+  "vulnerability_alerts": false', said)
            has["vulnerability_alerts"] = False
            shown = "".join(re.findall(r"^\+.*", said, re.MULTILINE))
            for setting in re.findall(r'"changed.*?"', json.dumps(has)):
                self.assertIn(setting, shown)

    def test_a_token_that_sees_too_much_is_refused(self) -> None:
        for run, message in [
            (self.as_app(**{key: self.recorded[key]}), message)
            for key, message in SECRET.items()
        ]:
            self.assertIn(message, self.ends(65, run))

    def test_an_answer_that_is_lost_is_red(self) -> None:
        for lost in (
            *("", "actions/policies"),
            *("graphql", "vulnerability-alerts"),
        ):
            with self.subTest(lost):
                self.ends(69, self.as_app(lost=lost))
        for lost in ("visibility", "squash_merge_commit_title"):
            has = self.only_reads()
            del has["repository"][lost]
            said = self.ends(65, self.check("--read-only", has=has))
            self.assertIn(f"settings of the repository: {lost}:", said)

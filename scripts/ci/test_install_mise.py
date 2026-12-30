# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import re
import shutil
import subprocess
import unittest
from hashlib import sha256
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import UnixStreamServer
from tempfile import TemporaryDirectory
from threading import Thread
from typing import NamedTuple, override

SCRIPT = Path(__file__).resolve().parent / "install-mise"
MISE = b"#!/bin/sh\necho mise\n"
OTHER = b"another"
RETRIES = 6
ASSETS = "release-assets.githubusercontent.com"
OPTIONS = (
    "--fail --silent --show-error --location "
    "--proto =https --proto-redir =https "
    "--connect-timeout 10 --speed-time 10 "
    f"--retry {RETRIES} --retry-all-errors --retry-max-time 120 "
    "--write-out %{http_code} from %{urle.host}, retries: %{num_retries} "
    "--output"
)
CURL = """#!/usr/bin/env bash
echo "$*" >>'{work}/asked'
url=${{!#}}
exec '{curl}' "${{@:1:$#-1}}" --proto =http --proto-redir =http --noproxy '*' \\
  --retry-delay 0.01 --speed-time 1 --unix-socket '{work}/github' \\
  "http${{url#https}}"
"""


class Reply(NamedTuple):
    status: int
    body: bytes = b""
    wait: str = "0"
    stalls: bool = False


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        if self.headers["Host"] == "github.com":
            self.send_response(302)
            self.send_header("Content-Length", "0")
            self.send_header("Location", f"http://{ASSETS}{self.path}")
            self.end_headers()
            return
        reply = self.server.next()
        self.send_response(reply.status)
        self.send_header("Content-Length", str(len(reply.body) + reply.stalls))
        self.send_header("Retry-After", reply.wait)
        self.end_headers()
        if reply.body:
            self.wfile.write(reply.body)
        if reply.stalls:
            self.rfile.read(1)

    @override
    def log_message(self, format: str, *args: object) -> None:
        pass


class GitHub(UnixStreamServer):
    asked = 0
    replies: tuple[Reply, ...] = (Reply(200, MISE),)

    def next(self) -> Reply:
        self.asked += 1
        return self.replies[min(self.asked, len(self.replies)) - 1]


class InstallMiseTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.target = self.work / "bin"
        self.target.mkdir()
        self.github = GitHub(str(self.work / "github"), Answer)
        self.addCleanup(self.github.server_close)
        Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.shutdown)
        curl = shutil.which("curl")
        self.program("curl", CURL.format(curl=curl, work=self.work))
        text = SCRIPT.read_text()
        (pin,) = re.findall(r"RELEASE_SHA256=(\w{64})\n", text)
        self.pinned = self.program(
            "install-mise", text.replace(pin, sha256(MISE).hexdigest())
        )
        (tag,) = re.findall(r"RELEASE_TAG=(\S+)", text)
        self.url = (
            "https://github.com/jdx/mise/releases/download/"
            f"{tag}/mise-{tag}-linux-x64-musl"
        )

    def program(self, name: str, text: str) -> Path:
        file = self.work / name
        file.write_text(text)
        file.chmod(0o755)
        return file

    def ends(self, status: int, script: Path) -> str:
        ended = subprocess.run(
            [script, self.target],
            capture_output=True,
            check=False,
            env=os.environ | {"PATH": f"{self.work}:{os.environ['PATH']}"},
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        return ended.stderr

    def installed(self) -> dict[str, bytes]:
        return {file.name: file.read_bytes() for file in self.target.iterdir()}

    def test_it_installs_the_pinned_release_once(self) -> None:
        for _ in range(2):
            self.ends(0, self.pinned)
            self.assertEqual(self.installed(), {"mise": MISE})
            self.assertTrue(os.access(self.target / "mise", os.X_OK))
        (asked,) = (self.work / "asked").read_text().splitlines()
        options, _, url = asked.rsplit(" ", 2)
        self.assertEqual((options, url), (OPTIONS, self.url))

    def test_other_bytes_are_refused_and_leave_nothing(self) -> None:
        self.assertIn("sha256 mismatch", self.ends(65, SCRIPT))
        self.assertEqual(self.installed(), {})

    def test_other_bytes_already_there_are_replaced(self) -> None:
        (self.target / "mise").write_bytes(OTHER)
        (self.target / "mise").chmod(0o755)
        self.assertIn("sha256 mismatch", self.ends(65, SCRIPT))
        self.assertEqual(self.installed(), {"mise": OTHER})
        self.ends(0, self.pinned)
        self.assertEqual(self.installed(), {"mise": MISE})

    def test_a_refusal_that_passes_is_tried_again(self) -> None:
        self.github.replies = (Reply(403), Reply(503), Reply(200, MISE))
        self.ends(0, self.pinned)
        self.assertEqual(self.github.asked, 3)
        self.assertEqual(self.installed(), {"mise": MISE})

    def test_a_download_that_stands_still_is_tried_again(self) -> None:
        self.github.replies = (Reply(200, b"#", stalls=True), Reply(200, MISE))
        self.ends(0, self.pinned)
        self.assertEqual(self.github.asked, 2)
        self.assertEqual(self.installed(), {"mise": MISE})

    def test_a_refusal_that_lasts_fails_and_says_why(self) -> None:
        self.github.replies = (Reply(403),)
        self.assertIn(
            f"cannot download: {self.url}: curl exit 22, status 403 from "
            f"{ASSETS}, retries: {RETRIES}\n",
            self.ends(69, self.pinned),
        )
        self.assertEqual(self.github.asked, RETRIES + 1)
        self.assertEqual(self.installed(), {})

    def test_a_refusal_with_a_long_wait_is_no_file(self) -> None:
        self.github.replies = (Reply(429, wait="3600"),)
        said = self.ends(69, self.pinned)
        self.assertIn(f", status 429 from {ASSETS}, retries: 0\n", said)
        self.assertEqual(self.github.asked, 1)
        self.assertEqual(self.installed(), {})

    def test_other_bytes_after_a_refusal_are_never_tried_again(self) -> None:
        self.github.replies = (Reply(403), Reply(200, OTHER))
        self.assertIn("sha256 mismatch", self.ends(65, self.pinned))
        self.assertEqual(self.github.asked, 2)
        self.assertEqual(self.installed(), {})

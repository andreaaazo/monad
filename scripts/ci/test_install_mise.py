# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import re
import subprocess
import unittest
from hashlib import sha256
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPT = Path(__file__).resolve().parent / "install-mise"
MISE = b"#!/bin/sh\necho mise\n"
SECURE = "--proto =https --proto-redir =https"
CURL = """#!/usr/bin/env bash
echo "$*" >>'{work}/asked'
while [[ ${{1}} != --output ]]; do shift; done
cp '{work}/release' "${{2}}"
"""


class InstallMiseTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        (self.work / "release").write_bytes(MISE)
        self.target = self.work / "bin"
        self.target.mkdir()
        self.program("curl", CURL.format(work=self.work))
        text = SCRIPT.read_text()
        (pin,) = re.findall(r"RELEASE_SHA256=(\w{64})\n", text)
        self.pinned = self.program(
            "install-mise", text.replace(pin, sha256(MISE).hexdigest())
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
        (tag,) = re.findall(r"RELEASE_TAG=(\S+)", SCRIPT.read_text())
        (asked,) = (self.work / "asked").read_text().splitlines()
        self.assertIn(SECURE, asked)
        self.assertEqual(
            asked.split()[-1],
            "https://github.com/jdx/mise/releases/download/"
            f"{tag}/mise-{tag}-linux-x64-musl",
        )

    def test_other_bytes_are_refused_and_leave_nothing(self) -> None:
        self.assertIn("sha256 mismatch", self.ends(65, SCRIPT))
        self.assertEqual(self.installed(), {})

    def test_other_bytes_already_there_are_replaced(self) -> None:
        (self.target / "mise").write_bytes(b"another")
        (self.target / "mise").chmod(0o755)
        self.assertIn("sha256 mismatch", self.ends(65, SCRIPT))
        self.assertEqual(self.installed(), {"mise": b"another"})
        self.ends(0, self.pinned)
        self.assertEqual(self.installed(), {"mise": MISE})

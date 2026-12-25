# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import tomllib
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPT = Path(__file__).resolve().parent / "check"
MODULE = SCRIPT.parents[2]
INSTALL_MISE = MODULE.parents[1] / "scripts/ci/install-mise"
RAW = "https://raw.githubusercontent.com"
PROXIES = ("ALL_PROXY", "HTTPS_PROXY", "HTTP_PROXY")
OFFLINE = {
    **dict.fromkeys(PROXIES, "http://127.0.0.1:9"),
    **dict.fromkeys(map(str.lower, PROXIES), "http://127.0.0.1:9"),
    "NO_PROXY": "",
    "no_proxy": "",
}
MISE = ('[tools]\njq = "1.8.2"\n', "lockfiles = true\n")
RUFF = ("line-length = 80\n", "line-lenght = 80\n")
FILES = {
    ".mise.toml": MISE,
    ".ruff.toml": RUFF,
    "mise.toml": MISE,
    "ruff.toml": RUFF,
}


class CheckTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.empty = str(Path(folder.name) / "cache")
        self.repo = Path(folder.name) / "repo"
        self.environment = {
            **{
                name: value
                for name, value in os.environ.items()
                if not name.startswith(("GIT_", "TOMBI_"))
            },
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "XDG_CONFIG_HOME": "/dev/null",
        }
        git = shutil.which("git")
        self.assertIsNotNone(git, "git not found in PATH")
        subprocess.run(
            [git, "init", "--quiet", self.repo],
            check=True,
            env=self.environment,
        )

    def ends(self, status: int, name: str, text: str, **more: str) -> str:
        file = self.repo / name
        file.write_text(text)
        ended = subprocess.run(
            [SCRIPT, "."],
            capture_output=True,
            check=False,
            cwd=self.repo,
            env=self.environment | more,
            text=True,
        )
        file.unlink()
        said = ended.stdout + ended.stderr
        self.assertEqual(ended.returncode, status, said)
        return said

    def test_a_key_its_schema_lacks_is_refused_with_no_network_too(
        self,
    ) -> None:
        for network in ({}, OFFLINE):
            for name, (good, bad) in FILES.items():
                with self.subTest(name, network=network):
                    self.ends(0, name, good, **network)
                    said = self.ends(1, name, bad, **network)
                    self.assertIn(bad.split()[0], said)

    def test_a_schema_that_is_missing_is_red(self) -> None:
        for name, (good, _) in FILES.items():
            with self.subTest(name):
                said = self.ends(
                    69, name, good, **OFFLINE, XDG_CACHE_HOME=self.empty
                )
                self.assertIn("says nothing of your files: run it", said)

    def test_each_schema_is_that_of_the_pinned_tool(self) -> None:
        mise = subprocess.run(
            [INSTALL_MISE, "--print-version"],
            check=True,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout.strip()
        pins = tomllib.loads((MODULE / "mise.toml").read_text())["tools"]
        config = tomllib.loads((MODULE / "config/toml/tombi.toml").read_text())
        self.assertEqual(
            config["schema"]["catalog"],
            {"paths": ["tombi://www.schemastore.org/api/json/catalog.json"]},
        )
        self.assertEqual(
            [schema["path"] for schema in config["schemas"]],
            [
                f"{RAW}/jdx/mise/v{mise}/schema/mise.json",
                f"{RAW}/astral-sh/ruff/{pins['ruff']}/ruff.schema.json",
            ],
        )


if __name__ == "__main__":
    unittest.main()

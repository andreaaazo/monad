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

SCRIPTS = Path(__file__).resolve().parent
MODULE = SCRIPTS.parents[1]
INSTALL_MISE = MODULE.parents[1] / "scripts/ci/install-mise"
RAW = "https://raw.githubusercontent.com"
MISE_URL = RAW + "/jdx/mise/v{{ version }}/schema/mise.json"
RUFF_URL = RAW + "/astral-sh/ruff/{{ version }}/ruff.schema.json"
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
FORMAT = ("fmt", "--check")
LINT = ("lint",)


class CheckTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.data = Path(folder.name) / "data"
        self.repo = Path(folder.name) / "repo"
        self.temporary = Path(folder.name) / "tmp"
        self.temporary.mkdir()
        self.environment = {
            **{
                name: value
                for name, value in os.environ.items()
                if not name.startswith(("GIT_", "MISE_CACHE", "TOMBI_"))
            },
            **OFFLINE,
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "XDG_CACHE_HOME": str(Path(folder.name) / "cache"),
            "TMPDIR": str(self.temporary),
            "XDG_CONFIG_HOME": "/dev/null",
        }
        git = shutil.which("git")
        self.assertIsNotNone(git, "git not found in PATH")
        subprocess.run(
            [git, "init", "--quiet", self.repo],
            check=True,
            env=self.environment,
        )

    def ends(
        self,
        status: int,
        command: tuple[str, ...],
        name: str,
        text: str,
        **more: str,
    ) -> str:
        file = self.repo / name
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text)
        script, *options = command
        ended = subprocess.run(
            [SCRIPTS / script, *options, "."],
            capture_output=True,
            check=False,
            cwd=self.repo,
            env=self.environment | more,
            text=True,
        )
        file.unlink()
        said = ended.stdout + ended.stderr
        self.assertEqual(ended.returncode, status, said)
        self.assertEqual(list(self.temporary.iterdir()), [])
        return said

    def installed(self, tool: str) -> Path:
        mise = shutil.which("mise")
        self.assertIsNotNone(mise, "mise not found in PATH")
        return Path(
            subprocess.run(
                [mise, "-C", SCRIPTS, "where", tool],
                check=True,
                stdout=subprocess.PIPE,
                text=True,
            ).stdout.strip()
        )

    def test_with_no_network_and_no_cache_only_a_right_file_passes(
        self,
    ) -> None:
        for name, (good, bad) in FILES.items():
            with self.subTest(name):
                self.ends(0, FORMAT, name, good)
                self.ends(1, FORMAT, name, good.replace(" = ", "="))
                self.ends(0, LINT, name, good)
                self.assertIn(bad.split()[0], self.ends(1, LINT, name, bad))

    def test_the_lockfiles_of_mise_are_left_out(self) -> None:
        for name in (".mise/locks/a.toml", "b/.mise/locks/a.toml"):
            for command in (FORMAT, LINT):
                with self.subTest(name, command=command):
                    self.assertIn("no TOML", self.ends(0, command, name, "a="))

    def test_a_schema_that_is_missing_is_red(self) -> None:
        for schema, name in (("mise", "mise.toml"), ("ruff", "ruff.toml")):
            tool = f"http:{schema}-schema"
            left_out = self.installed(tool).parent
            installs = self.data / schema / "installs"
            installs.mkdir(parents=True)
            for other in left_out.parent.iterdir():
                if other != left_out:
                    (installs / other.name).symlink_to(other)
            for command in (FORMAT, LINT):
                with self.subTest(schema, command=command):
                    said = self.ends(
                        69,
                        command,
                        name,
                        FILES[name][0],
                        MISE_DATA_DIR=str(installs.parent),
                    )
                    self.assertIn(
                        f"{tool} is not pinned or not installed, run task"
                        " bootstrap",
                        said,
                    )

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
            {name: pins[name] for name in pins if name.endswith("-schema")},
            {
                "http:mise-schema": {"version": mise, "url": MISE_URL},
                "http:ruff-schema": {"version": pins["ruff"], "url": RUFF_URL},
            },
        )
        self.assertEqual(
            config["schema"]["catalog"],
            {"paths": ["tombi://www.schemastore.org/api/json/catalog.json"]},
        )
        self.assertEqual(
            config["schemas"],
            [
                {
                    "path": "mise-schema/mise.json",
                    "include": [".mise.toml", "mise.toml"],
                },
                {
                    "path": "ruff-schema/ruff.schema.json",
                    "include": [".ruff.toml", "ruff.toml"],
                },
            ],
        )


if __name__ == "__main__":
    unittest.main()

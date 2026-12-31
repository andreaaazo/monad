# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests that no script asks the network for a name its lock pins."""

import os
import re
import shlex
import shutil
import subprocess
import unittest
from collections import defaultdict
from pathlib import Path
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[2]
FLAGS = re.compile(r"^readonly -a NIX_FLAGS=\((.+)\)$", re.MULTILINE)
NAMED = "nixpkgs#"
SHARED = {
    f"{module}/scripts/pinned.bash" for module in ("monados", "tools/checks")
}
PRINTS = "monados/scripts/secrets/sync"
PRINTED = re.compile(
    r"^  sudo .*nix shell nixpkgs#\w+ --command .+$", re.MULTILINE
)
NO_NETWORK = {
    f"{protocol}_{name}": "http://127.0.0.1:9"
    for protocol in ("http", "https")
    for name in ("proxy", "PROXY")
}


class AskingNoRegistry(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.write("pinned", '{ outputs = _: { answer = "pinned"; }; }')
        self.write(
            "module",
            f'{{ inputs.nixpkgs.url = "path:{self.work}/pinned";'
            " outputs = _: { }; }",
        )
        git = str(shutil.which("git"))
        named = subprocess.run(
            [git, "-C", ROOT, "grep", "-lzI", "--untracked", NAMED],
            check=True,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout
        self.scripts = {
            name: text
            for name in named.split("\0")[:-1]
            if not name.endswith(".py")
            and (text := (ROOT / name).read_text("utf-8"))
            and (name.endswith(".bash") or text.startswith("#!"))
        }

    def write(self, name: str, flake: str) -> None:
        (self.work / name).mkdir()
        (self.work / name / "flake.nix").write_text(flake, encoding="utf-8")

    def test_one_text_alone_names_what_is_pinned(self) -> None:
        self.assertLessEqual(SHARED, self.scripts.keys())
        for name, text in self.scripts.items():
            with self.subTest(name):
                run = PRINTED.sub("", text) if name == PRINTS else text
                self.assertEqual(int(name in SHARED), run.count(NAMED))

    def test_the_flags_find_a_pinned_name_with_no_network(self) -> None:
        users = defaultdict(list)
        for name, text in self.scripts.items():
            for flags in FLAGS.findall(text):
                users[flags].append(name)
        self.assertTrue(users)
        for number, (flags, names) in enumerate(users.items()):
            with self.subTest(flags, scripts=names):
                done = subprocess.run(
                    [
                        str(shutil.which("nix")),
                        *shlex.split(flags),
                        "eval",
                        "--raw",
                        "--inputs-from",
                        f"path:{self.work}/module",
                        "nixpkgs#answer",
                    ],
                    check=False,
                    capture_output=True,
                    text=True,
                    env=os.environ
                    | NO_NETWORK
                    | {
                        "NIX_CONFIG": "",
                        "NIX_CONF_DIR": str(self.work),
                        "XDG_CACHE_HOME": str(self.work / f"cache-{number}"),
                        "XDG_CONFIG_HOME": str(self.work),
                    },
                )
                self.assertEqual("pinned", done.stdout, done.stderr)


if __name__ == "__main__":
    unittest.main()

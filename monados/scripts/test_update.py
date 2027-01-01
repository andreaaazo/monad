# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests that an input of flake.lock moves only once its release age ended."""

import json
import os
import re
import shutil
import subprocess
import threading
import unittest
from datetime import UTC, datetime, timedelta
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from socketserver import ThreadingUnixStreamServer
from tempfile import TemporaryDirectory
from typing import NamedTuple, override
from urllib.parse import parse_qsl, urlsplit

ROOT = Path(__file__).resolve().parents[2]
COPIED = (
    ".github/renovate.json",
    "monados/flake.nix",
    "monados/scripts/frame.bash",
    "monados/scripts/pinned.bash",
    "monados/scripts/update",
)
API = {"Accept": "application/vnd.github+json", "Host": "api.github.com"}
READS = "a token of the trial"
CURL = """#!/usr/bin/env bash
echo "$*" >'{work}/curl'
url=${{!#}}
exec '{curl}' "${{@:1:$#-1}}" --proto =http --proto-redir =http --noproxy '*' \\
  --retry 0 --unix-socket '{work}/github' "http${{url#https}}"
"""
NIX = """#!/usr/bin/env bash
case " $* " in
  *' build '*) echo '{work}/pinned' ;;
  *' eval '*) exec '{nix}' "$@" ;;
  *)
    printf '%s\\n' "${{0%/bin/nix}}" "${{NIX_CONFIG-}}" "$@" >'{work}/asked'
    exit "${{STATUS}}"
    ;;
esac
"""
DAY = 24 * 60
AGED = 7 * DAY + 1
YOUNG = 7 * DAY - 1


def commit(number: int) -> str:
    return f"{number:040x}"


OLD, LOCKED, RIPE, NEW, OTHER = map(commit, range(1, 6))


class Case(NamedTuple):
    pushes: tuple[tuple[int, str], ...]
    lines: tuple[tuple[str, ...], ...] = ((OLD, LOCKED, RIPE, NEW),)
    moves: bool = False
    held: str = "no newer commit is old enough"
    why: str | None = None
    branch: str = "main"
    message: str = 'feat: a button, Revert "a"'
    more: int = 0


NEWEST = (1, NEW)
MOVES = Case(
    (NEWEST, (YOUNG, NEW), (AGED, RIPE), (30 * DAY, LOCKED)), moves=True
)
STAYS = MOVES._replace(moves=False)
CASES = {
    "the push whose age ended, and not a newer one": MOVES,
    "the newest push, when its age ended": Case(
        ((AGED, RIPE), (30 * DAY, LOCKED)), moves=True
    ),
    "nothing, a minute before the age ends": Case(
        ((YOUNG, RIPE), (AGED, LOCKED))
    ),
    "nothing older than the locked commit": Case(
        (NEWEST, (DAY, LOCKED), (AGED, OLD))
    ),
    "nothing that the branch gave back": STAYS._replace(
        lines=((OLD, LOCKED, RIPE), (OLD, LOCKED, NEW)),
        held=f"main no longer holds {RIPE}",
    ),
    "nothing that a commit reverted": STAYS._replace(
        message=f"fix: a\n\nThis reverts commit {RIPE}.",
        held=f"a commit was reverted since {RIPE}",
    ),
    "nothing that a pull request reverted": STAYS._replace(
        message='Revert "a" (#2)\n\nReverts a/tool#1',
        held=f"a commit was reverted since {RIPE}",
    ),
    "nothing, when more came after than GitHub shows": STAYS._replace(
        more=1, why=f"what came after {RIPE} is too long to read"
    ),
    "nothing, when no push is that old": Case(
        (NEWEST, (YOUNG, RIPE)), why="GitHub shows no push to main from before"
    ),
    "nothing, when there is no push": Case(
        (), why="GitHub shows no push to main from before"
    ),
    "nothing that does not follow the locked commit": Case(
        (NEWEST, (AGED, RIPE)),
        ((OLD, LOCKED), (OLD, RIPE, NEW)),
        why=f"main does not hold it: diverged from {RIPE}",
    ),
}


class Answer(BaseHTTPRequestHandler):
    server: GitHub

    def do_GET(self) -> None:
        url = urlsplit(self.path)
        self.server.asked.append(self.path)
        self.server.tokens.add(self.headers["Authorization"])
        found = (
            self.server.find(url.path, dict(parse_qsl(url.query)))
            if API.items() <= dict(self.headers).items()
            else None
        )
        self.send_response(404 if found is None else 200)
        self.end_headers()
        self.wfile.write(json.dumps(found).encode())

    @override
    def log_message(self, *_: object) -> None:
        return


class GitHub(ThreadingUnixStreamServer):
    def __init__(self, socket: Path) -> None:
        super().__init__(str(socket), Answer)
        self.asked: list[str] = []
        self.tokens: set[str | None] = set()
        self.holds: dict[str, Case] = {}

    def find(self, path: str, query: dict[str, str]) -> object:
        _, _, owner, repo, *rest = path.split("/")
        case = self.holds.get(f"{owner}/{repo}")
        if case is None:
            return None
        if rest == ["activity"]:
            wanted = {
                "direction": "desc",
                "per_page": "100",
                "ref": f"refs/heads/{case.branch}",
            }
            now = datetime.now(UTC)
            return [
                {
                    "after": after,
                    "timestamp": (now - timedelta(minutes=age)).strftime(
                        "%Y-%m-%dT%H:%M:%SZ"
                    ),
                }
                for age, after in case.pushes
                if query == wanted
            ]
        return {
            "commits": [{"commit": {"message": case.message}}],
            "status": self.compare(case, *rest[1].split("...")),
            "total_commits": 1 + case.more,
        }

    @staticmethod
    def compare(case: Case, base: str, head: str) -> str:
        for line in case.lines:
            if {base, head} <= set(line):
                ahead = line.index(head) - line.index(base)
                return ("identical", "ahead", "behind")[
                    (ahead > 0) - (ahead < 0)
                ]
        return "diverged"


class MovingAnInput(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        for name in COPIED:
            (self.work / "repo" / name).parent.mkdir(
                exist_ok=True, parents=True
            )
            shutil.copy(ROOT / name, self.work / "repo" / name)
        for name in ("curl", "nix"):
            self.program(f"bin/{name}", CURL if name == "curl" else NIX, name)
        self.program("pinned/bin/nix", NIX, "nix")
        self.module = self.work / "repo/monados"
        self.github = GitHub(self.work / "github")
        threading.Thread(
            target=self.github.serve_forever, args=(0.01,), daemon=True
        ).start()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)
        self.lock(tool={})

    def program(self, name: str, text: str, real: str) -> None:
        file = self.work / name
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(
            text.format(**{real: shutil.which(real)}, work=self.work)
        )
        file.chmod(0o755)

    def lock(self, **inputs: dict[str, str | None]) -> None:
        nodes = {
            name: {
                "locked": {"rev": LOCKED},
                "original": {
                    key: value
                    for key, value in (
                        {
                            "owner": "a",
                            "ref": "main",
                            "repo": name,
                            "type": "github",
                        }
                        | original
                    ).items()
                    if value
                },
            }
            for name, original in ({"nixpkgs": {}} | inputs).items()
        }
        root = {"inputs": {name: name for name in nodes} | {"same": ["tool"]}}
        (self.module / "flake.lock").write_text(
            json.dumps({"nodes": nodes | {"root": root}, "root": "root"})
        )

    def ends(
        self, status: int, *arguments: str, **more: str
    ) -> tuple[str, list[str] | None]:
        asked = self.work / "asked"
        asked.unlink(missing_ok=True)
        self.github.asked.clear()
        self.github.tokens.clear()
        ended = subprocess.run(
            [self.module / "scripts/update", *arguments],
            capture_output=True,
            check=False,
            env={
                "HOME": str(self.work),
                "PATH": f"{self.work}/bin:{os.environ['PATH']}",
                "STATUS": "0",
                "TMPDIR": str(self.work),
            }
            | more,
            text=True,
        )
        said = ended.stdout + ended.stderr
        self.assertEqual(ended.returncode, status, said)
        self.assertEqual(list(self.work.glob("tmp*")), [])
        return said, asked.read_text().splitlines() if asked.exists() else None

    def calls(self, *moved: str) -> list[str]:
        return [
            f"{self.work}/pinned",
            "",
            "--extra-experimental-features",
            "nix-command flakes",
            "--flake-registry",
            "",
            "flake",
            "update",
            *moved,
            "--flake",
            f"path:{self.module}",
        ]

    def test_an_input_goes_to(self) -> None:
        moved = ("--override-input", "tool", f"github:a/tool/{RIPE}")
        for name, case in CASES.items():
            with self.subTest(name):
                self.github.holds = {"a/tool": case}
                said, asked = self.ends(69 if case.why else 0)
                if case.why:
                    self.assertIsNone(asked)
                    self.assertIn(f"tool, at {LOCKED}: {case.why}", said)
                    continue
                self.assertEqual(
                    asked, self.calls("nixpkgs", *(moved * case.moves))
                )
                stays = f"update: tool stays at {LOCKED}: {case.held}\n"
                self.assertEqual(said, "" if case.moves else stays)

    def test_nothing_moves_when_one_is_not_read(self) -> None:
        self.github.holds = {"a/tool": MOVES}
        self.lock(fixed={"rev": LOCKED}, tool={})
        self.assertIn(f"github:a/tool/{RIPE}", self.ends(0)[1] or [])
        self.assertFalse([path for path in self.github.asked if "fix" in path])
        self.lock(gone={}, none={"ref": None}, tar={"type": "git"}, tool={})
        said, asked = self.ends(69)
        self.assertIsNone(asked)
        self.assertIn(f"gone, at {LOCKED}: GitHub did not answer", said)
        for name in ("none", "tar"):
            why = f"{name}, at {LOCKED}: flake.nix names no branch of GitHub"
            self.assertIn(why, said)
        self.assertTrue(said.endswith("not read: gone none tar\n"), said)

    def test_github_is_asked_over_https_alone_and_for_a_while(self) -> None:
        self.github.holds = {"a/tool": CASES["nothing, when there is no push"]}
        self.ends(69)
        said = (self.work / "curl").read_text()
        self.assertEqual(
            re.sub(r"/[^/]+/(headers|answer) ", r"/\1 ", said),
            "--disable --fail --silent --show-error --location --proto =https"
            " --proto-redir =https --connect-timeout 10 --max-time 60"
            " --retry 3 --retry-max-time 120"
            f" --header @{self.work}/headers --output {self.work}/answer"
            " https://api.github.com/repos/a/tool/activity"
            "?ref=refs/heads/main&direction=desc&per_page=100\n",
        )

    def test_the_branch_that_the_flake_names_is_asked(self) -> None:
        self.lock(tool={"ref": "release/1"})
        self.github.holds = {"a/tool": MOVES._replace(branch="release/1")}
        self.assertIn(f"github:a/tool/{RIPE}", self.ends(0)[1] or [])

    def test_the_token_goes_to_github_and_to_nix(self) -> None:
        self.github.holds = {"a/tool": MOVES}
        self.ends(0)
        self.assertEqual(self.github.tokens, {None})
        asked = self.ends(
            0, "--nix-in-path", GITHUB_READ_TOKEN=READS, NIX_CONFIG="cores = 1"
        )[1]
        self.assertEqual(self.github.tokens, {f"Bearer {READS}"})
        self.assertEqual(
            (asked or [])[:3],
            [
                str(self.work),
                "cores = 1",
                f"extra-access-tokens = github.com={READS}",
            ],
        )

    def test_the_age_is_the_one_of_renovate(self) -> None:
        file = self.work / "repo/.github/renovate.json"
        config = json.loads(file.read_text())
        self.github.holds = {
            "a/tool": Case(((3 * DAY + 1, RIPE), (30 * DAY, LOCKED)))
        }
        for age, status in (
            ("3 days", 0),
            ("1 week", 78),
            ("0 days", 78),
            (None, 78),
        ):
            with self.subTest(age):
                file.write_text(json.dumps(config | {"minimumReleaseAge": age}))
                asked = self.ends(status)[1]
                self.assertEqual(
                    asked and f"github:a/tool/{RIPE}" in asked,
                    None if status else True,
                )

    def test_a_named_input_takes_its_newest_commit_and_says_so(self) -> None:
        said, asked = self.ends(0, "tool", "nixpkgs")
        self.assertEqual(asked, self.calls("tool", "nixpkgs"))
        self.assertEqual(
            said,
            "update: the release age of tool was not held: name it, and why,"
            " in the title of the pull request\n",
        )
        self.assertEqual(self.github.asked, [])
        said, asked = self.ends(64, "tol")
        self.assertIn("unknown input: tol; the locked inputs are: ", said)
        self.assertIsNone(asked)

    def test_it_ends_as_nix_does(self) -> None:
        self.github.holds = {"a/tool": MOVES}
        for arguments in ((), ("tool",)):
            said = self.ends(3, *arguments, STATUS="3")[0]
            self.assertNotIn("release age", said)


if __name__ == "__main__":
    unittest.main()

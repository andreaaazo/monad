# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import pty
import re
import select
import shutil
import subprocess
import tempfile
import time
import unittest
import uuid
from functools import cache
from pathlib import Path
from typing import TYPE_CHECKING
from unittest import mock

if TYPE_CHECKING:
    from collections.abc import Iterable, Iterator

MODULE = Path(__file__).resolve().parents[2]
TYPED = "the words of the trial"
WRONG = "other words"
PROMPT = re.compile(rb"passphrase[^\r\n:]*:")
LIMIT = 120
VALUE = "the value of the trial"
COMPARE = """\
Before the passphrase, compare the end of each key to add with the one that its
machine prints, in monados/: another one opens the secrets to someone else.

  age=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#age)
  sudo "$age/bin/age-keygen" -y /persist/keys/age.txt

"""
OTHER = """#!/usr/bin/env bash
[[ " $* " == *' build '* ]] || exit 9
exec '{nix}' "$@"
"""
UNPINNED = {
    "version": 2,
    "flakes": [
        {
            "from": {"type": "indirect", "id": "nixpkgs"},
            "to": {"type": "path", "path": "/no-registry"},
        }
    ],
}

FLAKE_MODULES = """{
  imports = [
    ./lib.nix
    ./secrets.nix
  ];

  flake.nixosConfigurations =
    builtins.mapAttrs
      (name: files: {
        config.monad = {
          host.recipient = ../hosts + "/${name}/key.pub";
          secrets = {
            enable = true;
            values = builtins.mapAttrs (_: file: {
              file = ../people + "/${file}";
            }) files;
          };
        };
      })
      {
        alpha = {
          one = "alice/one.sops.json";
          two = "alice/two.sops.json";
        };
        beta.two = "alice/two.sops.json";
      };
}
"""


def run(*command: str | Path, **settings: object) -> str:
    return subprocess.run(
        command, check=True, stdout=subprocess.PIPE, text=True, **settings
    ).stdout


@cache
def pinned(package: str) -> Path:
    asked = 'source "$1"; use_pinned "$2" "$3"; printf %s "$pinned"'
    shared = MODULE / "scripts/pinned.bash"
    return Path(
        run("bash", "-c", asked, "test", shared, package, f"path:{MODULE}")
    )


def in_terminal(
    *command: str | Path,
    answers: Iterable[str] = (),
    cwd: Path = MODULE,
    **environment: str,
) -> tuple[int, str]:
    child, terminal = pty.fork()
    if child == 0:
        os.chdir(cwd)
        os.execvpe(command[0], command, os.environ | environment)
    waiting = iter(answers)
    said = b""
    seen = 0
    end = time.monotonic() + LIMIT
    while select.select([terminal], [], [], max(0, end - time.monotonic()))[0]:
        try:
            said += os.read(terminal, 4096)
        except OSError:
            break
        prompt = PROMPT.search(said, seen)
        if prompt:
            seen = prompt.end()
            os.write(terminal, f"{next(waiting, '')}\n".encode())
    os.close(terminal)
    status = os.waitstatus_to_exitcode(os.waitpid(child, 0)[1])
    return status, said.decode()


class Repo:
    def __init__(self, folder: Path) -> None:
        self.module = folder / "monados"
        self.hosts = self.module / "hosts"
        self.people = self.module / "people"
        self.owner_pub = self.people / "alice/owner.pub"
        self.neighbour_pub = self.people / "bob/owner.pub"
        self.keys = folder.parent / "keys"
        for path in (
            "flake.lock",
            "flake.nix",
            "flake-modules/lib.nix",
            "flake-modules/secrets.nix",
            "modules/secrets",
            "scripts/frame.bash",
            "scripts/pinned.bash",
            "scripts/secrets",
        ):
            source = MODULE / path
            target = self.module / path
            target.parent.mkdir(parents=True, exist_ok=True)
            copy = shutil.copytree if source.is_dir() else shutil.copy
            copy(source, target)
        (self.module / "flake-modules/default.nix").write_text(
            FLAKE_MODULES, encoding="utf-8"
        )
        (folder.parent / ".sops.yaml").write_text("no configuration\n")
        self.keys.mkdir()
        run(pinned("gitMinimal") / "bin/git", "init", "--quiet", folder)
        for host in ("alpha", "beta"):
            folder = self.hosts / host
            folder.mkdir(parents=True)
            (folder / "key.pub").write_text(f"{self.key(host)}\n")
        for person in ("alice", "bob"):
            folder = self.people / person
            folder.mkdir(parents=True)
            (folder / "person.nix").write_text("{ }\n")
        self.track()

    def key(self, name: str) -> str:
        keygen = pinned("age") / "bin/age-keygen"
        file = self.keys / name
        if not file.exists():
            run(keygen, "-pq", "--output", file, stderr=subprocess.DEVNULL)
        return run(keygen, "-y", file).strip()

    def seal(self, name: str, *recipients: str) -> Path:
        file = self.people / name
        file.parent.mkdir(exist_ok=True)
        sealed = run(
            pinned("sops") / "bin/sops",
            "--config",
            "/dev/null",
            "--indent",
            "2",
            "encrypt",
            "--age",
            ",".join(recipients),
            "--filename-override",
            name,
            "/dev/stdin",
            input=json.dumps({"value": VALUE}),
        )
        file.write_text(sealed)
        return file

    def track(self) -> None:
        git = pinned("gitMinimal") / "bin/git"
        run(git, "-C", self.module, "add", "--all")

    def owner(
        self, *copies: Path, answers: Iterable[str], person: str = "alice"
    ) -> tuple[int, str]:
        script = self.module / "scripts/secrets/owner"
        return in_terminal(
            script, person, *copies, answers=answers, cwd=self.module
        )

    def sync(
        self, *arguments: str | Path, passphrase: str = "", **environment: str
    ) -> tuple[int, str]:
        self.track()
        script = self.module / "scripts/secrets/sync"
        answers = (passphrase,) if passphrase else ()
        return in_terminal(
            script, *arguments, answers=answers, cwd=self.keys, **environment
        )

    def opens(self, name: str, file: Path) -> bool:
        opened = subprocess.run(
            [pinned("sops") / "bin/sops", "decrypt", file],
            check=False,
            env={"SOPS_AGE_KEY_FILE": str(self.keys / name)},
            stderr=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            text=True,
        )
        return (
            opened.returncode == 0
            and json.loads(opened.stdout)["value"] == VALUE
        )


def recipients(file: Path) -> list[str]:
    entries = json.loads(file.read_text(encoding="utf-8"))["sops"]["age"]
    return sorted(entry["recipient"] for entry in entries)


def sealed_value(file: Path) -> str:
    return json.loads(file.read_text(encoding="utf-8"))["value"]


def indented(file: Path) -> str:
    content = json.loads(file.read_text(encoding="utf-8"))
    return json.dumps(content, indent=2) + "\n"


class SecretsTest(unittest.TestCase):
    def setUp(self) -> None:
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.work = Path(work.name).resolve()
        settings = self.work / "nix"
        settings.mkdir()
        (settings / "registry.json").write_text(json.dumps(UNPINNED))
        others = self.work / "bin"
        others.mkdir()
        bootstrap = OTHER.format(nix=shutil.which("nix"))
        for name in ("age", "age-keygen", "jq", "nix", "sops", "sync"):
            other = others / name
            other.write_text(bootstrap if name == "nix" else "#!/bin/false\n")
            other.chmod(0o755)
        nobody = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "NIX_CONFIG_HOME": str(settings),
            "PATH": f"{others}:{os.environ['PATH']}",
            "XDG_CONFIG_HOME": str(settings),
        }
        settled = mock.patch.dict(os.environ, nobody, clear=True)
        settled.start()
        self.addCleanup(settled.stop)
        self.repo = Repo(self.work / "repo")
        self.copies = (self.work / "pc.age", self.work / "stick.age")

    def make_owner(self) -> str:
        status, said = self.repo.owner(*self.copies, answers=(TYPED,) * 3)
        self.assertEqual(status, 0, said)
        return self.repo.owner_pub.read_text().strip()

    def files_beside(self) -> set[str]:
        folders = (self.work, self.repo.owner_pub.parent)
        return {str(path) for folder in folders for path in folder.iterdir()}


class OwnerTest(SecretsTest):
    def traced(self, *options: str) -> tuple[int, str]:
        return in_terminal(
            pinned("strace^out") / "bin/strace",
            "--follow-forks",
            *options,
            self.repo.module / "scripts/secrets/owner",
            "alice",
            *self.copies,
            answers=(TYPED,) * 3,
        )

    def test_two_equal_copies_open_with_the_passphrase(self) -> None:
        public = self.make_owner()
        self.assertEqual(
            self.copies[0].read_bytes(), self.copies[1].read_bytes()
        )
        for file, mode in (
            *((copy, 0o600) for copy in self.copies),
            (self.repo.owner_pub, 0o644),
        ):
            self.assertEqual(file.stat().st_mode & 0o777, mode, file)
        self.assertTrue(public.startswith("age1pq1"))
        status, said = in_terminal(
            pinned("age") / "bin/age",
            "--decrypt",
            self.copies[1],
            answers=(TYPED,),
        )
        self.assertEqual(status, 0, said)
        self.assertIn(public, said)

    def test_two_copies_named_from_a_folder_land_in_it(self) -> None:
        here, elsewhere = self.work / "here", self.work / "elsewhere"
        for folder in (here, elsewhere):
            (folder / "stick").mkdir(parents=True)
        copies = ("pc.age", "stick/pc.age")
        status, said = in_terminal(
            self.repo.module / "scripts/secrets/owner",
            "alice",
            *copies,
            answers=(TYPED,) * 3,
            cwd=here,
            CDPATH=str(elsewhere),
        )
        self.assertEqual(status, 0, said)
        for copy in copies:
            self.assertTrue((here / copy).is_file(), copy)

    def test_the_copies_reach_their_disks_before_the_owner_is_written(
        self,
    ) -> None:
        trace = self.work / "trace"
        status, said = self.traced(
            "--decode-fds=path",
            "--trace=rename,renameat,renameat2,syncfs",
            f"--output={trace}",
        )
        self.assertEqual(status, 0, said)
        steps = []
        draft = self.repo.owner_pub.with_name("draft")
        for call in trace.read_text().splitlines():
            renamed = re.search(r'\.owner\..*, "([^"]+)"', call)
            synced = re.search(r"syncfs\(\d+<(.+)>\)\s+= 0$", call)
            if renamed:
                steps.append(("written", Path(renamed[1])))
            if synced:
                file = re.sub(r"/\.owner\.\w+$", "/draft", synced[1])
                steps.append(("on disk", Path(file)))
        self.assertEqual(
            steps,
            [
                *(("written", copy) for copy in self.copies),
                *(("on disk", copy) for copy in self.copies),
                ("on disk", draft),
                ("written", self.repo.owner_pub),
            ],
        )
        self.assertIn("Unmount a stick before you pull it out", said)

    def test_a_copy_that_does_not_reach_its_disk_stops_it(self) -> None:
        status, said = self.traced(
            "--trace=syncfs",
            "--inject=syncfs:error=EIO",
            "--output=/dev/null",
        )
        self.assertEqual(status, 73, said)
        self.assertIn("a copy did not reach its disk", said)
        self.assertFalse(self.repo.owner_pub.exists())

    def test_a_second_run_keeps_every_byte(self) -> None:
        self.make_owner()
        files = (*self.copies, self.repo.owner_pub)
        before = {file: file.read_bytes() for file in files}
        for kept in files:
            with self.subTest(kept=kept.name):
                for file in files:
                    file.unlink(missing_ok=True)
                kept.write_bytes(before[kept])
                status, said = self.repo.owner(
                    *self.copies, answers=(TYPED,) * 3
                )
                self.assertEqual(status, 73, said)
                self.assertIn(f"never overwritten: {kept}", said)
                self.assertEqual(kept.read_bytes(), before[kept])
                self.assertEqual([f for f in files if f.exists()], [kept])

    def test_a_passphrase_that_does_not_open_it_writes_nothing(self) -> None:
        before = self.files_beside()
        for answers in (
            (TYPED, TYPED, WRONG),
            (TYPED, WRONG, TYPED),
        ):
            with self.subTest(answers=answers):
                status, said = self.repo.owner(*self.copies, answers=answers)
                self.assertEqual(status, 65, said)
                self.assertEqual(self.files_beside(), before)

    def test_a_file_made_meanwhile_is_kept_and_no_owner_is_written(
        self,
    ) -> None:
        def answers() -> Iterator[str]:
            yield TYPED
            yield TYPED
            self.copies[1].write_text("made meanwhile")
            yield TYPED

        status, said = self.repo.owner(*self.copies, answers=answers())
        self.assertEqual(status, 73, said)
        self.assertEqual(self.copies[1].read_text(), "made meanwhile")
        self.assertFalse(self.repo.owner_pub.exists())

    def test_an_empty_git_folder_above_a_copy_is_no_repo(self) -> None:
        (self.work / ".git").mkdir()
        self.make_owner()

    def test_a_copy_stays_out_of_a_worktree_and_of_its_checkout(self) -> None:
        git = pinned("gitMinimal") / "bin/git"
        checkout = self.repo.module.parent
        worktree = self.work / "worktree"
        run(
            *(git, "-C", checkout, "-c", "user.name=trial"),
            *("-c", "user.email=trial", "commit", "--quiet", "--message=trial"),
        )
        run(git, "-C", checkout, "worktree", "add", "--quiet", worktree)
        for inside in (checkout / "owner.age", worktree / "owner.age"):
            with self.subTest(inside=inside):
                status, said = in_terminal(
                    worktree / "monados/scripts/secrets/owner",
                    "alice",
                    self.copies[0],
                    inside,
                    answers=(TYPED,) * 3,
                )
                self.assertEqual(status, 73, said)
                self.assertIn(f"stays out of every Git repo: {inside}", said)
                self.assertFalse(inside.exists() or self.copies[0].exists())

    def test_a_copy_stays_out_of_the_repo_and_is_not_the_other(self) -> None:
        before = self.files_beside()
        inside = self.repo.module / "owner.age"
        same = self.work / "repo" / ".." / self.copies[0].name
        for copies, expected in (
            ((self.copies[0], inside), 73),
            ((self.copies[0], same), 64),
            ((self.copies[0],), 64),
        ):
            with self.subTest(copies=copies):
                status, said = self.repo.owner(*copies, answers=(TYPED,) * 3)
                self.assertEqual(status, expected, said)
                self.assertFalse(inside.exists())
                self.assertEqual(self.files_beside(), before)

    def test_a_name_that_is_no_person_asks_and_writes_nothing(self) -> None:
        before = self.files_beside()
        for person in ("carol", "alpha", "", "../people/alice"):
            with self.subTest(person=person):
                status, said = self.repo.owner(
                    *self.copies, answers=(TYPED,) * 3, person=person
                )
                self.assertEqual(status, 64, said)
                self.assertIn(f"people is called: {person}\r\n", said)
                self.assertNotIn("passphrase:", said)
                self.assertEqual(self.files_beside(), before)

    def test_one_copy_or_three_ask_and_write_nothing(self) -> None:
        before = self.files_beside()
        for copies in (self.copies[:1], (*self.copies, self.work / "3.age")):
            with self.subTest(copies=len(copies)):
                status, said = self.repo.owner(*copies, answers=(TYPED,) * 3)
                self.assertEqual(status, 64, said)
                found = f"copies are needed, found {len(copies) + 1} arguments"
                self.assertIn(found, said)
                self.assertNotIn("passphrase:", said)
                self.assertEqual(self.files_beside(), before)


class SyncTest(SecretsTest):
    def setUp(self) -> None:
        super().setUp()
        self.owner = self.make_owner()
        self.alpha = self.repo.key("alpha")
        self.beta = self.repo.key("beta")
        self.gone = self.repo.key("gone")
        self.one = self.repo.seal("alice/one.sops.json", self.owner, self.alpha)
        self.two = self.repo.seal(
            "alice/two.sops.json", self.owner, self.alpha, self.beta
        )

    def rewire(self, old: str, new: str) -> None:
        wiring = self.repo.module / "flake-modules/default.nix"
        before = wiring.read_text(encoding="utf-8")
        self.assertIn(old, before)
        wiring.write_text(before.replace(old, new), encoding="utf-8")

    def make_neighbour(self) -> tuple[Path, str]:
        copy = self.work / "neighbour.age"
        self.rewire("alice/two", "bob/two")
        self.two = self.two.rename(self.repo.people / "bob/two.sops.json")
        status, said = self.repo.owner(
            copy,
            self.work / "neighbour-2.age",
            answers=(TYPED,) * 3,
            person="bob",
        )
        self.assertEqual(status, 0, said)
        return copy, self.repo.neighbour_pub.read_text().strip()

    def test_each_file_opens_for_its_readers_alone(self) -> None:
        two = self.repo.seal(
            "alice/two.sops.json", self.gone, self.owner, self.alpha
        )
        unread = self.repo.seal(
            "alice/old/unread.sops.json", self.beta, self.owner
        )
        exact = self.one.read_bytes()
        old = {file: sealed_value(file) for file in (two, unread)}

        status, said = self.repo.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertNotIn("is dirty", said)
        added = f"add host beta, whose key ends in {self.beta[-12:]}"
        gone = f"remove the key that ends in {self.gone[-12:]}"
        beta = f"remove the key that ends in {self.beta[-12:]}"
        owned = "sops.json, of people/alice/owner.pub"
        self.assertIn(f"people/alice/two.{owned}: {added}; {gone}\r\n", said)
        self.assertIn(f"people/alice/old/unread.{owned}: {beta}\r\n", said)
        self.assertNotIn("one.sops.json", said)

        status, said = self.repo.sync(
            self.copies[1], passphrase=TYPED, BASHOPTS="extglob"
        )
        self.assertEqual(status, 0, said)
        self.assertLess(said.index(added), said.index("Enter passphrase"))
        self.assertEqual(self.one.read_bytes(), exact)
        self.assertEqual(
            recipients(two), sorted([self.owner, self.alpha, self.beta])
        )
        self.assertEqual(recipients(unread), [self.owner])
        for file, value in old.items():
            self.assertNotEqual(sealed_value(file), value, "the old data key")
            self.assertEqual(file.read_text(), indented(file))
        for host, opened in (("alpha", True), ("beta", True), ("gone", False)):
            self.assertEqual(self.repo.opens(host, two), opened, host)

        status, said = self.repo.sync("--check")
        self.assertEqual(status, 0, said)

    def test_each_owner_changes_only_their_files(self) -> None:
        neighbour_copy, neighbour = self.make_neighbour()
        self.repo.seal("alice/one.sops.json", self.owner)
        self.repo.seal("bob/two.sops.json", neighbour, self.alpha)
        untouched = self.two.read_bytes()
        left = "people/bob/two.sops.json, of people/bob/owner.pub\r\n"

        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn(f"left for another: {left}", said)
        self.assertEqual(self.two.read_bytes(), untouched)
        done = sorted([self.owner, self.alpha])
        self.assertEqual(recipients(self.one), done)

        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 65, said)
        self.assertIn("is the key of no owner.pub named above", said)
        self.assertEqual(self.two.read_bytes(), untouched)

        untouched = self.one.read_bytes()
        status, said = self.repo.sync(neighbour_copy, passphrase=TYPED)
        self.assertEqual(status, 0, said)
        self.assertEqual(self.one.read_bytes(), untouched)
        self.assertEqual(
            recipients(self.two), sorted([neighbour, self.alpha, self.beta])
        )
        status, said = self.repo.sync("--check")
        self.assertEqual(status, 0, said)

    def test_a_file_closed_to_its_owner_holds_no_other_owner(self) -> None:
        neighbour_copy, neighbour = self.make_neighbour()
        self.repo.seal("alice/one.sops.json", self.alpha)
        self.repo.seal("bob/two.sops.json", neighbour)
        closed = self.one.read_bytes()

        status, said = self.repo.sync(neighbour_copy, passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn("left for another: people/alice/one.sops.json", said)
        self.assertIn("compare", said)
        self.assertEqual(
            recipients(self.two), sorted([neighbour, self.alpha, self.beta])
        )

        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn("does not open people/alice/one.sops.json: add", said)
        self.assertEqual(self.one.read_bytes(), closed)

    def test_the_key_to_add_is_compared_as_the_help_says(self) -> None:
        self.repo.seal("alice/two.sops.json", self.owner, self.alpha)
        self.repo.seal("alice/unread.sops.json", self.owner, self.gone)
        said = self.repo.sync("--check")[1]
        shown = re.search(r"add host beta, whose key ends in (\w+)", said)
        self.assertIsNotNone(shown, said)
        self.assertNotIn("compare", said)
        printed = self.on_machine(
            r"^  (age=.*|sudo \"\$age.*)$",
            ("/persist/keys/age.txt", str(self.repo.keys / "beta")),
            ("sudo ", ""),
        )
        self.assertTrue(printed.strip().endswith(shown[1]), printed)
        usage = run(self.repo.module / "scripts/secrets/sync", "--help")
        self.assertIn(f"\n\n{COMPARE}Options:", usage)
        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        asked = said.replace("\r\n", "\n").partition("Enter passphrase")[0]
        self.assertIn(shown[0], asked)
        self.assertTrue(asked.endswith(f"\n{COMPARE}"), asked)

    def test_nothing_that_git_does_not_track_reaches_the_store(self) -> None:
        draft = self.repo.module / f"draft-{uuid.uuid4().hex}"
        draft.write_text(VALUE)
        ignored = self.repo.module.parent / ".git/info/exclude"
        ignored.write_text(f"{draft.name}\n")
        self.repo.seal("alice/two.sops.json", self.owner)
        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        for file in (*self.copies, self.repo.owner_pub):
            file.unlink()
        self.make_owner()
        stored = [
            path
            for source in ("*-source", "*-source/monados")
            for path in Path("/nix/store").glob(f"{source}/{draft.name}")
        ]
        self.assertEqual(stored, [])

    def test_a_host_without_its_key_fails_even_with_no_secrets(self) -> None:
        self.rewire("enable = true;", 'enable = name != "beta";')
        (self.repo.hosts / "beta/key.pub").unlink()
        status, said = self.repo.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertIn("no key.pub in the folder of beta", said)

    def test_a_file_whose_owner_is_missing_is_not_to_be_moved(self) -> None:
        self.repo.owner_pub.unlink()
        status, said = self.repo.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertIn("people/alice/owner.pub is not in Git", said)
        self.assertNotIn("is in the folder of no person", said)

    def test_a_file_in_the_folder_of_no_person_fails_the_check(self) -> None:
        self.repo.seal("../hosts/alpha/stray.sops.json", self.gone)
        self.repo.seal("stray.sops.json", self.gone)
        status, said = self.repo.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertIn(
            "hosts/alpha/stray.sops.json, people/stray.sops.json is in the"
            " folder of no person",
            said,
        )

    def test_a_host_that_turns_its_secrets_off_keeps_its_owner(self) -> None:
        self.rewire("enable = true;", 'enable = name != "alpha";')
        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        self.assertNotIn("compare", said)
        self.assertEqual(recipients(self.one), [self.owner])
        self.assertEqual(recipients(self.two), sorted([self.owner, self.beta]))

    def test_a_key_that_is_not_the_owners_changes_nothing(self) -> None:
        file = self.repo.seal("alice/one.sops.json", self.owner)
        before = file.read_bytes()
        other = self.work / "other.age"
        other_pub = self.repo.owner_pub.read_bytes()
        self.repo.owner_pub.unlink()
        status, said = self.repo.owner(
            other, self.work / "other-2.age", answers=(TYPED,) * 3
        )
        self.assertEqual(status, 0, said)
        self.repo.owner_pub.write_bytes(other_pub)
        for copy, passphrase, reason in (
            (self.copies[0], WRONG, "age does not open"),
            (other, TYPED, "is the key of no owner.pub named above"),
        ):
            with self.subTest(reason=reason):
                status, said = self.repo.sync(copy, passphrase=passphrase)
                self.assertEqual(status, 65, said)
                self.assertIn(reason, said)
                self.assertEqual(file.read_bytes(), before)

    def test_sops_gets_the_key_of_the_owner_alone(self) -> None:
        file = self.repo.seal("alice/one.sops.json", self.gone)
        text = file.read_text().replace(self.gone, self.owner)
        file.write_text(text)
        stray = self.work / "config/sops/age/keys.txt"
        stray.parent.mkdir(parents=True)
        shutil.copy(self.repo.keys / "gone", stray)
        marker = self.work / "marker"
        for environment in (
            {"XDG_CONFIG_HOME": str(self.work / "config")},
            {"SOPS_AGE_KEY_FILE": str(stray)},
            {"SOPS_AGE_KEY_CMD": f"tee {marker}"},
        ):
            with self.subTest(environment=environment):
                status, said = self.repo.sync(
                    self.copies[0], passphrase=TYPED, **environment
                )
                self.assertEqual(status, 70, said)
                self.assertIn("sops cannot encrypt people/alice/one", said)
                self.assertEqual(file.read_text(), text)
                self.assertFalse(marker.exists())

    def test_a_machine_recovers_the_files_of_a_lost_owner(self) -> None:
        files = (self.one, self.two)
        kept = {file: set(recipients(file)) for file in files}
        lost = self.owner
        for file in (self.repo.owner_pub, *self.copies):
            file.unlink()
        owner = self.make_owner()

        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn(
            f"{self.copies[0]} does not open people/alice/one.sops.json,"
            " people/alice/two.sops.json: add its key from a machine that does",
            said,
        )
        self.assertNotIn("compare", said)

        for file in files:
            self.on_machine(
                r"^  (sops=.*|sudo env .*)$",
                ("/persist/keys/age.txt", str(self.repo.keys / "alpha")),
                ("sudo env", "env"),
                ("people/PERSON", "people/alice"),
                (" FILE", f" {file}"),
            )
            self.assertEqual(set(recipients(file)), kept[file] | {owner})

        status, said = self.repo.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        for file in files:
            self.assertEqual(
                set(recipients(file)), kept[file] - {lost} | {owner}
            )
            self.assertTrue(self.repo.opens("alpha", file))

    def on_machine(self, steps: str, *replaced: tuple[str, str]) -> str:
        usage = run(self.repo.module / "scripts/secrets/sync", "--help")
        printed = re.findall(steps, usage, re.MULTILINE)
        self.assertEqual(len(printed), 2, usage)
        self.assertIn("Before the passphrase, compare the end of each", usage)
        script = "\n".join(("set -o errexit", *printed))
        flakes = "--extra-experimental-features 'nix-command flakes'"
        settings = f"{flakes} --flake-registry ''"
        built = ("nix build", f"nix {settings} build")
        for written, here in (built, *replaced):
            self.assertEqual(script.count(written), 1, script)
            script = script.replace(written, here)
        return run("bash", "-c", script, cwd=self.repo.module)


if __name__ == "__main__":
    unittest.main()

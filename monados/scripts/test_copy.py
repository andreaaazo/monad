# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests the copy of an owner's folder on a stick, and how it comes back."""

import datetime as dt
import fcntl
import hashlib
import json
import os
import pty
import re
import select
import shlex
import shutil
import signal
import subprocess
import threading
import time
import unittest
from functools import cache
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING
from unittest import mock

if TYPE_CHECKING:
    from collections.abc import Callable, Iterable

    type Answer = str | signal.Signals | Callable[[], object]

MODULE = Path(__file__).resolve().parents[1]
FETCHES = "nix --extra-experimental-features 'nix-command flakes' run "
FLAGS = ("--extra-experimental-features", "nix-command flakes")
TYPED = "the words of the trial"
HIDDEN = "a word that only the folder holds"
STALE = "copied in another day\n"
KEY = "-----BEGIN PRIVATE KEY-----"
PROMPT = re.compile(rb"passphrase[^\r\n:]*:")
LIMIT = 120
UUID = "1A2B-3C4D"
RENEWED = "another key since this stick got the list of them"
WITHOUT = "this folder does not know the key of this stick"
UNREAD = "the history of this folder does not read: "
STICK = "devices/stick-1a2b-3c4d.json"
DOUBTED = f"his stick does not confirm the key that {STICK} names for it."
LOST = "If a device of yours is lost, sold or in other hands, put it out first:"
PUTS_OUT = f"{DOUBTED} {LOST} sudo monad-folder put-out NAME."
LARGE = "x" * (1 << 20)
LARGEST = 268435456
RESTORES = "modules/folder/program/internal/restore/copies.go"
DESK = "ssh-ed25519 AAAAdesk"
WAITS = "This folder holds an edit that is not in the copy: "
ATTRIBUTES = "* -text !eol !filter !ident !working-tree-encoding\n"
ONLY_BUILDS = """#!/usr/bin/env bash
[[ " $* " == *' build '* ]] || exit 9
exec '{}' "$@"
"""
DISKS = {
    "ROOT": "/dev/a",
    "OWN": "/dev/b",
    "STICK": "systemd-1\n/dev/c",
    "NAME": f"{UUID} vfat",
}
LSBLK = """#!/usr/bin/env bash
[[ $* == "--noheadings --nodeps --output UUID,FSTYPE /dev/c" ]] || exit 9
[[ -n ${NAME} ]] && echo "${NAME}"
"""
FINDMNT = """#!/usr/bin/env bash
[[ $* == "--noheadings --nofsroot --output SOURCE --target "* ]] || exit 9
case ${!#} in
  /) echo "${ROOT}" ;;
  */folder) echo "${OWN}" ;;
  *) [[ -n ${STICK} ]] && echo "${STICK}" ;;
esac
"""
FOLDER = """{{
  inputs.monad.url = "path:{}?dir=monados";
  outputs = {{ monad, ... }}: monad.lib.machines ./.;
}}
"""
FLAKE_MODULES = """{ copyOf, ... }: {
  imports = [ ./copy.nix ./lib.nix ];
  flake.lib.machines = folder: let copy = copyOf folder; in {
    apps.x86_64-linux.copy = copy.command;
    lib.copy = { inherit (copy) state; };
  };
}
"""
STEPS = re.compile(
    r"(?:(syncfs|fadvise64(?=.*DONTNEED))\(\d+<[^>]*/a stick/"
    r'|rename.*, "[^"]*(machines[^"]*|stick-[^"]*|copied)"'
    r'|unlink.*"[^"]*(machines-[^"]*)").*= 0$'
    r'|execve\(.*"(--decrypt)"',
    re.MULTILINE,
)


def run(*command: str | Path, cwd: Path = MODULE) -> str:
    return subprocess.run(
        command, check=True, cwd=cwd, stdout=subprocess.PIPE, text=True
    ).stdout


@cache
def pinned(package: str) -> Path:
    asked = 'source "$1"; use_pinned "$2" "$3"; printf %s "$pinned"'
    shared = MODULE / "scripts/pinned.bash"
    asks = ("bash", "-c", asked, "test", shared, package, f"path:{MODULE}")
    return Path(run(*asks))


def in_terminal(
    *command: str | Path, answers: Iterable[Answer], cwd: Path
) -> tuple[int, str]:
    child, terminal = pty.fork()
    if child == 0:
        for stop in (signal.SIGHUP, signal.SIGINT, signal.SIGTERM):
            signal.signal(stop, signal.SIG_DFL)
        os.chdir(cwd)
        os.execvp(command[0], command)
    waiting, said, seen = iter(answers), b"", 0
    end = time.monotonic() + LIMIT
    while select.select([terminal], [], [], max(0, end - time.monotonic()))[0]:
        try:
            said += os.read(terminal, 4096)
        except OSError:
            break
        if prompt := PROMPT.search(said, seen):
            seen = prompt.end()
            answer = next(waiting, "")
            if isinstance(answer, signal.Signals):
                os.killpg(child, answer)
                continue
            if not isinstance(answer, str):
                answer()
                answer = TYPED
            os.write(terminal, f"{answer}\n".encode())
    os.close(terminal)
    status = os.waitstatus_to_exitcode(os.waitpid(child, 0)[1])
    return status, said.decode()


def held(folder: Path) -> dict[str, tuple[int, object]]:
    return {
        str(file.relative_to(folder)): (
            file.lstat().st_mode,
            file.readlink()
            if file.is_symlink()
            else file.is_file()
            and os.access(file, os.R_OK)
            and file.read_bytes(),
        )
        for file in folder.rglob("*")
    }


def another_key() -> tuple[str, str]:
    keygen = pinned("age") / "bin/age-keygen"
    made = subprocess.run(
        (keygen, "-pq"), capture_output=True, check=True, text=True
    ).stdout
    [opens] = re.findall(r"^# public key: (.*)$", made, re.MULTILINE)
    return made, opens


def typed_in(section: str, begins: str) -> str:
    text = (MODULE / "installer/README.md").read_text("utf-8")
    steps = text.split(f"\n## {section}\n")[1].split("\n## ")[0]
    [line] = re.findall(
        rf"^ *({re.escape(FETCHES + begins)}.*)$", steps, re.MULTILINE
    )
    return line


@cache
def started() -> tuple[Path, str]:
    work = TemporaryDirectory()
    unittest.addModuleCleanup(work.cleanup)
    folder = Path(work.name).resolve() / "folder"
    module = folder.with_name("monad") / "monados"
    for name in (
        *("flake.lock", "flake.nix"),
        *("flake-modules/copy.nix", "flake-modules/lib.nix", "scripts/copy"),
        *(f"scripts/{name}.bash" for name in ("folder", "frame", "pinned")),
    ):
        (module / name).parent.mkdir(exist_ok=True, parents=True)
        shutil.copy(MODULE / name, module / name)
    (module / "flake-modules/default.nix").write_text(FLAKE_MODULES, "utf-8")
    folder.mkdir()
    (folder / "flake.nix").write_text(FOLDER.format(module.parent), "utf-8")
    nix = (str(shutil.which("nix")), *FLAGS)
    run(*nix, "flake", "lock", "path:.", cwd=folder)
    command = "path:.#apps.x86_64-linux.copy.program"
    return folder, run(*nix, "eval", "--raw", command, cwd=folder)


class Copying(unittest.TestCase):
    def setUp(self) -> None:
        work = TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.work = Path(work.name).resolve()
        self.folder = self.work / "folder"
        self.fill()
        self.mark = self.folder / "copied"
        self.stick = self.work / "a stick"
        self.stick.mkdir()
        self.day = dt.datetime.now(dt.UTC).astimezone().date().isoformat()
        self.today = self.stick / f"machines-{self.day}.age"
        self.key = self.stick / "machines.key.age"
        self.proof = self.stick / "machines.key.sum"
        self.today.write_text("of this morning")

        self.nix, self.path = str(shutil.which("nix")), os.environ["PATH"]
        (self.work / "temporary").mkdir()
        config = self.work / "of the owner/git/config"
        config.parent.mkdir(parents=True)
        config.write_text("no configuration")
        others = self.work / "bin"
        others.mkdir()
        for name in ("age", "nix", "sync", "tar"):
            (others / name).write_text("#!/bin/false\n")
            (others / name).chmod(0o755)
        (others / "nix").write_text(ONLY_BUILDS.format(self.nix))
        for name, stands in (("findmnt", FINDMNT), ("lsblk", LSBLK)):
            (others / name).write_text(stands)
            (others / name).chmod(0o755)
        settled = mock.patch.dict(
            os.environ,
            {
                **DISKS,
                "PATH": f"{others}:{self.path}",
                "GIT_DIR": str(self.work / "none"),
                "TMPDIR": str(self.work / "temporary"),
                "XDG_CONFIG_HOME": str(self.work / "of the owner"),
                "TAR_OPTIONS": "--exclude=hosts",
            },
        )
        settled.start()
        self.addCleanup(settled.stop)

    def fill(self) -> None:
        shutil.copytree(started()[0], self.folder)
        self.write("hosts/web/host.nix", HIDDEN)
        self.write("people/alice/person.nix").chmod(0o755)
        self.write("copied", STALE)
        self.write("people/alice/copied")
        (self.folder / "hosts/new").mkdir()
        (self.folder / "result").symlink_to("/nix/store/gone")

    def write(self, name: str, text: str = "") -> Path:
        file = self.folder / name
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(text, encoding="utf-8")
        return file

    def state(self) -> str:
        asked = ("eval", "--raw", "path:.#lib.copy.state")
        return run(self.nix, *FLAGS, *asked, cwd=self.folder) + "\n"

    def ends(
        self,
        status: int,
        why: str,
        *arguments: str | Path,
        answers: Iterable[Answer] = (TYPED,) * 3,
        by: tuple[str | Path, ...] = (),
    ) -> str:
        command = (*by, started()[1], *(arguments or (self.stick,)))
        ended, said = in_terminal(*command, answers=answers, cwd=self.folder)
        self.assertEqual(status, ended, said)
        self.assertIn(why, said)
        self.assertEqual(status != 0, self.mark.read_text("utf-8") == STALE)
        return said

    def refuses(
        self, status: int, why: str, *arguments: str | Path, **how: object
    ) -> str:
        before = held(self.work)
        said = self.ends(status, why, *arguments, **how)
        self.assertEqual(before, held(self.work))
        return said

    def introduce(self) -> None:
        self.ends(0, "The copy is whole")
        self.today.write_text("of this morning")
        self.mark.write_text(STALE, encoding="utf-8")

    def unasked(
        self, *, by: tuple[str | Path, ...] = (), status: int = 0
    ) -> str:
        ended = subprocess.run(
            (*by, started()[1], self.stick),
            capture_output=True,
            check=False,
            cwd=self.folder,
            start_new_session=True,
            stdin=subprocess.DEVNULL,
            text=True,
            timeout=LIMIT,
        )
        said = ended.stdout + ended.stderr
        self.assertEqual(status, ended.returncode, said)
        self.assertEqual([], list((self.work / "temporary").iterdir()))
        self.assertNotIn("nter passphrase", said)
        self.assertEqual(status != 0, self.mark.read_text("utf-8") == STALE)
        return said

    def stays(self, status: int, why: str, **how: object) -> None:
        before = held(self.work)
        self.assertIn(why, self.unasked(status=status, **how))
        self.assertEqual(before, held(self.work))

    def traced(self, copies: Callable[..., object]) -> list[str]:
        trace = self.work / "trace"
        by = (
            *(pinned("strace^out") / "bin/strace", "--follow-forks"),
            "--decode-fds=path",
            "--trace=/^(rename|unlink),execve,fadvise64,syncfs",
            f"--output={trace}",
        )
        copies(by=by)
        found = STEPS.findall(trace.read_text())
        return ["".join(step) for step in found]

    def opened(self, copy: Path, passphrase: str = TYPED) -> set[str]:
        age, tar = pinned("age") / "bin/age", pinned("gnutar") / "bin/tar"
        opens = (age, "--decrypt", "--identity", self.key, copy)
        lists = f"{shlex.join(map(str, opens))} | TAR_OPTIONS= {tar} --list"
        shell = ("bash", "-c", lists)
        _, said = in_terminal(*shell, answers=(passphrase,), cwd=self.work)
        return {line for line in said.splitlines() if line.startswith("./")}

    def kept(self, number: int) -> Path:
        return self.stick / f"machines-{self.day}-{number:016}.age"

    def drafts(self) -> list[Path]:
        return list(self.stick.glob(".machines.*"))


class CopyTest(Copying):
    def expect_device(self) -> None:
        device = json.loads((self.folder / STICK).read_text("utf-8"))
        sums = hashlib.sha256(self.key.read_bytes()).hexdigest()
        opens = device.pop("opens")
        self.assertRegex(opens, r"^age1pq1[0-9a-z]{1950,}$")
        confirms = hashlib.sha256(f"{opens}\n".encode()).hexdigest()
        self.assertEqual(f"{confirms}\n", self.proof.read_text("utf-8"))
        self.assertEqual({"key": sums, "lists": "", "version": 1}, device)

    def test_the_command_of_the_guide_gives_the_stick_a_key_and_a_copy(
        self,
    ) -> None:
        command = typed_in("Copy Your Folder to a Stick", "path:.#copy")
        command = command.replace("nix", self.nix, 1)
        command = command.replace("<stick>", shlex.quote(str(self.stick)))
        self.today.unlink()
        before = held(self.folder)
        shell = ("bash", "-c", command)
        status, said = in_terminal(
            *shell, answers=(TYPED,) * 3, cwd=self.folder
        )
        self.assertEqual(0, status, said)
        self.assertEqual(3, len(PROMPT.findall(said.encode())), said)
        self.assertIn(f"The copy is whole, in:\r\n  {self.today}\r\n", said)
        self.assertNotIn("older copies", said)
        self.assertNotIn("This stick has", said)
        self.assertNotIn(WAITS, said)
        self.assertEqual(
            {self.today, self.key, self.proof}, set(self.stick.iterdir())
        )
        for file in (self.today, self.key):
            sealed = file.read_bytes()
            self.assertTrue(sealed.startswith(b"age-encryption.org/v1\n"))
            self.assertNotIn(HIDDEN.encode(), sealed)
        self.assertIn(b"-> scrypt ", self.key.read_bytes())
        self.assertIn(b"-> mlkem768x25519 ", self.today.read_bytes())
        self.assertEqual(self.state(), self.mark.read_text("utf-8"))

        self.expect_device()
        after = held(self.folder)
        new = {name: after[name] for name in ("copied", "devices", STICK)}
        self.assertEqual(before | new, after)

    def test_an_older_copy_with_no_change_is_named_to_be_deleted(self) -> None:
        self.write(".monad-folder-history", "of a copy taken back")
        for day in ("01-01", "01-01-0000000000000012", "02-01"):
            (self.stick / f"machines-2026-{day}.age").touch()
        others = {
            self.stick / f"machines-{name}.age"
            for name in (
                "9999-01-01",
                "9999-01-01-0000000000000001",
                "2026-01-01-1234567890123456",
                "2026-01-01-00000000000000ff",
            )
        }
        for file in others:
            file.touch()
        said = self.ends(0, "bring back each key", "--", self.stick)
        self.assertIn("which may be newer. Delete one only", said)
        removes = re.findall(r"^  (rm .*)\r$", said, re.MULTILINE)
        run("bash", "-c", "\n".join(removes))
        self.assertNotIn("./.monad-folder-history", self.opened(self.today))
        self.assertEqual(
            {self.today, self.key, self.proof, *others},
            set(self.stick.iterdir()),
        )

    def test_a_copy_of_the_same_day_stays_and_is_named(self) -> None:
        self.write("hosts/lost/host.nix", HIDDEN)
        self.ends(0, "The copy is whole")
        both = self.today.read_bytes()
        shutil.rmtree(self.folder / "hosts/lost")
        for number in (2, 3):
            self.mark.write_text(STALE, encoding="utf-8")
            said = self.unasked()
            self.assertIn(f"The copy is whole, in:\n  {self.today}\n", said)
            _, named = said.split("each key that you took out since.")
            wanted = [
                f"  rm -- {shlex.quote(str(self.kept(one)))}"
                for one in range(1, number + 1)
            ]
            removes = re.findall(r"^  rm -- .*$", named, re.MULTILINE)
            self.assertEqual(wanted, sorted(removes))
        self.assertEqual("of this morning", self.kept(1).read_text())
        self.assertEqual(both, self.kept(2).read_bytes())
        for copy, holds in (
            (self.today, False),
            (self.kept(3), False),
            (self.kept(2), True),
        ):
            listed = self.opened(copy)
            self.assertEqual(holds, "./hosts/lost/host.nix" in listed)
            self.assertIn("./hosts/web/host.nix", listed)
        names = [file.name for file in sorted(self.stick.iterdir())]
        ends = [self.today.name, self.key.name, self.proof.name]
        self.assertEqual(ends, names[-3:])
        self.assertEqual(6, len(names))

    def test_a_place_that_is_not_on_a_stick_is_refused(self) -> None:
        for name, source, status, why in (
            ("STICK", "tmpfs", 73, "on a disk of this PC, or in its memory"),
            ("STICK", DISKS["OWN"], 73, "on a disk of this PC, or in its"),
            ("STICK", DISKS["ROOT"], 73, "on a disk of this PC, or in its"),
            ("STICK", "", 69, "findmnt, of util-linux, does not tell the disk"),
            ("NAME", " vfat", 69, "lsblk, of util-linux, finds no UUID on"),
            ("NAME", "", 69, "lsblk, of util-linux, does not tell the name"),
            ("NAME", "../a vfat", 69, "lsblk, of util-linux, finds no UUID"),
        ):
            with (
                self.subTest(source),
                mock.patch.dict(os.environ, {name: source}),
            ):
                said = self.refuses(status, why)
                self.assertNotIn("nter passphrase", said)

    def test_a_passphrase_that_does_not_open_the_key_is_refused(self) -> None:
        wrong = (TYPED, TYPED, "other words")
        self.refuses(65, "the passphrase does not open it", answers=wrong)
        self.refuses(65, "didn't match", answers=wrong[1:])

    def test_what_breaks_while_it_asks_makes_no_copy(self) -> None:
        large = self.write("people/a", LARGE)
        answers = (lambda: large.chmod(0), TYPED, TYPED)
        self.ends(65, "is not read whole", answers=answers)
        self.assertEqual("of this morning", self.today.read_text())
        self.assertEqual([], self.drafts())
        large.unlink()
        self.key.unlink()
        goes = (TYPED, lambda: shutil.rmtree(self.stick))
        self.ends(65, "the stick gets no key", answers=goes)

    def test_a_machine_that_comes_meanwhile_is_told_by_the_mark(self) -> None:
        before = self.state()
        comes = (TYPED, TYPED, lambda: self.write("hosts/new/host.nix"))
        self.ends(0, "whole", answers=comes)
        self.assertEqual(before, self.mark.read_text("utf-8"))
        self.assertNotEqual(before, self.state())

    def test_a_stop_at_each_question_leaves_nothing(self) -> None:
        for asked, stop, status in (
            (0, signal.SIGINT, 130),
            (1, signal.SIGHUP, 129),
            (2, signal.SIGTERM, 143),
        ):
            with self.subTest(stop):
                answers = (*(TYPED,) * asked, stop)
                self.refuses(status, "nter passphrase", answers=answers)

    def test_what_it_cannot_do_is_refused_before_it_asks(self) -> None:
        inside = self.folder / "hosts"
        linked = self.work / "linked"
        linked.symlink_to(inside)
        locked = self.work / "locked"
        locked.mkdir(mode=0o555)
        for status, why, *arguments in (
            (64, "found 0 arguments", "--"),
            (64, "unknown option: --alone", "--alone"),
            (64, "found 2 arguments", self.stick, self.stick),
            (73, "no folder of a stick", self.work / "none"),
            (73, "no folder of a stick", self.today),
            (73, "stays out of the folder", "."),
            (73, "stays out of the folder", inside),
            (73, "stays out of the folder", linked),
        ):
            with self.subTest(why, arguments=arguments):
                said = self.refuses(status, why, *arguments)
                self.assertNotIn("nter passphrase", said)
        self.stick.chmod(0o555)
        said = self.refuses(73, "the stick cannot be written")
        self.assertNotIn("nter passphrase", said)
        self.stick.chmod(0o755)

    def test_a_folder_that_is_not_the_one_of_an_owner_is_refused(self) -> None:
        flake, lock = self.folder / "flake.nix", self.folder / "flake.lock"
        for status, why, spoils in (
            (65, "does not evaluate", lock.unlink),
            (65, "does not evaluate", lambda: flake.write_text("{ }")),
            (65, "a key is in this folder", lambda: self.write("k", KEY)),
            (66, "not the folder", flake.unlink),
            (66, "not the folder", lambda: self.write("contracts/host/a")),
            (73, "cannot be written", lambda: self.folder.chmod(0o555)),
        ):
            with self.subTest(why):
                spoils()
                said = self.refuses(status, why)
                self.assertNotIn("nter passphrase", said)
                self.folder.chmod(0o755)
                shutil.rmtree(self.folder)
                self.fill()

    def test_the_command_of_the_guide_gives_the_folder_back(self) -> None:
        self.ends(0, "whole")
        whole = held(self.folder)
        del whole["copied"]
        command = typed_in("Start Again on a New PC", "nixpkgs#age")
        for word, value in (
            (f"{FETCHES}nixpkgs#age --", str(pinned("age") / "bin/age")),
            ("<stick>", shlex.quote(str(self.stick))),
            ("<date>", self.today.stem.removeprefix("machines-")),
        ):
            self.assertIn(word, command)
            command = command.replace(word, value)
        os.environ |= {"PATH": self.path, "TAR_OPTIONS": ""}

        for passphrase, there, wanted in (
            (TYPED, {}, whole),
            (TYPED, {"flake.lock": "newer"}, whole),
            ("other words", {}, {}),
        ):
            with (
                self.subTest(passphrase, there=there),
                TemporaryDirectory(dir=self.work) as new,
            ):
                for name, text in there.items():
                    Path(new, name).write_text(text, encoding="utf-8")
                kept = held(Path(new))
                shell = ("bash", "-c", command)
                status, said = in_terminal(
                    *shell, answers=(passphrase,), cwd=Path(new)
                )
                self.assertEqual(bool(wanted), status == 0, said)
                self.assertEqual(wanted | kept, held(Path(new)))


class StickTest(Copying):
    def test_a_stick_that_the_folder_knows_asks_nothing(self) -> None:
        self.introduce()
        known = held(self.folder / "devices")
        self.write("hosts/new/host.nix", HIDDEN)
        self.write("devices/desk.json", "{}")
        self.unasked()
        first = self.today.read_bytes()
        listed = self.opened(self.today)
        self.assertLessEqual(
            {"./hosts/new/host.nix", f"./{STICK}", "./devices/desk.json"},
            listed,
        )
        self.assertNotIn("./copied", listed)
        self.assertNotIn("./flake.nix", self.opened(self.today, "other words"))

        self.mark.write_text(STALE, encoding="utf-8")
        self.ends(0, "The copy is whole", answers=())
        self.assertNotEqual(first, self.today.read_bytes())
        self.assertEqual(listed, self.opened(self.today))
        (self.folder / "devices/desk.json").unlink()
        self.assertEqual(known, held(self.folder / "devices"))

    def test_with_no_terminal_it_gives_a_stick_no_key(self) -> None:
        self.stays(66, WITHOUT)
        self.introduce()
        device, key = self.folder / STICK, self.key.read_bytes()
        said = json.loads(device.read_text("utf-8"))
        self.key.write_bytes(key[:-1] + bytes([key[-1] ^ 1]))
        self.stays(66, WITHOUT)
        self.key.unlink()
        self.stays(66, WITHOUT)
        self.key.write_bytes(key)
        for text, why in (
            (json.dumps(said | {"version": 2}), "a newer monad wrote"),
            ("{", "does not read"),
        ):
            with self.subTest(why):
                device.write_text(text, encoding="utf-8")
                self.stays(65, why)
                self.refuses(65, why, answers=())
        device.unlink()
        self.stays(66, WITHOUT)

    def test_a_folder_learns_the_key_of_a_stick_by_its_passphrase(self) -> None:
        self.introduce()
        device = self.folder / STICK
        known, key = device.read_bytes(), self.key.read_bytes()
        device.unlink()
        self.refuses(65, "the passphrase does not open", answers=("other",))
        asked = f"T{WITHOUT[1:]}. Type the passphrase of the stick."
        self.ends(0, asked, answers=(TYPED,))
        self.assertEqual(known, device.read_bytes())
        self.assertEqual(key, self.key.read_bytes())
        self.assertIn("./flake.nix", self.opened(self.today))

    def test_a_key_that_the_stick_does_not_confirm_gets_no_copy(self) -> None:
        self.introduce()
        device, proof = self.folder / STICK, self.proof.read_bytes()
        known = device.read_bytes()
        named = json.loads(known)
        other = json.dumps(named | {"opens": another_key()[1]})
        both = json.dumps(json.loads(other) | {"key": "0" * 64})
        without = json.dumps({**named, "opens": None})
        typed = f"cd '{self.folder}' && {started()[1]} STICK"
        by_it = f"by the passphrase of the stick: {typed}\n"
        for harm, harms in (
            ("another key", lambda: device.write_text(other, "utf-8")),
            ("another key and its hash", lambda: device.write_text(both)),
            ("no key", lambda: device.write_text(without, "utf-8")),
            ("no hash", self.proof.unlink),
            ("an empty hash", lambda: self.proof.write_bytes(b"")),
            ("a hash cut short", lambda: self.proof.write_bytes(proof[:-2])),
            (
                "a longer hash",
                lambda: self.proof.write_bytes(proof[:-1] + b"0\n"),
            ),
            ("a hash that is closed", lambda: self.proof.chmod(0)),
            ("a hash that is a folder", self.replace_the_hash),
        ):
            with self.subTest(harm):
                harms()
                self.stays(66, f"t{DOUBTED} Copy once in a terminal, {by_it}")
                said = self.refuses(65, "does not open", answers=("other",))
                self.assertIn(f"T{DOUBTED} Type the passphrase of", said)
                self.assertNotRegex(said, "No such file|s a directory")
                if self.proof.is_dir():
                    self.refuses(73, f"cannot write: {self.proof}")
                    self.proof.rmdir()
                self.ends(0, "The copy is whole", answers=(TYPED,))
                self.assertEqual(known, device.read_bytes())
                self.assertEqual(proof, self.proof.read_bytes())
                self.assertIn("./flake.nix", self.opened(self.today))
                self.mark.write_text(STALE, encoding="utf-8")
                self.unasked()
                self.mark.write_text(STALE, encoding="utf-8")

    def test_no_more_than_a_hash_is_read_from_the_stick(self) -> None:
        self.introduce()
        os.truncate(self.proof, 1 << 40)
        self.unasked(by=("timeout", "--signal=KILL", "40"))

    def test_a_stick_too_full_for_the_hash_is_told(self) -> None:
        self.introduce()
        self.proof.unlink()
        full = self.work / "bin/mktemp"
        full.write_text(
            '#!/usr/bin/env bash\nln -s /dev/full "$2"; echo "$2"\n'
        )
        full.chmod(0o755)
        self.refuses(73, f"cannot write: {self.proof}", answers=(TYPED,))

    def replace_the_hash(self) -> None:
        self.proof.unlink()
        self.proof.mkdir()

    def test_what_breaks_meanwhile_leaves_the_copy_from_before(self) -> None:
        self.introduce()
        slow = "--inject=syncfs:delay_enter=3000000:when=1"
        by = (
            *(pinned("strace^out") / "bin/strace", "--follow-forks"),
            *(slow, f"--output={os.devnull}"),
        )
        before = held(self.stick)

        def changes() -> None:
            end = time.monotonic() + LIMIT
            while time.monotonic() < end:
                if any(file.stat().st_size for file in self.drafts()):
                    self.write("hosts/web/host.nix")
                    return
                time.sleep(0.01)

        meanwhile = threading.Thread(target=changes)
        meanwhile.start()
        said = self.unasked(by=by, status=65)
        meanwhile.join()
        self.assertRegex(said, r"host\.nix: (Size|Mod time) differs")
        self.assertIn("no copy is made", said)
        self.assertEqual(before, held(self.stick))

        locked = self.write("people/a", LARGE)
        locked.chmod(0)
        self.stays(66, "grep cannot read every file of")

    def test_a_stick_that_does_not_keep_the_copy_is_told(self) -> None:
        by = (
            *(pinned("strace^out") / "bin/strace", "--follow-forks"),
            *("--inject=syncfs:error=EIO", f"--output={os.devnull}"),
        )
        self.refuses(73, "did not reach the stick", by=by)
        self.introduce()
        self.stays(73, "did not reach the stick", by=by)
        by = (*by, f"--trace-path={self.today}")
        self.unasked(by=by, status=73)

    def test_a_place_that_is_taken_is_told(self) -> None:
        self.introduce()
        self.today.unlink()
        self.today.mkdir()
        self.stays(73, f"cannot write: {self.today}")
        self.today.rmdir()
        self.mark.unlink()
        note = self.write("copied/note", STALE)
        with mock.patch.object(self, "mark", note):
            said = self.unasked(status=73)
        self.assertIn(f"the copy is whole, in {self.today}, but", said)
        self.assertEqual([], list(self.folder.glob(".copied.*")))

    def test_each_step_comes_after_the_one_before_is_on_the_stick(self) -> None:
        reads = ["syncfs", "fadvise64", "--decrypt"]
        put = [self.key.name, "syncfs", self.proof.name, "syncfs"]
        sealed = [*reads, *put, Path(STICK).name]
        copied = [self.today.name, "syncfs", "copied"]
        for number, before in ((1, sealed), (2, [])):
            self.mark.write_text(STALE, encoding="utf-8")
            steps = self.traced(lambda by: self.ends(0, "whole", by=by))
            kept = [*reads, self.kept(number).name, "syncfs"]
            self.assertEqual([*before, *kept, *copied], steps)


class Keeping(Copying):
    def git(self, *arguments: str | Path) -> str:
        who = ("-c", "user.name=alice", "-c", "user.email=alice@example.org")
        env = ("env", "--unset=GIT_DIR", "GIT_CONFIG_GLOBAL=/dev/null")
        git = (*env, pinned("gitMinimal") / "bin/git")
        return run(*git, *who, *arguments, cwd=self.folder).strip()

    def unlocked(self) -> str:
        age = str(pinned("age") / "bin/age")
        opens = (age, "--decrypt", self.key)
        _, said = in_terminal(*opens, answers=(TYPED,), cwd=self.work)
        return said.replace("\r\n", "\n")

    def begin_history(self, signs: str = DESK) -> str:
        history = self.work / "state/history"
        history.parent.mkdir()
        begins = ("--quiet", "--object-format=sha256", "--bare")
        named = ("--initial-branch=folder", history)
        self.git("init", *begins, *named)
        self.git("--git-dir", history, "config", "core.bare", "false")
        logs = ("config", "core.logAllRefUpdates", "always")
        self.git("--git-dir", history, *logs)
        (history / "info/attributes").write_text(ATTRIBUTES)
        self.write(".git", f"gitdir: {history}\n")
        self.write("devices/desk.json", f'{{ "signs": "{signs}" }}')
        return self.give("the first")

    def give(self, subject: str) -> str:
        self.git("add", "--force", "--all", "--", ".", ":(exclude,top)copied")
        self.git("commit", "--quiet", "--allow-empty", "--message", subject)
        self.git("update-ref", "refs/monad/folder", "HEAD")
        return self.git("rev-parse", "HEAD")

    def copy_of(self, change: str, day: str | None = None) -> Path:
        name = f"machines-{day or self.day}-{change[:16]}.age"
        return self.stick / name

    def introduce_with_history(self, change: str) -> None:
        self.ends(0, "The copy is whole")
        self.copy_of(change).write_text("of this morning")
        self.mark.write_text(STALE, encoding="utf-8")

    def lose_the_folder(self) -> None:
        for name in ("devices", "hosts", "people"):
            shutil.rmtree(self.folder / name)
        (self.folder / ".git").unlink()
        shutil.rmtree(self.work / "state")

    def take_back(self, old: Path) -> None:
        age, tar = pinned("age") / "bin/age", pinned("gnutar") / "bin/tar"
        opens = (age, "--decrypt", "--identity", self.key, old)
        takes = f"TAR_OPTIONS= {tar} --extract --skip-old-files"
        shell = f"{shlex.join(map(str, opens))} | {takes}"
        status, said = in_terminal(
            *("bash", "-c", shell), answers=(TYPED,), cwd=self.folder
        )
        self.assertEqual(0, status, said)

    def replace_by_link(self, name: str) -> None:
        (self.folder / name).unlink()
        (self.folder / name).symlink_to("/nix/store/gone")

    def say_that_it_is_mine(self) -> None:
        guide = (MODULE / "installer/README.md").read_text("utf-8")
        steps = guide.split("\n## Start Again on a New PC\n")[1]
        [typed] = re.findall(r"^ *(git add .*)$", steps, re.MULTILINE)
        self.git("config", "user.name", "alice")
        self.git("config", "user.email", "alice@example.org")
        git = pinned("gitMinimal") / "bin"
        shell = f"unset GIT_DIR; export GIT_CONFIG_GLOBAL=/dev/null PATH={git}"
        run("bash", "-c", f"{shell}; {typed}", cwd=self.folder)
        self.git("update-ref", "refs/monad/folder", "HEAD")


class HistoryTest(Keeping):
    def test_only_the_copies_that_the_history_follows_go(self) -> None:
        first = self.begin_history()
        self.ends(0, "The copy is whole")
        second = self.give("the second")
        self.write("hosts/web/host.nix", HIDDEN * 2)
        last = self.give("the last")
        ahead = self.git(
            "commit-tree", "-p", last, "-m", "-", f"{last}^{{tree}}"
        )
        self.copy_of(first).rename(self.copy_of(first, "2026-01-01"))
        gone = [self.copy_of(second, "2026-01-02")]
        stay = [
            self.today,
            self.stick / f"machines-2026-01-03-{'0' * 16}.age",
            self.copy_of(ahead, "2026-01-04"),
        ]
        for file in (*gone, *stay, self.stick / ".machines.cutbefore0"):
            file.touch()
        said = self.unasked()
        self.assertEqual(
            {*stay, self.copy_of(last), self.key, self.proof},
            set(self.stick.iterdir()),
        )
        _, unknown = said.split("copies, which may be newer. Delete one only")
        for file in stay:
            self.assertIn(f"\n  {shlex.quote(str(file))}\n", unknown)
        self.assertNotIn("rm --", said)
        self.assertNotIn(WAITS, said)
        listed = self.opened(self.copy_of(last))
        self.assertIn("./hosts/web/host.nix", listed)
        self.assertNotIn("./.git", listed)

    def test_a_history_that_does_not_read_leaves_the_stick_alone(self) -> None:
        change = self.begin_history()
        self.introduce_with_history(change)
        history = self.work / "state/history"
        name = history / "refs/monad/folder"
        held, away = name.read_bytes(), history.with_name("away")
        lost = history / "objects" / change[:2] / change[2:]
        unread = f"{UNREAD}failed to look up reference: "
        for harm, harms, mends, told in (
            (
                "a name cut short",
                lambda: name.write_bytes(b""),
                lambda: name.write_bytes(held),
                unread,
            ),
            (
                "a name that is closed",
                lambda: name.chmod(0),
                lambda: name.chmod(0o600),
                unread,
            ),
            (
                "a name that leads nowhere",
                lambda: name.write_bytes(b"ref: refs/heads/nothing\n"),
                lambda: name.write_bytes(held),
                f"{UNREAD}the name of its last change leads nowhere. The",
            ),
            (
                "a name that is lost",
                lambda: name.rename(away),
                lambda: away.rename(name),
                f"{UNREAD}the name of its last change is lost. The stick stays",
            ),
            (
                "no history where the folder says",
                lambda: history.rename(away),
                lambda: away.rename(history),
                f"{UNREAD}gitfile does not point to a valid repository: ",
            ),
            (
                "no change where the name says",
                lambda: lost.rename(away),
                lambda: away.rename(lost),
                "does not give back its last change",
            ),
        ):
            with self.subTest(harm):
                harms()
                self.stays(66, told)
                said = self.refuses(66, told, answers=())
                self.assertNotIn("nter passphrase", said)
                mends()
        self.unasked()

    def test_every_name_of_a_history_lost_leaves_the_stick_alone(self) -> None:
        self.introduce_with_history(self.begin_history())
        self.git("pack-refs", "--all")
        (self.work / "state/history/packed-refs").write_bytes(b"")
        self.stays(66, f"{UNREAD}the name of its last change is lost. The")

    def test_a_history_with_no_change_yet_is_none(self) -> None:
        self.begin_history()
        self.git("update-ref", "-d", "refs/monad/folder")
        log = self.work / "state/history/logs/refs/monad/folder"
        log.parent.mkdir(exist_ok=True)
        log.touch()
        said = self.ends(0, f"The copy is whole, in:\r\n  {self.today}\r\n")
        self.assertNotIn("error:", said)

    def test_a_history_with_no_change_yet_leaves_the_key_of_one(self) -> None:
        self.introduce_with_history(self.begin_history())
        self.git("update-ref", "-d", "refs/monad/folder")
        self.stays(66, WITHOUT)
        told = "this folder has no change in its history yet, and this stick"
        self.refuses(66, told, answers=(TYPED,))

    def test_a_copy_of_the_same_change_takes_its_place(self) -> None:
        change = self.begin_history()
        self.introduce_with_history(change)
        self.unasked()
        self.assertEqual(
            {self.today, self.key, self.proof, self.copy_of(change)},
            set(self.stick.iterdir()),
        )

    def test_a_copy_that_breaks_leaves_the_older_one(self) -> None:
        first = self.begin_history()
        self.introduce_with_history(first)
        self.give("the second")
        before = held(self.stick)
        by = (
            *(pinned("strace^out") / "bin/strace", "--follow-forks"),
            *("--inject=syncfs:error=EIO", f"--output={os.devnull}"),
        )
        self.unasked(by=by, status=73)
        self.assertEqual(before, held(self.stick))

    def test_the_older_copy_is_gone_from_the_stick_before_the_mark(
        self,
    ) -> None:
        first = self.begin_history()
        self.introduce_with_history(first)
        last = self.give("the second")
        steps = self.traced(self.unasked)
        reads = ["syncfs", "fadvise64", "--decrypt"]
        put = [self.copy_of(last).name, "syncfs"]
        gone = [self.copy_of(first).name, "syncfs"]
        self.assertEqual([*reads, *put, *gone, "copied"], steps)

    def test_an_older_copy_that_stays_is_told(self) -> None:
        self.introduce_with_history(self.begin_history())
        (self.copy_of(self.give("the second"), "2026-01-01") / "x").mkdir(
            parents=True
        )
        said = self.unasked(status=73)
        self.assertIn("but the older ones stay on the stick", said)

    def test_an_edit_that_waits_replaces_nothing(self) -> None:
        change = self.begin_history()
        self.introduce_with_history(change)
        (self.folder / "hosts/new").rmdir()
        kept = self.state()
        shutil.rmtree(self.folder / "hosts")
        self.write("people/alice/person.nix", "half an edit")
        self.write(".gitattributes", "* export-ignore text eol=crlf\n")
        self.assertIn(f"{WAITS}.gitattributes and ", self.unasked())
        self.assertEqual(kept, self.mark.read_text("utf-8"))
        self.assertNotEqual(kept, self.state())
        listed = self.opened(self.copy_of(change))
        self.assertIn("./hosts/web/host.nix", listed)
        self.assertNotIn("./.gitattributes", listed)

    def test_a_folder_taken_back_is_in_the_next_copy(self) -> None:
        change = self.begin_history()
        self.introduce_with_history(change)
        self.unasked()
        old = self.copy_of("lost", "2026-01-01")
        self.copy_of(change).rename(old)
        self.lose_the_folder()
        self.write("hosts/new/host.nix")
        self.begin_history("ssh-ed25519 AAAAnew")

        self.take_back(old)
        self.mark.write_text(STALE, encoding="utf-8")
        self.assertIn(WITHOUT, self.unasked(status=66))
        sealed = self.key.read_bytes()
        self.ends(65, "only once the folder is whole", answers=(TYPED,))
        self.assertEqual(sealed, self.key.read_bytes())
        self.say_that_it_is_mine()
        said = self.ends(0, "one of this folder", answers=(TYPED,) * 4)
        listed = re.findall(r"^# device (.*)$", self.unlocked(), re.MULTILINE)
        self.assertEqual(["ssh-ed25519 AAAAnew desk"], listed)
        self.assertNotIn(WAITS, said)
        self.assertIn(str(old), said)
        change = self.git("rev-parse", "refs/monad/folder")
        self.assertLessEqual(
            {"./hosts/new/host.nix", "./hosts/web/host.nix", f"./{STICK}"},
            self.opened(self.copy_of(change)),
        )

    def test_each_edit_that_waits_is_told(self) -> None:
        self.introduce_with_history(self.begin_history())
        (self.folder / "hosts/web/résult").symlink_to("/nix/store/gone")
        self.assertNotIn(WAITS, self.unasked())
        for change, told in (
            (lambda: self.replace_by_link("flake.lock"), "flake.lock. "),
            (
                lambda: (self.folder / "notes.txt").symlink_to("/elsewhere"),
                "notes.txt and 1 more. ",
            ),
            (lambda: self.write(".monad-folder-half"), "txt and 1 more. "),
            (lambda: (self.folder / "flake.nix").chmod(0o755), "2 more. "),
        ):
            change()
            self.mark.write_text(STALE, encoding="utf-8")
            self.assertRegex(self.unasked(), f"{WAITS}.*{re.escape(told)}")

    def test_nix_never_reads_the_history(self) -> None:
        calls = "monad.lib.machines"
        alone = "assert !builtins.pathExists ./.monad-folder-history;"
        flake = (self.folder / "flake.nix").read_text("utf-8")
        self.write("flake.nix", flake.replace(calls, f"{alone} {calls}"))
        change = self.begin_history()
        self.introduce_with_history(change)
        self.unasked()
        listed = self.opened(self.copy_of(change))
        self.assertIn("./.monad-folder-history", listed)

    def test_a_folder_named_as_the_history_stops_the_copy(self) -> None:
        self.introduce_with_history(self.begin_history())
        self.write(".monad-folder-history/planted")
        self.give("a folder of that name")
        before = held(self.stick)
        self.assertIn("cannot write: ", self.unasked(status=73))
        self.assertEqual(before, held(self.stick))

    def hold_once(self, content: bytes, size: int) -> str:
        file = self.folder / "once"
        file.write_bytes(content)
        os.truncate(file, size)
        self.give("a large file")
        file.unlink()
        self.mark.write_text(STALE, encoding="utf-8")
        return self.give("without it")

    def test_a_copy_that_no_new_pc_takes_back_leaves_the_older(self) -> None:
        self.assertIn(
            f"largest = {LARGEST >> 20} << 20\n",
            (MODULE / RESTORES).read_text("utf-8"),
        )
        older = self.copy_of(self.begin_history())
        self.introduce_with_history(older.stem[-16:])
        first, before = self.git("rev-parse", "HEAD"), held(self.stick)
        noise = os.urandom(LARGEST)
        for content, size, status in (
            (b"", LARGEST + 1, 65),
            (noise, LARGEST, 65),
            (noise, LARGEST - (1 << 20), 65),
            (b"", LARGEST, 0),
            (noise, LARGEST - (2 << 20), 0),
        ):
            with self.subTest(size=size, status=status):
                packs = "0" if content else "1"
                self.git("config", "core.compression", packs)
                copy = self.copy_of(self.hold_once(content, size))
                said = self.unasked(status=status)
                if status:
                    self.assertIn("larger than the 256 MiB that a new", said)
                    self.assertEqual(before, held(self.stick))
                else:
                    self.assertLessEqual(copy.stat().st_size, LARGEST)
                self.assertEqual(status != 0, older.exists())
                self.git("reset", "--quiet", "--hard", first)

    def test_a_folder_too_large_asks_nothing(self) -> None:
        self.begin_history()
        self.hold_once(b"", LARGEST + 1)
        head = self.git("rev-parse", "HEAD")
        said = self.refuses(65, "larger than the 256 MiB", answers=())
        self.assertNotIn("nter passphrase", said)
        self.assertEqual(head, self.git("rev-parse", "HEAD"))

    def test_a_copy_has_the_day_of_its_change(self) -> None:
        self.begin_history()
        with mock.patch.dict(
            os.environ, {"GIT_COMMITTER_DATE": "2026-02-03T12:00:00+0100"}
        ):
            change = self.give("of another day")
        self.ends(0, "The copy is whole")
        self.assertTrue(self.copy_of(change, "2026-02-03").exists())
        self.assertFalse(self.copy_of(change).exists())

    def test_a_new_stick_waits_for_the_history_too(self) -> None:
        self.begin_history()
        held = (self.work / "state/held").open("w")
        self.addCleanup(held.close)
        early: list[bool] = []

        def release() -> None:
            early.append((self.folder / STICK).exists())
            fcntl.flock(held, fcntl.LOCK_UN)

        later = threading.Timer(5, release)

        def hold() -> None:
            fcntl.flock(held, fcntl.LOCK_EX)
            later.start()

        self.ends(0, "The copy is whole", answers=(TYPED, TYPED, hold))
        later.join()
        self.assertEqual([False], early)

    def test_a_stick_that_is_not_copied_by_itself_says_so(self) -> None:
        self.begin_history()
        with mock.patch.dict(os.environ, {"NAME": f"{UUID} ext4"}):
            self.ends(0, "This stick has ext4, so plugged in it is not copied")
        with mock.patch.dict(os.environ, {"NAME": f"{UUID} exfat"}):
            self.mark.write_text(STALE, encoding="utf-8")
            said = self.ends(0, "The copy is whole", answers=())
        self.assertNotIn("This stick has", said)


class DevicesTest(Keeping):
    def test_the_key_says_which_devices_are_in(self) -> None:
        self.write("devices/bed.json", '{ "signs": "ssh-ed25519 AAAAbed" }')
        self.write("devices/stick-0.json", '{ "opens": "age1pq1abc" }')
        change = self.begin_history()
        self.write("devices/late.json", '{ "signs": "ssh-ed25519 AAAAlate" }')
        self.ends(0, "The copy is whole")
        listed = re.findall(r"^# device (.*)$", self.unlocked(), re.MULTILINE)
        self.assertEqual(["ssh-ed25519 AAAAbed bed", f"{DESK} desk"], listed)
        self.assertEqual([change], self.written_at())

    def test_a_device_that_does_not_read_is_in_no_list(self) -> None:
        for name, signs in (
            ("my pc", DESK),
            ("bed", f"{DESK} x"),
            ("bed", f"{DESK}\\n# device {DESK}"),
            ("bed", "ssh-rsa AAAA"),
        ):
            with self.subTest(name, signs=signs):
                self.write(f"devices/{name}.json", f'{{ "signs": "{signs}" }}')
                self.begin_history()
                self.refuses(65, "the file of a device does not read")
                shutil.rmtree(self.work / "state")
                (self.folder / f"devices/{name}.json").unlink()

    def test_a_stick_of_before_the_history_learns_the_devices(self) -> None:
        self.introduce()
        self.unasked()
        self.mark.write_text(STALE, encoding="utf-8")
        opens = json.loads((self.folder / STICK).read_text("utf-8"))["opens"]
        change = self.begin_history()
        self.assertIn(WITHOUT, self.unasked(status=66))
        self.ends(0, "is not the one of this folder", answers=(TYPED,) * 4)
        self.assertIn(f"# device {DESK} desk\n", self.unlocked())
        known = json.loads((self.folder / STICK).read_text("utf-8"))
        self.assertEqual((opens, change), (known["opens"], known["lists"]))
        for copy in (self.today, self.copy_of(change)):
            self.assertIn("./flake.nix", self.opened(copy))
        self.mark.write_text(STALE, encoding="utf-8")
        self.unasked()

    def test_a_folder_with_no_history_takes_the_devices_out(self) -> None:
        self.introduce_with_history(self.begin_history())
        (self.folder / ".git").unlink()
        self.assertIn(WITHOUT, self.unasked(status=66))
        told = "nobody can tell any more who made its copies, those of before"
        self.refuses(130, told, answers=(TYPED, signal.SIGINT))
        said = self.ends(0, told, answers=(TYPED,) * 4)
        self.assertLess(said.index(told), said.index("Choose the passphrase"))
        self.assertNotIn("# ", self.unlocked().partition("AGE-SECRET-KEY")[2])
        self.mark.write_text(STALE, encoding="utf-8")
        self.unasked()

    def test_another_folder_of_the_same_history_asks_once(self) -> None:
        self.introduce_with_history(self.begin_history())
        sealed = self.key.read_bytes()
        (self.folder / STICK).unlink()
        self.ends(0, "The copy is whole", answers=(TYPED,))
        self.assertEqual(sealed, self.key.read_bytes())

    def test_a_pc_with_another_key_asks_once(self) -> None:
        self.introduce_with_history(self.begin_history())
        self.write("devices/bed.json", '{ "signs": "ssh-ed25519 AAAAbed" }')
        opens = f'{{ "signs": "{DESK}", "opens": "age1pq1abc" }}'
        self.write("devices/desk.json", opens)
        self.give("another device, and a word more of this one")
        self.unasked()
        sealed = self.key.read_bytes()

        self.renews("desk")
        self.assertIn(f"{RENEWED}: desk. When", self.unasked(status=66))
        self.assertEqual(sealed, self.key.read_bytes())
        said = self.ends(0, f"{RENEWED}: desk. When", answers=(TYPED,) * 4)
        self.assertLess(said.index(RENEWED), said.index("Choose the pass"))
        self.assertEqual([f"{DESK}new desk"], self.listed("desk"))
        last = self.git("rev-parse", "refs/monad/folder")
        self.assertEqual([last], self.written_at())
        for given in ("not yet", "with the stick"):
            with self.subTest(given):
                self.mark.write_text(STALE, encoding="utf-8")
                self.unasked()
                self.give(given)
        self.renews("bed", "desk")
        self.assertIn(f"{RENEWED}: bed, desk. When", self.unasked(status=66))

    def test_a_file_of_the_stick_written_again_hides_no_other_key(self) -> None:
        self.introduce_with_history(self.begin_history())
        device = self.folder / STICK
        held = device.read_text("utf-8")
        again = ("", held, json.dumps(json.loads(held)))
        for renewed in (False, True):
            for written in again:
                device.write_text(written, "utf-8")
                self.give("the file of the stick goes, and comes again")
            if not renewed:
                self.renews("desk")
            said = self.unasked(status=66)
            self.assertIn(f"{RENEWED}: desk. When", said)

    def test_no_side_of_a_merge_hides_another_key(self) -> None:
        begins = self.begin_history()
        self.introduce_with_history(begins)
        tip = self.git("rev-parse", "HEAD")
        device = (self.folder / STICK).read_bytes()
        self.git("switch", "--quiet", "--create", "side", begins)
        (self.folder / STICK).write_bytes(device)
        self.renews("desk")
        side = self.git("rev-parse", "HEAD")
        for parents in ((side, tip), (tip, side)):
            with self.subTest(side_first=parents[0] == side):
                joins = (word for one in parents for word in ("-p", one))
                both = ("commit-tree", f"{side}^{{tree}}", *joins, "-m", "-")
                joined = self.git(*both)
                self.git("switch", "--quiet", "-C", "folder", joined)
                self.git("update-ref", "refs/monad/folder", joined)
                self.assertIn(f"{RENEWED}: desk. When", self.unasked(status=66))

    def test_a_stick_that_the_history_never_met_is_asked(self) -> None:
        self.introduce_with_history(self.begin_history())
        self.git("update-ref", "refs/heads/folder", "HEAD^")
        never = "he history of this folder does not say when it met this stick."
        self.stays(66, f"t{never} Copy once in a terminal")
        self.ends(0, f"T{never} Type the pass", answers=(TYPED,))
        self.mark.write_text(STALE, encoding="utf-8")
        self.unasked()

    def renews(self, *names: str) -> None:
        for name in names:
            file = self.folder / f"devices/{name}.json"
            one = json.loads(file.read_text("utf-8"))
            one["signs"] += "new"
            file.write_text(json.dumps(one), encoding="utf-8")
        self.give("another key")
        self.mark.write_text(STALE, encoding="utf-8")

    def written_at(self) -> list[str]:
        return re.findall(r"^# list (.*)$", self.unlocked(), re.MULTILINE)

    def listed(self, name: str) -> list[str]:
        lines = re.findall(r"^# device (.*)$", self.unlocked(), re.MULTILINE)
        return [line for line in lines if line.endswith(f" {name}")]

    def test_a_copy_holds_the_history_of_the_folder(self) -> None:
        change = self.begin_history()
        self.write(".monad-folder-history", "of a copy taken back")
        self.ends(0, "The copy is whole")
        listed = self.opened(self.copy_of(change))
        self.assertIn("./.monad-folder-history", listed)
        self.take("./.monad-folder-history", self.copy_of(change))
        packed = self.work / ".monad-folder-history"
        heads = self.git("bundle", "list-heads", packed)
        self.assertEqual(f"{change} refs/monad/folder", heads)
        self.git("bundle", "verify", "--quiet", packed)

    def test_the_history_keeps_the_stick_as_a_change_by_hand(self) -> None:
        change = self.begin_history()
        self.write("hosts/web/host.nix", "half an edit")
        self.git("add", "--force", "hosts/web/host.nix")
        self.ends(0, "The copy is whole")
        self.assertIn(f"./{STICK}", self.opened(self.copy_of(change)))
        shown = ("show", "--format=%P %s", "--name-only", "HEAD")
        words = "Let the stick of the copy open this folder"
        self.assertEqual(f"{change} {words}\n\n{STICK}", self.git(*shown))
        self.assertEqual(change, self.git("rev-parse", "refs/monad/folder"))
        left = self.git("status", "--short", "--", "hosts")
        self.assertEqual("M  hosts/web/host.nix", left)

        (self.folder / STICK).unlink()
        self.mark.write_text(STALE, encoding="utf-8")
        self.ends(0, "The copy is whole", answers=(TYPED,))
        self.assertEqual(f"{change} {words}\n\n{STICK}", self.git(*shown))

    def test_a_key_that_another_device_named_gets_no_copy(self) -> None:
        self.introduce_with_history(self.begin_history())
        device = self.folder / STICK
        known, thief = device.read_bytes(), self.work / "thief.key"
        made, opens = another_key()
        thief.write_text(made, "utf-8")
        named = json.dumps(json.loads(known) | {"opens": opens})
        device.write_text(named, "utf-8")
        change = self.give("another key for the stick")
        self.stays(66, f"t{PUTS_OUT} Copy once in a terminal")
        said = self.ends(0, f"T{PUTS_OUT} Type the", answers=(TYPED,))
        self.assertNotIn("Choose the passphrase", said)
        self.assertEqual(known, device.read_bytes())
        self.assertEqual(change, self.git("rev-parse", "HEAD^"))
        self.assertEqual("", self.git("status", "--short", "--", STICK))
        self.assertIn(b"no identity matched", self.tried(thief, change))
        self.take(f"./{STICK}", self.copy_of(change))
        self.assertEqual(known, (self.work / STICK).read_bytes())

    def take(self, name: str, copy: Path) -> None:
        age, tar = pinned("age") / "bin/age", pinned("gnutar") / "bin/tar"
        opens = (age, "--decrypt", "--identity", self.key, copy)
        takes = f"TAR_OPTIONS= {tar} --extract {name}"
        shell = f"{shlex.join(map(str, opens))} | {takes}"
        in_terminal("bash", "-c", shell, answers=(TYPED,), cwd=self.work)

    def tried(self, key: Path, change: str) -> bytes:
        opens = ("--decrypt", "--identity", key, self.copy_of(change))
        return subprocess.run(
            (pinned("age") / "bin/age", *opens),
            capture_output=True,
            check=False,
        ).stderr

    def test_a_draft_of_the_folder_takes_no_new_stick(self) -> None:
        change = self.begin_history()
        for leaves in (("-c", "draft"), ("--detach", "folder")):
            with self.subTest(leaves):
                self.git("switch", "--quiet", *leaves)
                said = self.refuses(65, "git switch folder", answers=())
                self.assertNotIn("nter passphrase", said)
                self.git("switch", "--quiet", "folder")
        self.introduce_with_history(change)
        self.git("switch", "--quiet", "-c", "another")
        self.unasked()
        self.assertIn("./flake.nix", self.opened(self.copy_of(change)))


if __name__ == "__main__":
    unittest.main()

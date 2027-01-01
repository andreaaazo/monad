# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests the copy of an owner's folder on a stick, and how it comes back."""

import datetime as dt
import os
import pty
import re
import select
import shlex
import shutil
import signal
import subprocess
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
LARGE = "x" * (1 << 20)
ONLY_BUILDS = """#!/usr/bin/env bash
[[ " $* " == *' build '* ]] || exit 9
exec '{}' "$@"
"""
DISKS = {"ROOT": "/dev/a", "OWN": "/dev/b", "STICK": "systemd-1\n/dev/c"}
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
    r"(?:(syncfs|fadvise64)\(\d+<[^>]*/a stick/"
    r'|rename.*, "[^"]*(machines-[^"]*|copied)").*= 0$'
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


class CopyTest(unittest.TestCase):
    def setUp(self) -> None:
        work = TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.work = Path(work.name).resolve()
        self.folder = self.work / "folder"
        self.fill()
        self.mark = self.folder / "copied"
        self.stick = self.work / "a stick"
        self.stick.mkdir()
        day = dt.datetime.now(dt.UTC).astimezone().date().isoformat()
        self.today = self.stick / f"machines-{day}.age"
        self.today.write_text("of this morning")

        self.nix, self.path = str(shutil.which("nix")), os.environ["PATH"]
        others = self.work / "bin"
        others.mkdir()
        for name in ("age", "nix", "sync", "tar"):
            (others / name).write_text("#!/bin/false\n")
            (others / name).chmod(0o755)
        (others / "nix").write_text(ONLY_BUILDS.format(self.nix))
        (others / "findmnt").write_text(FINDMNT)
        (others / "findmnt").chmod(0o755)
        settled = mock.patch.dict(
            os.environ,
            {
                **DISKS,
                "PATH": f"{others}:{self.path}",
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

    def test_the_command_of_the_guide_leaves_one_copy_and_its_mark(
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
        self.assertIn(f"The copy is whole, in:\r\n  {self.today}\r\n", said)
        self.assertNotIn("older copy", said)
        self.assertEqual([self.today], list(self.stick.iterdir()))
        self.assertTrue(self.today.read_bytes().startswith(b"age-encryption"))
        self.assertNotIn(HIDDEN.encode(), self.today.read_bytes())
        self.assertEqual(self.state(), self.mark.read_text("utf-8"))
        after = held(self.folder)
        self.assertEqual(before | {"copied": after["copied"]}, after)

    def test_an_older_copy_is_named_to_be_deleted(self) -> None:
        for month in (1, 2):
            (self.stick / f"machines-2026-0{month}-01.age").touch()
        said = self.ends(0, "brings back each key", "--", self.stick)
        removes = re.findall(r"^  (rm .*)\r$", said, re.MULTILINE)
        run("bash", "-c", "\n".join(removes))
        self.assertEqual([self.today], list(self.stick.iterdir()))

    def test_the_mark_comes_after_the_copy_is_on_its_disk(self) -> None:
        trace = self.work / "trace"
        traced = (
            *(pinned("strace^out") / "bin/strace", "--follow-forks"),
            *("--decode-fds=path", "--trace=/^rename,execve,fadvise64,syncfs"),
            f"--output={trace}",
        )
        self.ends(0, "whole", by=traced)
        steps = ["".join(step) for step in STEPS.findall(trace.read_text())]
        reads = ["syncfs", "fadvise64", "--decrypt"]
        kept = [self.today.name, "syncfs", "copied"]
        self.assertEqual([*reads, *kept], steps)

    def test_a_place_that_is_not_on_a_stick_is_refused(self) -> None:
        for source, status, why in (
            ("tmpfs", 73, "on a disk of this PC, or in its memory"),
            (DISKS["OWN"], 73, "on a disk of this PC, or in its memory"),
            (DISKS["ROOT"], 73, "on a disk of this PC, or in its memory"),
            ("", 69, "findmnt, of util-linux, does not tell the disk of"),
        ):
            with (
                self.subTest(source),
                mock.patch.dict(os.environ, {"STICK": source}),
            ):
                said = self.refuses(status, why)
                self.assertNotIn("nter passphrase", said)

    def test_a_passphrase_that_does_not_open_it_is_refused(self) -> None:
        wrong = (TYPED, TYPED, "other words")
        self.refuses(65, "the passphrase does not open it", answers=wrong)
        self.refuses(65, "didn't match", answers=wrong[1:])

    def test_what_breaks_meanwhile_leaves_the_copy_from_before(self) -> None:
        large = [self.write(f"people/{name}", LARGE) for name in "ab"]
        before = held(self.stick)
        for asked, why, breaks in (
            (2, "Size differs", lambda: self.write("hosts/web/host.nix")),
            (0, "is not read whole", lambda: [file.chmod(0) for file in large]),
        ):
            with self.subTest(why):
                answers = (*(TYPED,) * asked, breaks, TYPED, TYPED)
                said = self.ends(65, "no copy is made", answers=answers)
                self.assertIn(why, said)
                self.assertEqual(before, held(self.stick))
        self.refuses(66, "grep cannot read every file of")
        for file in large:
            file.unlink()
        goes = (TYPED, lambda: shutil.rmtree(self.stick))
        self.ends(65, "no copy is made", answers=goes)

    def test_a_machine_that_comes_meanwhile_is_told_by_the_mark(self) -> None:
        before = self.state()
        comes = (TYPED, TYPED, lambda: self.write("hosts/new/host.nix"))
        self.ends(0, "whole", answers=comes)
        self.assertEqual(before, self.mark.read_text("utf-8"))
        self.assertNotEqual(before, self.state())

    def test_a_stick_that_does_not_keep_the_copy_is_told(self) -> None:
        by = (
            *(pinned("strace^out") / "bin/strace", "--follow-forks"),
            *("--inject=syncfs:error=EIO", f"--output={os.devnull}"),
        )
        self.refuses(73, "did not reach the stick", by=by)
        by = (*by, f"--trace-path={self.today}")
        self.ends(73, "may not have reached the stick", by=by)

    def test_a_stop_at_each_question_leaves_nothing(self) -> None:
        for asked, stop, status in (
            (0, signal.SIGINT, 130),
            (1, signal.SIGHUP, 129),
            (2, signal.SIGTERM, 143),
        ):
            with self.subTest(stop):
                answers = (*(TYPED,) * asked, stop)
                self.refuses(status, "nter passphrase", answers=answers)

    def test_a_place_that_is_taken_is_told(self) -> None:
        self.today.unlink()
        self.today.mkdir()
        self.refuses(73, f"cannot write: {self.today}")
        self.today.rmdir()
        self.mark.unlink()
        note = self.write("copied/note", STALE)
        with mock.patch.object(self, "mark", note):
            self.ends(73, f"the copy is whole, in {self.today}, but")
        self.assertEqual([], list(self.folder.glob(".copied.*")))

    def test_what_it_cannot_do_is_refused_before_it_asks(self) -> None:
        inside = self.folder / "hosts"
        linked = self.work / "linked"
        linked.symlink_to(inside)
        locked = self.work / "locked"
        locked.mkdir(mode=0o555)
        for status, why, *arguments in (
            (64, "found 0 arguments", "--"),
            (64, "found 2 arguments", self.stick, self.stick),
            (73, "no folder of a stick", self.work / "none"),
            (73, "no folder of a stick", self.today),
            (73, "stays out of the folder", "."),
            (73, "stays out of the folder", inside),
            (73, "stays out of the folder", linked),
            (73, "the stick cannot be written", locked),
        ):
            with self.subTest(why, arguments=arguments):
                said = self.refuses(status, why, *arguments)
                self.assertNotIn("nter passphrase", said)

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


if __name__ == "__main__":
    unittest.main()

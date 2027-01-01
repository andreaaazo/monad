# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import pty
import re
import select
import shlex
import shutil
import subprocess
import tempfile
import threading
import time
import unittest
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
machine prints: another one opens the secrets to someone else.

  sudo nix shell nixpkgs#age --command age-keygen -y /persist/keys/age.txt

"""
FLAGS = (
    "--extra-experimental-features",
    "nix-command flakes",
    "--flake-registry",
    "",
)
OTHER = """#!/usr/bin/env bash
[[ " $* " == *' build '* ]] || exit 9
exec '{nix}' "$@"
"""
FINDMNT = """#!/usr/bin/env bash
[[ $* == "--noheadings --nofsroot --output SOURCE,FSTYPE --target "* ]] ||
  exit 9
case ${!#} in
  */stick/ | */folder-of-keys/) found=${STICK} ;;
  *) found=${PC} ;;
esac
[[ -n ${found} ]] && echo "${found}"
"""
LSBLK = """#!/usr/bin/env bash
case $* in
  "--noheadings --inverse --list --output PATH,TYPE /dev/"*)
    for part in "${@:6}"; do
      echo "${part} crypt"
      case ${part} in
        /dev/a | /dev/b) printf '/dev/first disk\n/dev/second disk\n' ;;
        /dev/c) echo "/dev/usb disk" ;;
        /dev/n) echo "/dev/nameless disk" ;;
        /dev/loop0) echo "/dev/loop0 loop" ;;
        /dev/nbd0p1) echo "/dev/nbd0 disk" ;;
        /dev/ram0 | /dev/zram1) echo "${part} disk" ;;
        *) exit 1 ;;
      esac
    done
    ;;
  "--noheadings --nodeps --list --output PATH,MODEL,SIZE /dev/"*)
    case ${*:6} in
      "/dev/first /dev/second")
        printf '/dev/first   A disk  1T\n/dev/second  A disk  1T\n'
        ;;
      /dev/usb) echo "/dev/usb     A stick 8G" ;;
      *) exit 1 ;;
    esac
    ;;
  *) exit 9 ;;
esac
"""
DISKS = {"PC": "/dev/a btrfs", "STICK": "systemd-1 autofs\n/dev/c vfat"}
UNPINNED = {
    "version": 2,
    "flakes": [
        {
            "from": {"type": "indirect", "id": "nixpkgs"},
            "to": {"type": "path", "path": "/no-registry"},
        }
    ],
}

STABLE = "github:andreaaazo/monad/stable?dir=monados"
FLAKE_MODULES = """{ lib, secretsOf, ... }:
let
  machines =
    folder:
    let
      secrets = secretsOf {
        inherit folder;
        hosts =
          builtins.mapAttrs
            (name: host: {
              config.monad = {
                host.recipient = folder + "/hosts/${name}/key.pub";
                secrets = {
                  inherit (host) enable;
                  values = builtins.mapAttrs (_: file: {
                    file = folder + "/people/${file}";
                  }) host.values;
                };
              };
            })
            (lib.importJSON (folder + "/hosts.json"));
        people = lib.attrNames (
          lib.filterAttrs (_: type: type == "directory") (
            builtins.readDir (folder + "/people")
          )
        );
      };
    in
    {
      apps.x86_64-linux.secrets = secrets.command;
      lib.secrets = { inherit (secrets) plan; };
      nixosConfigurations = secrets.warnOfStrangers { };
    };
in
{
  imports = [
    ./lib.nix
    ./secrets.nix
  ];

  flake.lib = { inherit machines; };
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


def make_monad(module: Path) -> None:
    for path in (
        "flake.lock",
        "flake.nix",
        "flake-modules/lib.nix",
        "flake-modules/secrets.nix",
        "modules/secrets",
        "scripts/folder.bash",
        "scripts/frame.bash",
        "scripts/pinned.bash",
        "scripts/secrets",
    ):
        source = MODULE / path
        target = module / path
        target.parent.mkdir(parents=True, exist_ok=True)
        copy = shutil.copytree if source.is_dir() else shutil.copy
        copy(source, target)
    (module / "flake-modules/default.nix").write_text(
        FLAKE_MODULES, encoding="utf-8"
    )


@cache
def started() -> Path:
    work = tempfile.TemporaryDirectory()
    unittest.addModuleCleanup(work.cleanup)
    folder = Path(work.name).resolve() / "folder"
    module = folder.with_name("monad") / "monados"
    make_monad(module)
    folder.mkdir()
    template = (MODULE / "template/flake.nix").read_text(encoding="utf-8")
    if STABLE not in template:
        message = f"the template does not follow {STABLE}"
        raise AssertionError(message)
    (folder / "flake.nix").write_text(
        template.replace(STABLE, f"path:{module.parent}?dir=monados"),
        encoding="utf-8",
    )
    nix = (str(shutil.which("nix")), *FLAGS)
    run(*nix, "flake", "lock", "path:.", cwd=folder)
    command = "path:.#apps.x86_64-linux.secrets.program"
    program = run(*nix, "eval", "--raw", command, cwd=folder)
    folder.with_name("program").write_text(program, encoding="utf-8")
    return folder


class Folder:
    def __init__(self, path: Path, started: Path) -> None:
        self.path = path
        self.hosts = path / "hosts"
        self.people = path / "people"
        self.owner_pub = self.people / "alice/owner.pub"
        self.neighbour_pub = self.people / "bob/owner.pub"
        self.keys = path.parent / "keys"
        shutil.copytree(started, path)
        self.program = (started.parent / "program").read_text("utf-8")
        (path.parent / ".sops.yaml").write_text("no configuration\n")
        self.keys.mkdir()
        for host in ("alpha", "beta"):
            folder = self.hosts / host
            folder.mkdir(parents=True)
            (folder / "key.pub").write_text(f"{self.key(host)}\n")
        for person in ("alice", "bob"):
            folder = self.people / person
            folder.mkdir(parents=True)
            (folder / "person.nix").write_text("{ }\n")
        self.reads = {
            "alpha": {
                "one": "alice/one.sops.json",
                "two": "alice/two.sops.json",
            },
            "beta": {"two": "alice/two.sops.json"},
        }
        self.declare()

    def declare(self, *, off: str = "") -> None:
        hosts = {
            name: {"enable": name != off, "values": values}
            for name, values in self.reads.items()
        }
        (self.path / "hosts.json").write_text(json.dumps(hosts))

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

    def secrets(
        self,
        *arguments: str | Path,
        answers: Iterable[str] = (),
        cwd: Path | None = None,
        **environment: str,
    ) -> tuple[int, str]:
        return in_terminal(
            self.program,
            *arguments,
            answers=answers,
            cwd=cwd or self.path,
            **environment,
        )

    def owner(
        self, *copies: Path, answers: Iterable[str], person: str = "alice"
    ) -> tuple[int, str]:
        return self.secrets("owner", person, *copies, answers=answers)

    def sync(
        self, *arguments: str | Path, passphrase: str = "", **environment: str
    ) -> tuple[int, str]:
        answers = (passphrase,) if passphrase else ()
        return self.secrets("sync", *arguments, answers=answers, **environment)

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
        self.nix = str(shutil.which("nix"))
        start = started()
        settings = self.work / "nix"
        settings.mkdir()
        (settings / "registry.json").write_text(json.dumps(UNPINNED))
        others = self.work / "bin"
        others.mkdir()
        bootstrap = OTHER.format(nix=self.nix)
        stands = {"findmnt": FINDMNT, "lsblk": LSBLK, "nix": bootstrap}
        unused = ("age", "age-keygen", "cmp", "jq", "sops", "sync")
        for name in (*stands, *unused):
            other = others / name
            other.write_text(stands.get(name, "#!/bin/false\n"))
            other.chmod(0o755)
        nobody = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            **DISKS,
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "NIX_CONFIG_HOME": str(settings),
            "PATH": f"{others}:{os.environ['PATH']}",
            "XDG_CONFIG_HOME": str(settings),
        }
        settled = mock.patch.dict(os.environ, nobody, clear=True)
        settled.start()
        self.addCleanup(settled.stop)
        self.folder = Folder(self.work / "folder", start)
        self.stick = self.work / "stick"
        self.stick.mkdir()
        self.copies = (self.work / "pc.age", self.stick / "owner.age")

    def make_owner(self) -> str:
        status, said = self.folder.owner(*self.copies, answers=(TYPED,) * 3)
        self.assertEqual(status, 0, said)
        return self.folder.owner_pub.read_text().strip()

    def files_beside(self) -> set[str]:
        folders = (self.work, self.stick, self.folder.owner_pub.parent)
        return {str(path) for folder in folders for path in folder.iterdir()}


class OwnerTest(SecretsTest):
    def traced(
        self, *options: str, answers: Iterable[str] = (TYPED,) * 3
    ) -> tuple[int, str]:
        return in_terminal(
            pinned("strace^out") / "bin/strace",
            "--follow-forks",
            *options,
            self.folder.program,
            "owner",
            "alice",
            *self.copies,
            answers=answers,
            cwd=self.folder.path,
        )

    def test_two_equal_copies_open_with_the_passphrase(self) -> None:
        public = self.make_owner()
        self.assertEqual(
            self.copies[0].read_bytes(), self.copies[1].read_bytes()
        )
        for file, mode in (
            *((copy, 0o600) for copy in self.copies),
            (self.folder.owner_pub, 0o644),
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

    def test_the_last_words_name_the_disks_of_each_copy(self) -> None:
        status, said = self.folder.owner(*self.copies, answers=(TYPED,) * 3)
        self.assertEqual(status, 0, said)
        first, second = self.copies
        disks = "/dev/first A disk 1T, /dev/second A disk 1T"
        self.assertIn(f"  {first}, on {disks}\r\n", said)
        self.assertIn(f"  {second}, on /dev/usb A stick 8G\r\n", said)

    def test_a_copy_on_what_is_no_disk_has_its_source(self) -> None:
        with mock.patch.dict(os.environ, {"PC": "rpool/home zfs"}):
            status, said = self.folder.owner(*self.copies, answers=(TYPED,) * 3)
        self.assertEqual(status, 0, said)
        self.assertIn(f"  {self.copies[0]}, on rpool/home\r\n", said)

    def test_two_copies_that_go_together_are_refused(self) -> None:
        before = self.files_beside()
        for name, source, status, why in (
            ("STICK", DISKS["PC"], 73, "both copies are on one disk"),
            ("STICK", "/dev/b vfat", 73, "both copies are on one disk"),
            ("PC", "/dev/a:/dev/c bcachefs", 73, "both copies are on one"),
            ("STICK", "/dev/c:/dev/a bcachefs", 73, "both copies are on one"),
            ("STICK", "udev devtmpfs", 73, "a copy in the memory of this PC"),
            ("STICK", "a ramfs", 73, "a copy in the memory of this PC"),
            ("STICK", "tmpfs tmpfs", 73, "a copy in the memory of this PC"),
            ("PC", "overlay overlay", 73, "a copy in the memory of this PC"),
            ("STICK", "/dev/ram0 ext4", 73, "a copy in the memory of this PC"),
            ("PC", "/dev/zram1 ext4", 73, "a copy in the memory of this PC"),
            ("STICK", "/dev/loop0 ext4", 69, "no disk is below /dev/loop0"),
            ("STICK", "/dev/nbd0p1 ext4", 69, "no disk is below /dev/nbd0p1"),
            ("STICK", "/home/me/.keys fuse.gocryptfs", 69, "fuse.gocryptfs"),
            ("STICK", "portal fuse.portal", 69, "of type fuse.portal"),
            ("PC", "home virtiofs", 69, "of type virtiofs"),
            ("STICK", "/dev/x vfat", 69, "does not tell which disk holds"),
            ("STICK", "/dev/n vfat", 69, "lsblk, of util-linux, does not name"),
            ("STICK", "", 69, "findmnt, of util-linux, does not tell the disk"),
            ("PC", " tmpfs", 69, "findmnt, of util-linux, does not tell what"),
        ):
            with (
                self.subTest(name, source=source),
                mock.patch.dict(os.environ, {name: source}),
            ):
                ended, said = self.folder.owner(
                    *self.copies, answers=(TYPED,) * 3
                )
                self.assertEqual(ended, status, said)
                self.assertIn(why, said)
                self.assertNotIn("nter passphrase", said)
                self.assertEqual(self.files_beside(), before)
        for first, second in (
            ("rpool/home zfs", "rpool/keys zfs"),
            ("nas:/home nfs", "me@nas:keys fuse.sshfs"),
            ("//NAS/home smb3", "nas:/keys nfs4"),
            ("//nas/home cifs", "//nas/keys cifs"),
        ):
            with (
                self.subTest(first, second=second),
                mock.patch.dict(os.environ, {"PC": first, "STICK": second}),
            ):
                ended, said = self.folder.owner(
                    *self.copies, answers=(TYPED,) * 3
                )
                self.assertEqual(ended, 73, said)
                self.assertIn("both copies are on one disk", said)

    def test_two_copies_named_from_the_folder_land_beside_it(self) -> None:
        elsewhere = self.work / "elsewhere"
        (elsewhere / "folder/stick").mkdir(parents=True)
        copies = ("../pc.age", "../stick/pc.age")
        status, said = self.folder.secrets(
            "owner",
            "alice",
            *copies,
            answers=(TYPED,) * 3,
            CDPATH=str(elsewhere / "folder"),
        )
        self.assertEqual(status, 0, said)
        for copy in ("pc.age", "stick/pc.age"):
            self.assertTrue((self.work / copy).is_file(), copy)

    def test_the_copies_reach_their_disks_before_the_owner_is_written(
        self,
    ) -> None:
        trace = self.work / "trace"
        status, said = self.traced(
            *("--decode-fds=path", "--string-limit=4096"),
            "--trace=execve,fadvise64,rename,renameat,renameat2,syncfs",
            f"--output={trace}",
        )
        self.assertEqual(status, 0, said)
        steps = [
            (step, file)
            for call in trace.read_text().splitlines()
            for step, pattern in (
                ("written", r'rename.*/\.owner\..*, "([^"]+)"'),
                ("on disk", r"syncfs\(\d+<(.+)>\)\s+= 0$"),
                ("out of memory", r"fadvise64\(\d+<(.+)>, .*DONTNEED\)\s+= 0$"),
                ("opened", r'execve\(.*"--decrypt", "--", "([^"]+)"'),
                ("compared", r'execve\(.*/cmp", "--", "[^"]+", "([^"]+)"'),
            )
            for file in map(Path, re.findall(pattern, call))
        ]
        drafts = dict.fromkeys(
            file for _, file in steps if file.name.startswith(".owner.")
        )
        first, second, public = drafts
        self.assertEqual(
            [self.work, self.stick, self.folder.owner_pub.parent],
            [draft.parent for draft in drafts],
        )
        self.assertEqual(
            steps,
            [
                *(("on disk", first), ("out of memory", first)),
                ("opened", first),
                *(("on disk", second), ("out of memory", second)),
                ("compared", second),
                *(("written", copy) for copy in self.copies),
                *(("on disk", copy) for copy in self.copies),
                ("on disk", public),
                ("written", self.folder.owner_pub),
            ],
        )
        self.assertIn("Unmount a stick before you pull it out", said)

    def test_a_copy_that_does_not_reach_its_disk_stops_it(self) -> None:
        before = self.files_beside()
        fails = ("--trace=syncfs", "--inject=syncfs:error=EIO")
        for only, why, left in (
            ((), "it did not reach its disk", ()),
            (
                (f"--trace-path={self.copies[1]}",),
                "a copy did not reach its disk",
                self.copies,
            ),
        ):
            with self.subTest(why):
                status, said = self.traced(*fails, *only, "--output=/dev/null")
                self.assertEqual(status, 73, said)
                self.assertIn(why, said)
                self.assertEqual(
                    self.files_beside(), before | set(map(str, left))
                )

    def test_a_copy_that_its_disk_changes_stops_it(self) -> None:
        before = self.files_beside()

        def changes() -> None:
            full: list[Path] = []
            end = time.monotonic() + LIMIT
            while len(full) < len(self.copies) and time.monotonic() < end:
                full += [
                    file
                    for file in (
                        *self.work.glob(".owner.*"),
                        *self.stick.glob(".owner.*"),
                    )
                    if file not in full and file.stat().st_size
                ]
                time.sleep(0.01)
            held = full[1].read_bytes()
            full[1].write_bytes(held[:-1] + bytes([held[-1] ^ 1]))

        meanwhile = threading.Thread(target=changes)

        def answers() -> Iterator[str]:
            yield TYPED
            yield TYPED
            meanwhile.start()
            yield TYPED

        status, said = self.traced(
            "--trace=syncfs",
            "--inject=syncfs:delay_enter=3000000:when=1",
            "--output=/dev/null",
            answers=answers(),
        )
        meanwhile.join()
        self.assertEqual(status, 73, said)
        self.assertIn(f"does not give it back: {self.copies[1]}", said)
        self.assertEqual(self.files_beside(), before)

    def test_a_second_run_keeps_every_byte(self) -> None:
        self.make_owner()
        files = (*self.copies, self.folder.owner_pub)
        before = {file: file.read_bytes() for file in files}
        for kept in files:
            with self.subTest(kept=kept.name):
                for file in files:
                    file.unlink(missing_ok=True)
                kept.write_bytes(before[kept])
                status, said = self.folder.owner(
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
                status, said = self.folder.owner(*self.copies, answers=answers)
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

        status, said = self.folder.owner(*self.copies, answers=answers())
        self.assertEqual(status, 73, said)
        self.assertEqual(self.copies[1].read_text(), "made meanwhile")
        self.assertFalse(self.folder.owner_pub.exists())

    def test_an_empty_git_folder_above_a_copy_is_no_repo(self) -> None:
        (self.work / ".git").mkdir()
        self.make_owner()

    def test_a_copy_stays_out_of_a_worktree_and_of_its_checkout(self) -> None:
        git = pinned("gitMinimal") / "bin/git"
        checkout, worktree = self.work / "checkout", self.work / "worktree"
        run(git, "init", "--quiet", checkout)
        run(
            *(git, "-C", checkout, "-c", "user.name=trial"),
            *("-c", "user.email=trial", "commit", "--quiet"),
            *("--allow-empty", "--message=trial"),
        )
        run(git, "-C", checkout, "worktree", "add", "--quiet", worktree)
        for inside in (checkout / "owner.age", worktree / "owner.age"):
            with self.subTest(inside=inside):
                status, said = self.folder.owner(
                    self.copies[0], inside, answers=(TYPED,) * 3
                )
                self.assertEqual(status, 73, said)
                self.assertIn(f"stays out of every Git repo: {inside}", said)
                self.assertFalse(inside.exists() or self.copies[0].exists())

    def test_a_copy_stays_out_of_the_folder_by_any_road(self) -> None:
        before = self.files_beside()
        folder = self.folder.path
        road = self.work / "road"
        road.symlink_to(folder / "people")
        before.add(str(road))
        for inside in (
            folder / "owner.age",
            folder / "people/alice/owner.age",
            road / "owner.age",
            Path("owner.age"),
        ):
            for copies in ((self.copies[0], inside), (inside, self.copies[0])):
                with self.subTest(copies=copies):
                    status, said = self.folder.owner(
                        *copies, answers=(TYPED,) * 3
                    )
                    self.assertEqual(status, 73, said)
                    self.assertIn(
                        f"stays out of the folder of your machines: {inside}",
                        said,
                    )
                    self.assertFalse((folder / inside).exists())
                    self.assertEqual(self.files_beside(), before)

    def test_a_copy_stays_out_of_a_folder_entered_by_a_link(self) -> None:
        link = self.work / "link"
        link.symlink_to(self.folder.path)
        for inside in (self.folder.path / "a", link / "a", Path("a")):
            with self.subTest(inside=inside):
                status, said = self.folder.secrets(
                    *("owner", "alice", self.copies[0], inside),
                    answers=(TYPED,) * 3,
                    cwd=link,
                    PWD=str(link),
                )
                self.assertEqual(status, 73, said)
                self.assertFalse((link / "a").exists())

    def test_a_copy_goes_in_a_folder_whose_name_starts_the_same(self) -> None:
        beside = self.work / "folder-of-keys"
        beside.mkdir()
        self.copies = (self.copies[0], beside / "stick.age")
        self.make_owner()

    def test_the_two_copies_are_two_files(self) -> None:
        before = self.files_beside()
        same = self.work / "folder" / ".." / self.copies[0].name
        status, said = self.folder.owner(
            self.copies[0], same, answers=(TYPED,) * 3
        )
        self.assertEqual(status, 64, said)
        self.assertEqual(self.files_beside(), before)

    def test_a_name_that_is_no_person_asks_and_writes_nothing(self) -> None:
        before = self.files_beside()
        for person in ("carol", "alpha", "", "../people/alice"):
            with self.subTest(person=person):
                status, said = self.folder.owner(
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
                status, said = self.folder.owner(*copies, answers=(TYPED,) * 3)
                self.assertEqual(status, 64, said)
                found = f"copies are needed, found {len(copies) + 1} arguments"
                self.assertIn(found, said)
                self.assertNotIn("passphrase:", said)
                self.assertEqual(self.files_beside(), before)


class SyncTest(SecretsTest):
    def setUp(self) -> None:
        super().setUp()
        self.owner = self.make_owner()
        self.alpha = self.folder.key("alpha")
        self.beta = self.folder.key("beta")
        self.gone = self.folder.key("gone")
        self.one = self.folder.seal(
            "alice/one.sops.json", self.owner, self.alpha
        )
        self.two = self.folder.seal(
            "alice/two.sops.json", self.owner, self.alpha, self.beta
        )

    def make_neighbour(self) -> tuple[Path, str]:
        copy = self.work / "neighbour.age"
        for values in self.folder.reads.values():
            values["two"] = "bob/two.sops.json"
        self.folder.declare()
        self.two = self.two.rename(self.folder.people / "bob/two.sops.json")
        status, said = self.folder.owner(
            copy,
            self.stick / "neighbour.age",
            answers=(TYPED,) * 3,
            person="bob",
        )
        self.assertEqual(status, 0, said)
        return copy, self.folder.neighbour_pub.read_text().strip()

    def test_each_file_opens_for_its_readers_alone(self) -> None:
        two = self.folder.seal(
            "alice/two.sops.json", self.gone, self.owner, self.alpha
        )
        unread = self.folder.seal(
            "alice/old/unread.sops.json", self.beta, self.owner
        )
        exact = self.one.read_bytes()
        old = {file: sealed_value(file) for file in (two, unread)}

        status, said = self.folder.sync("--check")
        self.assertEqual(status, 1, said)
        added = f"add host beta, whose key ends in {self.beta[-12:]}"
        gone = f"remove the key that ends in {self.gone[-12:]}"
        beta = f"remove the key that ends in {self.beta[-12:]}"
        owned = "sops.json, of people/alice/owner.pub"
        self.assertIn(f"people/alice/two.{owned}: {added}; {gone}\r\n", said)
        self.assertIn(f"people/alice/old/unread.{owned}: {beta}\r\n", said)
        self.assertIn("run nix run path:.#secrets -- sync COPY, with", said)
        self.assertNotIn("one.sops.json", said)

        status, said = self.folder.sync(
            self.copies[1], passphrase=TYPED, BASHOPTS="extglob"
        )
        self.assertEqual(status, 0, said)
        self.assertLess(said.index(added), said.index("Enter passphrase"))
        self.assertIn("readers: update the machines that read them.", said)
        self.assertEqual(self.one.read_bytes(), exact)
        self.assertEqual(
            recipients(two), sorted([self.owner, self.alpha, self.beta])
        )
        self.assertEqual(recipients(unread), [self.owner])
        for file, value in old.items():
            self.assertNotEqual(sealed_value(file), value, "the old data key")
            self.assertEqual(file.read_text(), indented(file))
        for host, opened in (("alpha", True), ("beta", True), ("gone", False)):
            self.assertEqual(self.folder.opens(host, two), opened, host)

        status, said = self.folder.sync("--check")
        self.assertEqual(status, 0, said)

    def test_each_owner_changes_only_their_files(self) -> None:
        neighbour_copy, neighbour = self.make_neighbour()
        self.folder.seal("alice/one.sops.json", self.owner)
        self.folder.seal("bob/two.sops.json", neighbour, self.alpha)
        untouched = self.two.read_bytes()
        left = "people/bob/two.sops.json, of people/bob/owner.pub\r\n"

        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn(f"left for another: {left}", said)
        self.assertEqual(self.two.read_bytes(), untouched)
        done = sorted([self.owner, self.alpha])
        self.assertEqual(recipients(self.one), done)

        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 65, said)
        self.assertIn("is the key of no owner.pub named above", said)
        self.assertEqual(self.two.read_bytes(), untouched)

        untouched = self.one.read_bytes()
        status, said = self.folder.sync(neighbour_copy, passphrase=TYPED)
        self.assertEqual(status, 0, said)
        self.assertEqual(self.one.read_bytes(), untouched)
        self.assertEqual(
            recipients(self.two), sorted([neighbour, self.alpha, self.beta])
        )
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 0, said)

    def test_a_file_closed_to_its_owner_holds_no_other_owner(self) -> None:
        neighbour_copy, neighbour = self.make_neighbour()
        self.folder.seal("alice/one.sops.json", self.alpha)
        self.folder.seal("bob/two.sops.json", neighbour)
        closed = self.one.read_bytes()

        status, said = self.folder.sync(neighbour_copy, passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn("left for another: people/alice/one.sops.json", said)
        self.assertIn("compare", said)
        self.assertEqual(
            recipients(self.two), sorted([neighbour, self.alpha, self.beta])
        )

        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn("does not open people/alice/one.sops.json: add", said)
        self.assertEqual(self.one.read_bytes(), closed)

    def test_the_key_to_add_is_compared_as_the_help_says(self) -> None:
        self.folder.seal("alice/two.sops.json", self.owner, self.alpha)
        self.folder.seal("alice/unread.sops.json", self.owner, self.gone)
        said = self.folder.sync("--check")[1]
        shown = re.search(r"add host beta, whose key ends in (\w+)", said)
        self.assertIsNotNone(shown, said)
        self.assertNotIn("compare", said)
        printed = self.on_machine(
            r"^  (sudo nix shell nixpkgs#age .*)$",
            ("/persist/keys/age.txt", str(self.folder.keys / "beta")),
            ("sudo ", ""),
        )
        self.assertTrue(printed.strip().endswith(shown[1]), printed)
        self.assertIn(f"\n\n{COMPARE}Options:", self.usage())
        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        asked = said.replace("\r\n", "\n").partition("Enter passphrase")[0]
        self.assertIn(shown[0], asked)
        self.assertTrue(asked.endswith(f"\n{COMPARE}"), asked)

    def test_a_key_in_the_folder_is_refused_before_anything(self) -> None:
        armored = "-----BEGIN AGE ENCRYPTED FILE-----\n"
        self.assertIn(json.dumps(armored)[1:-1], self.one.read_text())
        link = self.work / "link.age"
        copy = self.copies[0].read_bytes()
        clear = (self.folder.keys / "alpha").read_bytes()
        self.assertIn(b"\nAGE-SECRET-KEY-PQ-1", clear)
        for name, content in (
            ("owner.age", copy),
            ("people/alice/deep/er/owner", copy),
            ("hosts/alpha/age.txt", clear),
            ("hosts/alpha/armored", armored.encode()),
            ("id", b"-----BEGIN OPENSSH PRIVATE KEY-----\n"),
            ("id.pem", b"-----BEGIN PRIVATE KEY-----\n"),
            ("id.asc", b"-----BEGIN PGP PRIVATE KEY BLOCK-----\n"),
            ("id.ppk", b"PuTTY-User-Key-File-3: ssh-ed25519\n"),
            ("id.nix", b'{ a = "-----BEGIN RSA PRIVATE KEY-----"; }\n'),
            ("age.nix", b'  "AGE-SECRET-KEY-1"\n'),
            ("pq.nix", b'  "AGE-SECRET-KEY-PQ-1"\n'),
        ):
            inside = self.folder.path / name
            inside.parent.mkdir(exist_ok=True, parents=True)
            inside.write_bytes(content)
            link.unlink(missing_ok=True)
            link.symlink_to(inside)
            for command in (
                ("sync", "--check"),
                ("sync", name),
                ("sync", link),
                ("owner", "bob", self.work / "a", self.work / "b"),
            ):
                with self.subTest(name=name, command=command):
                    status, said = self.folder.secrets(
                        *command, answers=(TYPED,) * 3
                    )
                    self.assertEqual(status, 65, said)
                    self.assertIn(f"reads:\r\n./{name}\r\nMove it out", said)
                    self.assertNotIn("passphrase:", said)
            inside.unlink()
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 0, said)

    def test_a_folder_that_became_a_git_repo_hides_no_file(self) -> None:
        self.folder.seal("alice/one.sops.json", self.owner)
        run(pinned("gitMinimal") / "bin/git", "init", self.folder.path)
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertIn("people/alice/one.sops.json, of", said)

    def test_the_folder_keeps_the_versions_it_locks(self) -> None:
        lock = self.folder.path / "flake.lock"
        lock.unlink()
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertFalse(lock.exists())

    def failing(self, calls: str, *options: str) -> tuple[int, str]:
        return in_terminal(
            pinned("strace^out") / "bin/strace",
            "--follow-forks",
            f"--trace={calls}",
            f"--inject={calls}:error=ENOSPC",
            "--output=/dev/null",
            *options,
            self.folder.program,
            "sync",
            self.copies[0],
            answers=(TYPED,),
            cwd=self.folder.path,
        )

    def test_a_write_that_fails_leaves_each_file_whole(self) -> None:
        file = self.folder.seal("alice/one.sops.json", self.owner)
        file.chmod(0o640)
        before = file.read_bytes()
        beside = sorted(file.parent.iterdir())
        for calls in ("fsync", "rename,renameat,renameat2"):
            with self.subTest(calls=calls):
                status, said = self.failing(calls)
                self.assertEqual(status, 73, said)
                self.assertIn("people/alice/one.sops.json, which stays", said)
                self.assertEqual(file.read_bytes(), before)
                self.assertEqual(sorted(file.parent.iterdir()), beside)
        file.parent.chmod(0o500)
        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        file.parent.chmod(0o700)
        self.assertEqual(status, 73, said)
        self.assertIn("beside people/alice/one.sops.json: the files", said)
        status, said = self.failing("write", f"--trace-path={file}")
        self.assertEqual(status, 0, said)
        self.assertEqual(recipients(file), sorted([self.owner, self.alpha]))
        self.assertEqual(file.stat().st_mode & 0o777, 0o640)
        self.assertEqual(sorted(file.parent.iterdir()), beside)

    def test_a_host_waits_for_its_key_and_stops_no_other(self) -> None:
        (self.folder.hosts / "beta/key.pub").unlink()
        before = self.two.read_bytes()
        for arguments in (("--check",), (self.copies[0],)):
            status, said = self.folder.sync(*arguments, passphrase=TYPED)
            self.assertEqual(status, 1, said)
            self.assertIn("may be the one of beta, with no key.pub", said)
            self.assertEqual(self.two.read_bytes(), before)

        self.folder.seal("alice/one.sops.json", self.owner, self.gone)
        self.folder.seal("alice/two.sops.json", self.owner)
        said = self.folder.sync("--check")[1]
        self.assertIn("beta opens no secret yet, with no key.pub", said)
        self.assertNotIn("alpha opens no secret", said)
        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        for file in (self.one, self.two):
            self.assertEqual(recipients(file), sorted([self.owner, self.alpha]))
        self.folder.declare(off="beta")
        self.assertNotIn("beta opens", self.folder.sync("--check")[1])

    def test_a_file_whose_owner_is_missing_is_not_to_be_moved(self) -> None:
        self.folder.owner_pub.unlink()
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertIn("there is no people/alice/owner.pub: take it", said)
        self.assertNotIn("is in the folder of no person", said)

    def test_a_file_in_the_folder_of_no_person_fails_the_check(self) -> None:
        self.folder.seal("../hosts/alpha/stray.sops.json", self.gone)
        self.folder.seal("stray.sops.json", self.gone)
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 1, said)
        self.assertIn(
            "hosts/alpha/stray.sops.json, people/stray.sops.json is in the"
            " folder of no person",
            said,
        )

    def test_a_host_that_turns_its_secrets_off_keeps_its_owner(self) -> None:
        self.folder.declare(off="alpha")
        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        self.assertNotIn("compare", said)
        self.assertEqual(recipients(self.one), [self.owner])
        self.assertEqual(recipients(self.two), sorted([self.owner, self.beta]))

    def test_a_key_that_is_not_the_owners_changes_nothing(self) -> None:
        file = self.folder.seal("alice/one.sops.json", self.owner)
        before = file.read_bytes()
        other = self.work / "other.age"
        other_pub = self.folder.owner_pub.read_bytes()
        self.folder.owner_pub.unlink()
        status, said = self.folder.owner(
            other, self.stick / "other.age", answers=(TYPED,) * 3
        )
        self.assertEqual(status, 0, said)
        self.folder.owner_pub.write_bytes(other_pub)
        for copy, passphrase, reason in (
            (self.copies[0], WRONG, "age does not open"),
            (other, TYPED, "is the key of no owner.pub named above"),
        ):
            with self.subTest(reason=reason):
                status, said = self.folder.sync(copy, passphrase=passphrase)
                self.assertEqual(status, 65, said)
                self.assertIn(reason, said)
                self.assertEqual(file.read_bytes(), before)

    def test_sops_gets_the_key_of_the_owner_alone(self) -> None:
        file = self.folder.seal("alice/one.sops.json", self.gone)
        text = file.read_text().replace(self.gone, self.owner)
        file.write_text(text)
        stray = self.work / "config/sops/age/keys.txt"
        stray.parent.mkdir(parents=True)
        shutil.copy(self.folder.keys / "gone", stray)
        marker = self.work / "marker"
        for environment in (
            {"XDG_CONFIG_HOME": str(self.work / "config")},
            {"SOPS_AGE_KEY_FILE": str(stray)},
            {"SOPS_AGE_KEY_CMD": f"tee {marker}"},
        ):
            with self.subTest(environment=environment):
                status, said = self.folder.sync(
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
        for file in (self.folder.owner_pub, *self.copies):
            file.unlink()
        owner = self.make_owner()

        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 1, said)
        self.assertIn(
            f"{self.copies[0]} does not open people/alice/one.sops.json,"
            " people/alice/two.sops.json: add its key from a machine that does",
            said,
        )
        self.assertNotIn("compare", said)

        for file in files:
            self.on_machine(
                r"^  (sudo env .*)$",
                ("/persist/keys/age.txt", str(self.folder.keys / "alpha")),
                ("sudo env", "env"),
                ("$(<owner.pub)", f"$(<{self.folder.owner_pub})"),
                (" FILE", f" {file}"),
            )
            self.assertEqual(set(recipients(file)), kept[file] | {owner})

        status, said = self.folder.sync(self.copies[0], passphrase=TYPED)
        self.assertEqual(status, 0, said)
        for file in files:
            self.assertEqual(
                set(recipients(file)), kept[file] - {lost} | {owner}
            )
            self.assertTrue(self.folder.opens("alpha", file))

    def usage(self) -> str:
        status, said = self.folder.secrets("sync", "--help")
        self.assertEqual(status, 0, said)
        return said.replace("\r\n", "\n")

    def on_machine(self, steps: str, *replaced: tuple[str, str]) -> str:
        usage = self.usage()
        printed = re.findall(steps, usage, re.MULTILINE)
        self.assertEqual(len(printed), 1, usage)
        self.assertIn("Before the passphrase, compare the end of each", usage)
        script = f"set -o errexit\n{printed[0]}"
        registry = shlex.join((self.nix, *FLAGS, "shell"))
        registry += f" --inputs-from path:{MODULE} nixpkgs#"
        for written, here in (("nix shell nixpkgs#", registry), *replaced):
            self.assertEqual(script.count(written), 1, script)
            script = script.replace(written, here)
        return run("bash", "-c", script, cwd=self.work)


class CommandTest(SecretsTest):
    def test_the_folder_starts_the_command_with_no_plan(self) -> None:
        command = (self.nix, *FLAGS, "run", "path:.#secrets", "--")
        self.folder.seal("alice/one.sops.json", self.folder.key("alpha"))
        status, said = in_terminal(
            *(*command, "sync", "--check"), cwd=self.folder.path
        )
        self.assertEqual(status, 1, said)
        cure = re.search(r"path:.#secrets -- (owner alice) COPY COPY", said)
        self.assertIsNotNone(cure, said)
        status, said = in_terminal(
            *(*command, *cure[1].split(), *self.copies),
            answers=(TYPED,) * 3,
            cwd=self.folder.path,
        )
        self.assertEqual(status, 0, said)
        self.assertTrue(self.folder.owner_pub.exists())

    def test_it_refuses_a_place_that_is_not_the_folder(self) -> None:
        monad = self.work / "monados"
        make_monad(monad)
        (monad / "contracts/host").mkdir(parents=True)
        person = monad / "people/alice"
        person.mkdir(parents=True)
        (person / "person.nix").touch()
        for place in (self.work, monad, self.folder.people):
            for command in (("sync", "--check"), ("owner", "alice", "a", "b")):
                with self.subTest(place=place, command=command):
                    before = sorted(place.rglob("*"))
                    status, said = self.folder.secrets(*command, cwd=place)
                    self.assertEqual(status, 66, said)
                    self.assertIn(f"calls monad: {place}\r\n", said)
                    self.assertEqual(sorted(place.rglob("*")), before)

    def test_it_stops_on_a_file_it_cannot_read(self) -> None:
        closed = self.folder.path / "closed"
        closed.touch(mode=0o000)
        status, said = self.folder.sync("--check")
        self.assertEqual(status, 66, said)
        self.assertIn("grep cannot read every file of", said)

    def test_the_folder_warns_of_a_reader_that_left(self) -> None:
        def warned() -> str:
            asked = ("eval", "--json", "path:.#nixosConfigurations")
            return subprocess.run(
                [self.nix, *FLAGS, *asked],
                check=True,
                cwd=self.folder.path,
                stderr=subprocess.PIPE,
                stdout=subprocess.DEVNULL,
                text=True,
            ).stderr

        self.assertNotIn("monad.secrets", warned())
        owner = self.make_owner()
        alpha, gone = self.folder.key("alpha"), self.folder.key("gone")
        file = self.folder.seal("alice/one.sops.json", owner, alpha)
        self.assertNotIn("monad.secrets", warned())
        self.folder.seal("alice/deep/two.sops.json", owner, gone)
        said = warned()
        two = "opens people/alice/deep/two.sops.json, by the key that ends"
        self.assertIn(f"{two} in {gone[-12:]}. Run", said)
        self.assertNotIn("one.sops.json", said)
        shutil.rmtree(self.folder.hosts / "alpha")
        self.assertIn(
            f"one.sops.json, by the key that ends in {alpha[-12:]}", warned()
        )
        self.folder.seal("alice/one.sops.json", owner, alpha, gone)
        self.assertIn(f"{alpha[-12:]} and in {gone[-12:]}", warned())
        file.write_text("")
        self.assertNotIn("one.sops.json", warned())
        file.write_text('{ "recipient": "short" }')
        self.assertIn("one.sops.json, by the key that ends in short", warned())
        self.folder.owner_pub.unlink()
        self.assertNotIn("monad.secrets", warned())

    def test_it_says_its_commands(self) -> None:
        for arguments, expected, words in (
            ((), 64, "a command is needed: owner or sync"),
            (("check",), 64, "unknown command: check"),
            (("../secrets/sync",), 64, "unknown command: ../secrets/sync"),
            (("--help",), 0, "Usage: nix run path:.#secrets -- [-h"),
            (("owner", "--help"), 0, "path:.#secrets -- owner [-h"),
            (("sync", "--help"), 0, "path:.#secrets -- sync [-h"),
        ):
            with self.subTest(arguments=arguments):
                status, said = self.folder.secrets(*arguments)
                self.assertEqual(status, expected, said)
                self.assertIn(words, said)


class CheckTest(SecretsTest):
    def test_what_is_of_a_real_person_is_refused_in_monad(self) -> None:
        repo = self.work / "repo"
        git = (pinned("gitMinimal") / "bin/git", "-C", repo)
        make_monad(repo / "monados")
        run(*git, "init", "--quiet")

        def check() -> tuple[int, str]:
            run(*git, "add", "--all")
            return in_terminal(repo / "monados/scripts/secrets/check")

        self.assertEqual(check(), (0, ""))
        for place in (
            "elsewhere/one.sops.json",
            "monados/people/alice/one.sops.json",
            "monados/people/alice/owner.pub",
            "monados/other/trial.sops.json",
        ):
            with self.subTest(place=place):
                strayed = repo / place
                strayed.parent.mkdir(exist_ok=True, parents=True)
                strayed.touch()
                status, said = check()
                self.assertEqual(status, 1, said)
                self.assertTrue(said.endswith(f"\r\n{place}\r\n"), said)
                strayed.unlink()
        self.assertEqual(check(), (0, ""))
        shutil.rmtree(repo / ".git")
        status, said = in_terminal(repo / "monados/scripts/secrets/check")
        self.assertEqual(status, 69, said)


if __name__ == "__main__":
    unittest.main()

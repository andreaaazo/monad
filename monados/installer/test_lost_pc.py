# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Runs the commands by which the guide brings the files of a server back."""

import io
import re
import shlex
import shutil
import subprocess
import tarfile
import unittest
from itertools import product
from pathlib import Path
from tempfile import TemporaryDirectory

GUIDE = Path(__file__).resolve().with_name("README.md")
ON_A_DISK = (
    "Give a Server in the Cloud a New SSH Key, or Mend One That Does Not Start"
)
ON_A_SERVER = "Bring the Files of a Server into Your Folder"
PROGRAM = GUIDE.with_name("program") / "internal/installation"
SCREEN = PROGRAM / "testdata/server.txt"
AGAIN = "Start Again on a New PC"
ALONE = "Update a Server without Your PC"
STICK = "If That Stick Is Lost"
HOST = {
    "hosts/web/facter.json": "the report of the server",
    "hosts/web/host.nix": "the host of the server",
}
CARRIED = HOST | {
    "flake.lock": "the lock of the server",
    "flake.nix": "the flake of the server",
    "people/alice/person.nix": "the keys alone",
    "people/alice/wifi.sops.json": "the secret of the server",
}
COPIED = {
    "flake.lock": "the lock of the copy",
    "flake.nix": "the flake of the copy",
    "hosts/attic/host.nix": "another host",
    "hosts/attic/key.pub": "the key of another host",
    "hosts/web/host.nix": "the host of the copy",
    "people/alice/owner.pub": "the key of the owner",
    "people/alice/person.nix": "the whole person",
    "people/alice/wifi.sops.json": "the secret of the copy",
}
INSTALLED = {
    "devices/web.json": "where the server is",
    "hosts/web/facter.json": "the report of its installation",
    "hosts/web/host.nix": "the host as it was installed",
    "hosts/web/key.pub": "the key of the server",
}
KNOWN = {name: text for name, text in INSTALLED.items() if name not in HOST}
PROFILE = "/nix/var/nix/profiles/system"
ROOTS = "/nix/var/nix/gcroots/monad-boot"
HELD = "/etc/monad"
ENTERED = [
    f"cp --recursive --no-preserve=mode --no-target-directory {HELD} ~/monad",
    f"ssh <person>@<address> tar --create --directory={HELD} hosts/<host>",
    f"ssh <person>@<address> cat {HELD}/people/<person>/person.nix",
    " ".join(
        (
            "ssh -o UserKnownHostsFile=/dev/null root@<address> 'chroot /old",
            "<version>/sw/bin/tar --create --dereference",
            '--exclude="*.?id" --exclude="*.mode"',
            f"--directory=<version>{HELD} hosts/<host>'",
        )
    ),
]
FALSE = (
    *COPIED,
    "devices/attic.json",
    "devices/web.json",
    "hosts/web/key.pub",
    "hosts/web/up/flake.lock",
    "hosts/web/up/hosts/attic/host.nix",
)
LINKS = (
    (),
    (("hosts/web", tarfile.SYMTYPE, "attic"),),
    (
        ("hosts/web/up", tarfile.SYMTYPE, "../.."),
        ("hosts/web/key.pub", tarfile.SYMTYPE, "../attic/key.pub"),
    ),
    (("hosts/web/key.pub", tarfile.LNKTYPE, "hosts/attic/key.pub"),),
)


def written(title: str) -> list[tuple[str, str]]:
    section = GUIDE.read_text("utf-8").split(f"\n## {title}\n")[1]
    commands = []
    for found in re.findall(
        r"^ *(ssh .* \| tar .*)$", section.split("\n## ")[0], re.MULTILINE
    ):
        sends, takes = found.replace("<host>", "web").split(" | ", 1)
        words = shlex.split(sends)
        [server] = [place for place, word in enumerate(words) if "@" in word]
        commands.append((" ".join(words[server + 1 :]), takes))
    return commands


def inside(title: str, begins: str) -> str:
    section = GUIDE.read_text("utf-8").split(f"\n## {title}\n")[1]
    [command] = re.findall(
        rf"^ *({re.escape(begins)}.*)$", section.split("\n## ")[0], re.MULTILINE
    )
    return command


def write(folder: Path, files: dict[str, str]) -> None:
    for name, text in files.items():
        file = folder / name
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(text, "utf-8")


def read(folder: Path) -> dict[str, str]:
    return {
        str(file.relative_to(folder)): file.read_text("utf-8")
        for file in folder.rglob("*")
        if file.is_file()
    }


def pack(
    archive: Path,
    links: tuple[tuple[str, bytes, str], ...] = (),
    files: tuple[str, ...] = FALSE,
) -> None:
    with tarfile.open(archive, "w") as packed:
        for name, kind, target in links:
            link = tarfile.TarInfo(name)
            link.type, link.linkname = kind, target
            packed.addfile(link)
        for name in files:
            member = tarfile.TarInfo(name)
            member.size = len(b"false")
            packed.addfile(member, io.BytesIO(b"false"))


class BringTest(unittest.TestCase):
    def setUp(self) -> None:
        work = TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.server = Path(work.name, "server")
        self.folder = Path(work.name, "folder")
        write(self.folder, COPIED)

    def bring(self, sends: str, takes: str, ends: int = 0) -> None:
        command = ("bash", "-c", f"set -o pipefail; {sends} | {takes}")
        ended = subprocess.run(command, check=False, cwd=self.folder)
        self.assertEqual(ends, ended.returncode)

    def holds_the_host(self) -> None:
        kept = {f"{it}.~1~": COPIED[it] for it in HOST if it in COPIED}
        self.assertEqual(COPIED | HOST | kept, read(self.folder))
        for place in HOST:
            mode = (self.folder / place).stat().st_mode
            self.assertTrue(mode & 0o200, place)

    def test_a_server_gives_its_host_and_the_files_of_the_copy_stay(
        self,
    ) -> None:
        write(self.server, CARRIED)
        for file in self.server.rglob("*"):
            file.chmod(0o555 if file.is_dir() else 0o444)
        self.addCleanup(
            subprocess.run, ["chmod", "-R", "u+w", self.server], check=True
        )
        _, (sends, takes) = written(ON_A_SERVER)
        self.assertEqual(1, sends.count(HELD))
        self.bring(sends.replace(HELD, str(self.server)), takes)
        self.holds_the_host()

    def install(self) -> None:
        shutil.rmtree(self.server, ignore_errors=True)
        write(self.server, INSTALLED)
        (sends, takes), _ = written(ON_A_SERVER)
        self.assertEqual("monad-files", sends)
        self.bring(
            f"tar --create --directory={self.server} devices hosts/web", takes
        )

    def test_a_server_gives_by_its_command_what_it_alone_knows(self) -> None:
        for had in (COPIED, COPIED | dict.fromkeys(KNOWN, "another")):
            with self.subTest(had=had):
                shutil.rmtree(self.folder)
                write(self.folder, had)
                self.install()
                kept = {f"{it}.~1~": had[it] for it in KNOWN if it in had}
                self.assertEqual(had | KNOWN | kept, read(self.folder))

                for name in KNOWN:
                    (self.folder / name).unlink()
                for file in self.folder.rglob("*.~1~"):
                    file.rename(file.with_name(file.name.removesuffix(".~1~")))
                self.assertEqual(had, read(self.folder))

    def test_the_last_version_of_a_server_comes_over_its_installation(
        self,
    ) -> None:
        self.install()
        write(self.server, CARRIED)
        _, (sends, takes) = written(ON_A_SERVER)
        self.bring(sends.replace(HELD, str(self.server)), takes)
        found = read(self.folder)
        self.assertEqual(KNOWN | HOST, {it: found[it] for it in KNOWN | HOST})
        self.assertEqual(
            {"hosts/web/host.nix.~1~": COPIED["hosts/web/host.nix"]},
            {it: text for it, text in found.items() if "host.nix." in it},
        )

    def test_the_photo_sends_to_parts_of_the_guide(self) -> None:
        guide = GUIDE.read_text("utf-8")
        named = re.findall(
            r'"([^"]+)" of\s+installer/README\.md', SCREEN.read_text("utf-8")
        )
        self.assertEqual([ON_A_SERVER, "Copy Your Folder to a Stick"], named)
        self.assertIn(
            f'do "{ON_A_SERVER}" of\ninstaller/README.md',
            (PROGRAM / "key.go").read_text("utf-8"),
        )
        for name in named:
            self.assertIn(f"\n## {name}\n", guide)

    def link(self, version: str, files: dict[str, str]) -> None:
        store = self.server / f"{version}-store"
        for name, text in files.items():
            stored = store / name.replace("/", "-")
            place = self.server / version / "etc/monad" / name
            write(store, {stored.name: text})
            place.parent.mkdir(exist_ok=True, parents=True)
            place.symlink_to(stored)
            stored.chmod(0o444)
            for note in ("gid", "mode", "uid"):
                place.with_name(f"{place.name}.{note}").write_text("+0")

    def last(self, roots: dict[str, str]) -> str:
        folder = self.server / ROOTS.lstrip("/")
        shutil.rmtree(folder, ignore_errors=True)
        folder.mkdir(parents=True)
        for name, version in roots.items():
            (folder / name).symlink_to(version)
        tells = inside(ON_A_DISK, "(cd /old/")
        self.assertEqual(1, tells.count(f"/old{ROOTS}"))
        command = ("bash", "-c", tells.replace("/old/", f"{self.server}/"))
        return subprocess.run(
            command, check=False, capture_output=True, text=True
        ).stdout

    def test_a_disk_gives_the_files_that_nixos_links(self) -> None:
        self.link("worked", CARRIED)
        self.link("tried", dict.fromkeys(CARRIED, "given up"))
        profile = self.server / PROFILE.lstrip("/")
        profile.parent.mkdir(parents=True)
        profile.symlink_to("tried")
        version = self.last(
            {"newest-2": "worked", "0-a": "worked", "0-trial": "tried"}
        )
        self.assertEqual("worked\n", version)
        [(sends, takes)] = written(ON_A_DISK)
        self.assertTrue(sends.startswith("chroot /old <version>/sw/bin/tar "))
        self.bring(
            sends.replace("chroot /old <version>/sw/bin/tar", "tar").replace(
                "<version>", f"{self.server}/{version.strip()}"
            ),
            takes,
        )
        self.holds_the_host()

    def test_the_last_version_written_for_good_is_told(self) -> None:
        for roots, told in (
            (
                {"newest-9": "old", "newest-10": "new", "0-a": "old"}
                | {"0-b": "new"},
                "new\n",
            ),
            ({"newest-5": "cut", "newest-4": "good", "1-b": "good"}, "good\n"),
            (
                {"newest-3": "tried", "0-trial": "tried", "newest-2": "good"}
                | {"0-a": "good"},
                "good\n",
            ),
            ({"newest-1": "cut"}, ""),
            ({"newest-1": "cut", "0-a": "older"}, ""),
            ({"0-a": "older"}, ""),
            ({}, ""),
        ):
            with self.subTest(roots=roots):
                self.assertEqual(told, self.last(roots))

    def test_a_server_writes_the_files_of_no_other(self) -> None:
        archive = self.server.with_name("archive")
        others = {
            name: text
            for name, text in COPIED.items()
            if not name.startswith("hosts/web/")
        }
        commands = (*written(ON_A_SERVER), *written(ON_A_DISK))
        for (_, takes), links in product(commands, LINKS):
            with self.subTest(takes=takes, links=links):
                shutil.rmtree(self.folder)
                write(self.folder, others)
                pack(archive, links)
                for _ in range(2):
                    self.bring(f"cat {archive}", takes)
                own = self.folder / "hosts/web"
                named = re.findall(r"hosts/web/(\S+?)'?$", takes)
                for name in {"*": ("host.nix", "key.pub")}.get(*named, named):
                    self.assertEqual("false", (own / name).read_text())
                found = [own, *own.rglob("*")]
                self.assertFalse(any(it.is_symlink() for it in found))
                self.assertEqual(
                    {1}, {it.stat().st_nlink for it in found if it.is_file()}
                )
                shutil.rmtree(own)
                for file in self.folder.glob("devices/web.json*"):
                    file.unlink()
                self.assertEqual(others, read(self.folder))

    def test_a_name_that_leads_to_another_is_refused(self) -> None:
        archive = self.server.with_name("archive")
        pack(archive, files=("hosts/web/../attic/host.nix",))
        for _, takes in (*written(ON_A_SERVER), *written(ON_A_DISK)):
            with self.subTest(takes=takes):
                self.bring(f"cat {archive}", takes, ends=2)
                self.assertEqual(COPIED, read(self.folder))

    def test_only_these_commands_take_files_of_a_server(self) -> None:
        reads = r"(?:^ *|`)((?:cp|rsync|scp|sftp|ssh) [^`\n|]*[^`\n| ])"
        found = [
            command
            for page in (GUIDE.parents[1] / "README.md", GUIDE)
            for command in re.findall(
                reads, page.read_text("utf-8"), re.MULTILINE
            )
            if re.search(r"etc/monad|^(?:rsync|scp|sftp) ", command)
        ]
        self.assertCountEqual(ENTERED, found)

    def test_a_stick_mounted_by_hand_is_read_by_one_account_alone(self) -> None:
        options = re.findall(
            r"^sudo mount .*--options (.+) <name>",
            GUIDE.read_text("utf-8"),
            re.MULTILINE,
        )
        self.assertEqual(
            ["uid=$(id -u),umask=077,nosuid,nodev,noexec"], options
        )

    def test_a_server_restarts_before_it_is_read_once_the_pc_was_taken(
        self,
    ) -> None:
        guide = GUIDE.read_text("utf-8")
        for title, restarts in (
            (AGAIN, "what the lost key left in the home there goes"),
            (ALONE, "restart the server as step 5"),
            (STICK, "restart each server as step 5"),
        ):
            with self.subTest(title):
                _, steps = re.split(f"\n##+ {title}\n", guide)
                before, _ = re.split(
                    r"ssh .*<person>@<address>", steps, maxsplit=1
                )
                self.assertIn(restarts, " ".join(before.split()))


if __name__ == "__main__":
    unittest.main()

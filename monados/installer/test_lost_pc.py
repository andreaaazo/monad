# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Runs the commands by which the guide brings the files of a server back."""

import re
import shlex
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

GUIDE = Path(__file__).resolve().with_name("README.md")
BRINGS = "Bring the Files of a Server into Your Folder"
CARRIED = {
    "flake.lock": "the lock of the server",
    "flake.nix": "the flake of the server",
    "hosts/web/facter.json": "the report of the server",
    "hosts/web/host.nix": "the host of the server",
    "people/alice/person.nix": "the keys alone",
    "people/alice/wifi.sops.json": "the secret of the server",
}
COPIED = {
    "flake.lock": "the lock of the copy",
    "flake.nix": "the flake of the copy",
    "hosts/attic/host.nix": "another host",
    "hosts/web/host.nix": "the host of the copy",
    "people/alice/person.nix": "the whole person",
    "people/alice/wifi.sops.json": "the secret of the copy",
}


def written(title: str) -> list[tuple[str, str]]:
    section = GUIDE.read_text("utf-8").split(f"\n## {title}\n")[1]
    commands = []
    for found in re.findall(
        r"^ *(ssh .* \| tar .*)$", section.split("\n## ")[0], re.MULTILINE
    ):
        sends, takes = found.split(" | ")
        words = shlex.split(sends)
        [server] = [place for place, word in enumerate(words) if "@" in word]
        commands.append((" ".join(words[server + 1 :]), takes))
    return commands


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


class BringTest(unittest.TestCase):
    def setUp(self) -> None:
        work = TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.server = Path(work.name, "server")
        self.folder = Path(work.name, "folder")
        write(self.folder, COPIED)

    def bring(self, sends: str, takes: str) -> None:
        command = ("bash", "-c", f"set -o pipefail; {sends} | {takes}")
        subprocess.run(command, check=True, cwd=self.folder)

    def holds(self, *places: str) -> None:
        kept = {f"{it}.~1~": COPIED[it] for it in places if it in COPIED}
        brought = {it: CARRIED[it] for it in places}
        self.assertEqual(COPIED | brought | kept, read(self.folder))
        for place in places:
            mode = (self.folder / place).stat().st_mode
            self.assertTrue(mode & 0o200, place)

    def test_a_server_gives_its_files_and_the_ones_of_the_copy_stay(
        self,
    ) -> None:
        write(self.server, CARRIED)
        for file in self.server.rglob("*"):
            file.chmod(0o555 if file.is_dir() else 0o444)
        self.addCleanup(
            subprocess.run, ["chmod", "-R", "u+w", self.server], check=True
        )
        (sends, takes), _ = written(BRINGS)
        self.assertEqual(1, sends.count("/etc/monad"))
        self.bring(sends.replace("/etc/monad", str(self.server)), takes)
        self.holds(
            "flake.lock",
            "hosts/web/facter.json",
            "hosts/web/host.nix",
            "people/alice/wifi.sops.json",
        )

    def test_a_server_gives_what_the_folder_lacks_and_nothing_over_it(
        self,
    ) -> None:
        kept = {
            "devices/web.json": "where the server is",
            "hosts/web/host.nix": "the host as it was installed",
            "hosts/web/key.pub": "the key of the server",
        }
        write(self.server, kept)
        _, (sends, takes) = written(BRINGS)
        self.assertEqual("monad-files", sends)
        self.bring(
            f"tar --create --directory={self.server} devices hosts/web",
            takes.replace("<host>", "web"),
        )
        lacked = {it: kept[it] for it in kept if it not in COPIED}
        self.assertEqual(COPIED | lacked, read(self.folder))

    def test_a_disk_gives_the_files_that_nixos_links(self) -> None:
        store = self.server / "store"
        for name, text in CARRIED.items():
            stored = store / name.replace("/", "-")
            place = self.server / "system/etc/monad" / name
            write(store, {stored.name: text})
            place.parent.mkdir(exist_ok=True, parents=True)
            place.symlink_to(stored)
            stored.chmod(0o444)
            for note in ("gid", "mode", "uid"):
                place.with_name(f"{place.name}.{note}").write_text("+0")
        [(sends, takes)] = written(
            "Give a Server in the Cloud a New SSH Key, or Mend One That Does"
            " Not Start"
        )
        system = "/nix/var/nix/profiles/system"
        self.assertTrue(sends.startswith(f"chroot /old {system}/sw/bin/tar "))
        self.bring(
            sends.replace(f"chroot /old {system}/sw/bin/tar", "tar").replace(
                f"{system}/etc", f"{self.server}/system/etc"
            ),
            takes,
        )
        self.holds(
            "hosts/web/facter.json",
            "hosts/web/host.nix",
            "people/alice/wifi.sops.json",
        )


if __name__ == "__main__":
    unittest.main()

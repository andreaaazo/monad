# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests, in the real Nix, that a folder of machines makes what it says."""

import json
import os
import re
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

MODULE = Path(__file__).resolve().parents[1]
MONAD = f"git+file://{MODULE.parent}?dir=monados&exportIgnore=1&shallow=1"
FLAGS = (
    "--extra-experimental-features",
    "nix-command flakes",
    "--flake-registry",
    "",
)
NAMES = "machines: builtins.attrNames machines"
SAYS = """machines: builtins.mapAttrs (_: machine: {
  inherit (machine.config.monad.host) facter name recipient timeZone;
  people = builtins.mapAttrs (_: person: person.git.author)
    machine.config.monad.people;
  revision = machine.config.system.configurationRevision;
}) machines"""
ISOS = "isos: builtins.mapAttrs (_: iso: iso.drvPath) isos.x86_64-linux"
LOCK = {"nodes": {"root": {}}, "root": "root", "version": 7}
BUILDS = "machine: machine.config.system.build.toplevel.drvPath"
REPORT = {
    "hardware": {
        "cpu": [{"features": ["aes"]}],
        "graphics_card": [
            {"device": {"value": 29631}, "vendor": {"hex": "1002"}}
        ],
        "memory": [{"resources": [{"range": 2**30, "type": "phys_mem"}]}],
    },
    "system": "x86_64-linux",
    "version": 1,
}
STORE = re.compile(r"/nix/store/[a-z0-9]{32}-source/")


class FolderTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name).resolve()
        self.run_in(
            self.folder, "nix", *FLAGS, "flake", "init", "--template", MONAD
        )

    def run_in(
        self, folder: Path, name: str, *arguments: str, status: int = 0
    ) -> subprocess.CompletedProcess[str]:
        program = shutil.which(name)
        self.assertIsNotNone(program)
        kept = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        }
        ended = subprocess.run(
            [str(program), *arguments],
            capture_output=True,
            check=False,
            cwd=folder,
            env=kept | {"NIX_CONFIG": ""},
            text=True,
        )
        self.assertEqual(status, ended.returncode, ended.stderr)
        return ended

    def write(self, name: str, *parts: str) -> None:
        file = self.folder / name
        file.parent.mkdir(exist_ok=True, parents=True)
        file.write_text(" // ".join(parts), encoding="utf-8")

    def add_host(self, name: str, *more: str) -> None:
        host = (MODULE / "tests/host.nix").read_text("utf-8")
        self.write(f"hosts/{name}/host.nix", host, *more)
        self.write(f"hosts/{name}/facter.json", json.dumps(REPORT))

    def add_person(self, name: str, *more: str) -> None:
        person = (MODULE / "tests/person.nix").read_text("utf-8")
        self.write(f"people/{name}/person.nix", person, *more)

    def ask(
        self,
        apply: str,
        name: str = "",
        *,
        output: str = "nixosConfigurations",
        status: int = 0,
    ) -> subprocess.CompletedProcess[str]:
        return self.run_in(
            self.folder,
            "nix",
            *FLAGS,
            "eval",
            "--json",
            "--no-write-lock-file",
            "--override-input",
            "monad",
            MONAD,
            f"path:.#{output}{name}",
            "--apply",
            apply,
            status=status,
        )

    def reads(self, apply: str, name: str = "") -> object:
        return json.loads(STORE.sub("", self.ask(apply, name).stdout))

    def refuses(self, *said: str) -> None:
        refusal = self.ask(BUILDS, ".web", status=1).stderr
        for words in said:
            self.assertIn(words, refusal)

    def test_a_new_folder_is_the_template_alone_and_has_no_machine(
        self,
    ) -> None:
        template = MODULE / "template"
        self.assertEqual(
            {
                name: (template / name).read_text("utf-8")
                for name in (".gitignore", "flake.nix")
            },
            {
                file.name: file.read_text("utf-8")
                for file in self.folder.iterdir()
            },
        )
        self.assertEqual([], self.reads(NAMES))

    def test_the_template_follows_the_releases_of_monad(self) -> None:
        asked = ("eval", "--raw", "--file", "flake.nix", "inputs.monad.url")
        self.assertEqual(
            "github:andreaaazo/monad/stable?dir=monados",
            self.run_in(self.folder, "nix", *FLAGS, *asked).stdout,
        )

    def test_the_folder_makes_each_machine_it_says(self) -> None:
        self.add_host("attic", '{ timeZone = "UTC"; }')
        self.add_host("web")
        self.add_person("alice")
        self.add_person("bob", '{ git.author = "Bob Verdi"; }')
        self.write("hosts/notes.txt", "a file is no host")
        self.write("people/notes.txt", "a file is no person")
        head = self.run_in(MODULE, "git", "rev-parse", "HEAD").stdout.strip()

        says = self.reads(SAYS)
        self.assertIsInstance(says, dict)
        revisions = {machine.pop("revision") for machine in says.values()}
        self.assertLessEqual(revisions, {head, f"{head}-dirty"})
        people = {"alice": "Alice Rossi", "bob": "Bob Verdi"}
        self.assertEqual(
            {
                "attic": {
                    "facter": "hosts/attic/facter.json",
                    "name": "attic",
                    "people": people,
                    "recipient": "hosts/attic/key.pub",
                    "timeZone": "UTC",
                },
                "web": {
                    "facter": "hosts/web/facter.json",
                    "name": "web",
                    "people": people,
                    "recipient": "hosts/web/key.pub",
                    "timeZone": "Europe/Zurich",
                },
            },
            says,
        )

    def test_a_machine_stays_as_it_was_when_another_enters(self) -> None:
        self.add_host("web")
        self.add_person("alice")
        before = self.reads(BUILDS, ".web")
        self.add_host("attic", '{ user = "bob"; }')
        self.add_person("bob")
        self.assertEqual(before, self.reads(BUILDS, ".web"))

    def test_an_iso_holds_the_people_and_its_own_host_alone(self) -> None:
        def isos() -> dict[str, str]:
            asked = self.ask(ISOS, output="packages")
            return dict(json.loads(asked.stdout))

        self.write("flake.lock", json.dumps(LOCK))
        self.add_host("web")
        self.add_person("alice")
        before = isos()
        self.assertEqual({"iso", "iso-web"}, set(before))
        self.add_host("attic")
        after = isos()
        self.assertEqual(before, {name: after[name] for name in before})
        self.assertEqual({"iso", "iso-attic", "iso-web"}, set(after))
        self.assertEqual(3, len(set(after.values())))

    def test_a_host_takes_its_name_from_its_folder_alone(self) -> None:
        self.add_host("web", '{ name = "attic"; }')
        self.add_person("alice")
        self.refuses("monad.host.name' is defined multiple times")

    def test_an_error_names_the_file_of_the_host(self) -> None:
        self.add_host("web", "{ shoes = 1; }")
        self.add_person("alice")
        self.refuses("`monad.host.shoes' does not exist", "/hosts/web/host.nix")

    def test_an_error_names_the_file_of_the_person(self) -> None:
        self.add_host("web")
        self.add_person("alice")
        self.add_person("bob", "{ shoes = 1; }")
        self.refuses(
            "`monad.people.bob.shoes' does not exist", "/people/bob/person.nix"
        )


if __name__ == "__main__":
    unittest.main()

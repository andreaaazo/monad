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
  person = machine.config.monad.nix.part.people;
  revision = machine.config.system.configurationRevision;
}) machines"""
BUILDS = "machine: machine.config.system.build.toplevel.drvPath"
MAKES = """machine: let inherit (machine.config.environment) etc; in {
  built = machine.config.system.build.toplevel.drvPath;
  carries = builtins.listToAttrs (builtins.concatMap (name:
    if builtins.substring 0 6 name != "monad/" then [ ] else [ {
      name = builtins.substring 6 (-1) name;
      value = [
        etc.${name}.mode
        (if etc.${name}.text == null then builtins.readFile etc.${name}.source
          else etc.${name}.text)
      ];
    } ]) (builtins.attrNames etc));
}"""
KEY = f"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI{'A' * 43}"
KEYED = f'{{ sshKeys.laptop = "{KEY}"; }}'
OTHERS = "of-the-others"
PRIVATE = ("alice@example.org", OTHERS)
SSH_KEYS = f"""  sshKeys = {{
    laptop = "{KEY}";
  }};
"""
CARRIED = {
    "cloud": f"{{\n{SSH_KEYS}}}\n",
    "host": f"""{{
  git = {{
    author = "Alice Rossi";
    email = "alice@example.org";
  }};
  keyboards = {{ }};
{SSH_KEYS}}}
""",
    "server": f"{{\n{SSH_KEYS}}}\n",
}
LOCK = '{ "nodes": { "root": { } }, "root": "root", "version": 7 }'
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

    def add_host(self, name: str, *more: str, role: str = "host") -> None:
        host = (MODULE / f"tests/{role}.nix").read_text("utf-8")
        self.write(f"hosts/{name}/host.nix", host, *more)
        self.write(f"hosts/{name}/facter.json", json.dumps(REPORT))
        self.write("flake.lock", LOCK)

    def add_person(self, name: str, *more: str) -> None:
        person = (MODULE / "tests/person.nix").read_text("utf-8")
        self.write(f"people/{name}/person.nix", person, *more)

    def ask(
        self, apply: str, name: str = "", *, status: int = 0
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
            f"path:.#nixosConfigurations{name}",
            "--apply",
            apply,
            status=status,
        )

    def reads(self, apply: str, name: str = "") -> object:
        return json.loads(STORE.sub("", self.ask(apply, name).stdout))

    def fill(self, role: str) -> None:
        self.add_host("web", f"import ../common.nix # as {OTHERS}", role=role)
        self.write("hosts/common.nix", f'{{ timeZone = "UTC"; }} # {OTHERS}')
        self.write("hosts/web/key.pub", "age1pq1web")
        self.write("hosts/web/notes.txt", OTHERS)
        self.add_person("alice", f"{KEYED} # {OTHERS}")
        self.write("people/alice/owner.pub", "age1pq1owner")
        self.write("people/alice/wifi.sops.json", f'{{ "wifi": "{OTHERS}" }}')
        self.add_host(OTHERS, f'{{ user = "{OTHERS}"; }}')
        self.add_person(OTHERS, f'{{ git.author = "{OTHERS}"; }}')

    def holding(self, recipe: str) -> dict[str, list[str]]:
        asked = ("path-info", "--recursive", recipe)
        listed = self.run_in(self.folder, "nix", *FLAGS, *asked).stdout
        paths = [Path(line) for line in listed.splitlines()]
        self.assertIn(Path(recipe), paths)
        files = [
            file
            for path in paths
            for file in (path, *path.rglob("*"))
            if file.is_file() and not file.is_symlink()
        ]
        found = {}
        for file in files:
            held = file.read_bytes()
            if words := [word for word in PRIVATE if word.encode() in held]:
                found[str(file)] = words
        return found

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
        self.add_host("attic", '{ timeZone = "UTC"; user = "bob"; }')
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
                    "person": {"bob": "people/bob/person.nix"},
                    "recipient": "hosts/attic/key.pub",
                    "timeZone": "UTC",
                },
                "web": {
                    "facter": "hosts/web/facter.json",
                    "name": "web",
                    "people": people,
                    "person": {"alice": "people/alice/person.nix"},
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

    def test_a_machine_is_built_the_same_from_the_files_it_carries(
        self,
    ) -> None:
        copied = (
            "flake.lock",
            "flake.nix",
            "hosts/web/facter.json",
            "hosts/web/key.pub",
        )
        for role, person in CARRIED.items():
            with self.subTest(role):
                self.fill(role)
                files = {
                    place: (self.folder / place).read_text("utf-8")
                    for place in copied
                }
                made = self.reads(MAKES, ".web")
                self.assertIsInstance(made, dict)
                modes = {mode for mode, _ in made["carries"].values()}
                self.assertEqual({"0444"}, modes)
                held = {
                    place: text for place, (_, text) in made["carries"].items()
                }
                host = held["hosts/web/host.nix"]
                self.assertEqual(
                    files
                    | {
                        "hosts/web/host.nix": host,
                        "people/alice/person.nix": person,
                    },
                    held,
                )
                self.assertNotIn(OTHERS, host)
                shutil.rmtree(self.folder)
                for place, text in held.items():
                    self.write(place, text)
                self.assertEqual(made, self.reads(MAKES, ".web"))

    def test_a_folder_without_its_flake_or_its_lock_makes_no_machine(
        self,
    ) -> None:
        self.write(
            "flake.nix",
            "{ outputs = { monad, ... }: monad.lib.machines ./inner; }",
        )
        self.folder /= "inner"
        self.fill("server")
        self.write("flake.nix", "{ }")
        for name in ("flake.lock", "flake.nix"):
            with self.subTest(name):
                file = self.folder / name
                held = file.read_text("utf-8")
                file.unlink()
                self.folder = self.folder.parent
                self.refuses(f"the folder of this machine has no {name}")
                self.folder /= "inner"
                self.write(name, held)

    def test_nothing_of_another_reaches_a_server(self) -> None:
        self.fill("server")
        for given in ("./.", "self"):
            with self.subTest(given):
                self.write(
                    "flake.nix",
                    f"{{ outputs = {{ monad, self }}:"
                    f" monad.lib.machines {given}; }}",
                )
                built = str(self.reads(BUILDS, ".web"))
                self.assertEqual({}, self.holding(built))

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

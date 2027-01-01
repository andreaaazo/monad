# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests, in the real Nix, that a folder of machines makes what it says."""

import json
import os
import re
import shlex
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
PLAN = "plan: plan"
NAMES = "machines: builtins.attrNames machines"
SAYS = """machines: builtins.mapAttrs (_: machine: {
  inherit (machine.config.monad.host) facter name recipient timeZone;
  people = builtins.mapAttrs (_: person: person.git.author)
    machine.config.monad.people;
  person = machine.config.monad.nix.part.people;
  revision = machine.config.system.configurationRevision;
}) machines"""
ISOS = """packages: builtins.mapAttrs (_: iso: iso.drvPath)
  (removeAttrs packages [ "cloud" ])"""
BUILDS = "machine: machine.config.system.build.toplevel.drvPath"
MEETS = """machines: builtins.mapAttrs
  (_: machine: machine.config.monad.folder.others) machines"""
RECIPE = "package: package.drvPath"
STATE = "copy: copy.state"
COPIES = (
    "nix --extra-experimental-features 'nix-command flakes'"
    " run path:.#copy -- STICK"
)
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
ENTERS = """machine: builtins.mapAttrs
  (_: user: user.openssh.authorizedKeys.keys)
  (machine.pkgs.lib.filterAttrs
    (_: user: user.openssh.authorizedKeys.keys != [ ])
    machine.config.users.users)"""
KEY = f"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI{'A' * 43}"
SIGNS = [KEY.replace("A" * 43, letter * 43) for letter in "CB"]
KEYED = f'{{ sshKeys.laptop = "{KEY}"; }}'
OTHERS = "of-the-others"
READS_MAIL = """{ config, lib, ... }: {
  monad.secrets.values =
    lib.mkIf ((config.monad.host or { }).name or "" == "web") {
      mail = {
        file = config.monad.host.recipient
          + "/../../../people/alice/deep/mail.sops.json";
        user = "alice";
      };
    };
}
"""
MAIL = {
    "mail": "ENC[AES256_GCM,data:trial,type:str]",
    "sops": {
        "age": [
            {"recipient": key, "enc": "trial"}
            for key in ("age1pq1owner", "age1pq1web", "age1pq1attic")
        ]
    },
}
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


def guide() -> str:
    text = (MODULE / "installer/README.md").read_text("utf-8")
    steps = text.split("\n## Install a Server in the Cloud\n")[1]
    return steps.split("\n## ")[0]


def commands() -> list[list[str]]:
    lines = re.findall(r"^ *(nix .*)$", guide(), re.MULTILINE)
    return [shlex.split(line) for line in lines]


class Folder(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name).resolve()
        self.monad = MONAD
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
        self,
        apply: str,
        name: str = "",
        *,
        of: str = "nixosConfigurations",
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
            self.monad,
            f"path:.#{of}{name}",
            "--apply",
            apply,
            status=status,
        )

    def reads(
        self, apply: str, name: str = "", *, of: str = "nixosConfigurations"
    ) -> object:
        return json.loads(STORE.sub("", self.ask(apply, name, of=of).stdout))

    def give(self, folder: str) -> None:
        self.write(
            "flake.nix",
            f"{{ outputs = {{ monad, self }}: monad.lib.machines {folder}; }}",
        )

    def plan(self) -> object:
        return json.loads(self.ask(PLAN, of="lib.secrets.plan").stdout)

    def version(self) -> str:
        asked = ("eval", "--json", "path:.#version")
        return self.run_in(self.folder, "nix", *FLAGS, *asked).stdout.strip()

    def fill(self, role: str) -> None:
        self.add_host("web", f"import ../common.nix # as {OTHERS}", role=role)
        self.write("hosts/common.nix", f'{{ timeZone = "UTC"; }} # {OTHERS}')
        self.write("hosts/web/key.pub", "age1pq1web")
        self.write("hosts/web/notes.txt", OTHERS)
        self.add_person("alice", f"{KEYED} # {OTHERS}")
        self.write("people/alice/owner.pub", "age1pq1owner")
        self.write("people/alice/wifi.sops.json", f'{{ "wifi": "{OTHERS}" }}')
        if role != "host":
            for name, signs in zip((OTHERS, "web-2"), SIGNS, strict=True):
                device = {
                    "meets": f"meets-{OTHERS}",
                    "opens": f"age1pq1-{OTHERS}",
                    "person": OTHERS,
                    "signs": signs,
                    "version": 1,
                }
                self.write(f"devices/{name}.json", json.dumps(device))
            server = {"address": f"at-{OTHERS}", "version": 1}
            self.write("devices/web.json", json.dumps(server))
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

    def data_in(self, iso: str) -> dict[str, str]:
        asked = ("path-info", "--recursive", iso)
        listed = self.run_in(self.folder, "nix", *FLAGS, *asked).stdout
        found = [
            path
            for path in map(Path, listed.splitlines())
            if (path / "hosts/web/host.nix").is_file()
        ]
        self.assertEqual(1, len(found), found)
        return {
            str(file.relative_to(found[0])): file.read_text("utf-8")
            for file in found[0].rglob("*")
            if file.is_file()
        }

    def name_a_secret(self) -> None:
        copy = TemporaryDirectory()
        self.addCleanup(copy.cleanup)
        monad = Path(copy.name).resolve()
        for name in self.run_in(MODULE, "git", "ls-files").stdout.splitlines():
            (monad / name).parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(MODULE / name, monad / name)
        modules = monad / "modules"
        (modules / "default.nix").rename(modules / "all.nix")
        (modules / "mail.nix").write_text(READS_MAIL, encoding="utf-8")
        (modules / "default.nix").write_text(
            "{ imports = [ ./all.nix ./mail.nix ]; }", encoding="utf-8"
        )
        self.monad = f"path:{monad}"

    def move_to(self, files: dict[str, str]) -> None:
        shutil.rmtree(self.folder)
        for place, text in files.items():
            self.write(place, text)

    def refuses(self, *said: str) -> None:
        refusal = self.ask(BUILDS, ".web", status=1).stderr
        for words in said:
            self.assertIn(words, refusal)


class FolderTest(Folder):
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

    def test_the_folder_says_who_reads_its_secrets(self) -> None:
        self.assertEqual({}, self.plan())
        self.add_host("web")
        self.add_person("alice")
        self.assertEqual({}, self.plan())
        self.write("hosts/web/key.pub", "age1pq1web")

        reader = {"recipient": "age1pq1web", "enc": "trial"}
        self.write(
            "people/alice/mail.sops.json",
            json.dumps({"sops": {"age": [reader]}}),
        )
        self.assertIn(
            "there is no people/alice/owner.pub",
            self.ask(PLAN, of="lib.secrets.plan", status=1).stderr,
        )
        self.write("people/alice/owner.pub", "age1pq1alice")
        plan = {
            "people/alice/mail.sops.json": {
                "add": {"the owner": "age1pq1alice"},
                "owner": {
                    "file": "people/alice/owner.pub",
                    "key": "age1pq1alice",
                },
                "remove": ["age1pq1web"],
            }
        }
        for given in ("./.", "self"):
            with self.subTest(given):
                self.give(given)
                self.assertEqual(plan, self.plan())

    def test_a_reader_that_left_warns_and_changes_no_machine(self) -> None:
        self.add_host("web")
        self.add_person("alice")
        self.write("hosts/web/key.pub", "age1pq1web")
        self.write("people/alice/owner.pub", "age1pq1alice")
        before = self.ask(BUILDS, ".web")
        self.assertNotIn("monad.secrets", before.stderr)
        readers = [
            {"recipient": key, "enc": "trial"}
            for key in ("age1pq1alice", "age1pq1stolen")
        ]
        self.write(
            "people/alice/mail.sops.json",
            json.dumps({"sops": {"age": readers}}),
        )
        after = self.ask(BUILDS, ".web")
        self.assertEqual(before.stdout, after.stdout)
        self.assertEqual(1, after.stderr.count("monad.secrets: whoever"))
        self.assertIn(
            "alice/mail.sops.json, by the key that ends in ge1pq1stolen.",
            after.stderr,
        )

    def test_the_folder_starts_the_command_of_its_secrets(self) -> None:
        asked = ("--no-write-lock-file", "--override-input", "monad", MONAD)
        said = self.run_in(
            self.folder,
            *("nix", *FLAGS, "run", *asked, "path:.#secrets", "--", "--help"),
        ).stdout
        self.assertTrue(said.startswith("Usage: nix run path:.#secrets"), said)

    def test_an_iso_holds_the_people_and_its_own_host_alone(self) -> None:
        def isos() -> dict[str, str]:
            asked = self.ask(ISOS, of="packages.x86_64-linux")
            return dict(json.loads(asked.stdout))

        self.add_host("web")
        self.add_person("alice")
        before = isos()
        self.assertEqual({"iso", "iso-web"}, set(before))
        self.write("people/alice/owner.pub", "age1pq1alice")
        self.write("people/alice/deep/wifi.sops.json", "{ }")
        self.assertEqual(before, isos())
        self.add_host("attic")
        after = isos()
        self.assertEqual(before, {name: after[name] for name in before})
        self.assertEqual({"iso", "iso-attic", "iso-web"}, set(after))
        self.assertEqual(3, len(set(after.values())))
        self.give("self")
        self.assertEqual(set(after), set(isos()))

    def test_a_host_that_does_not_read_warns_and_stops_no_iso(self) -> None:
        self.add_host("web")
        self.add_person("alice")
        before = self.ask(RECIPE, ".iso", of="packages.x86_64-linux")
        web = "import ../web/host.nix"
        for name, host in {
            "gone": f'{web} // {{ timeZone = "zurich"; }}',
            "half": f'removeAttrs ({web}) [ "timeZone" ]',
            "nobody": f'{web} // {{ user = "nobody"; }}',
        }.items():
            self.add_host(name)
            self.write(f"hosts/{name}/host.nix", host)
        self.write("hosts/empty/key.pub", "age1pq1empty")
        made = "(builtins.mapAttrs (_: iso: iso.drvPath) isos)"
        names = "iso iso-gone iso-half iso-nobody iso-web"
        after = self.ask(
            f"isos: {{ inherit {made} {names}; }}", of="packages.x86_64-linux"
        )
        same = json.loads(after.stdout)["iso"]
        self.assertEqual(json.loads(before.stdout), same)
        warned = (
            r"The ISO offers a new machine nothing of hosts/(\S+):"
            r" its host\.nix lacks a value, or has a wrong one\."
        )
        found = re.findall(warned, after.stderr)
        self.assertEqual(["gone", "half", "nobody"], found)
        self.write("hosts/half/host.nix", "{ user = ")
        broken = self.ask(RECIPE, ".iso", of="packages.x86_64-linux", status=1)
        self.assertIn("/hosts/half/host.nix:1:", broken.stderr)

    def test_a_machine_meets_the_other_devices_that_its_folder_holds(
        self,
    ) -> None:
        self.add_host("attic")
        self.add_host("web")
        self.add_person("alice")
        self.assertEqual({"attic": False, "web": False}, self.reads(MEETS))
        self.write("devices/web.json", '{ "meets": "key", "version": 1 }')
        self.write("devices/stick.json", '{ "version": 1 }')
        self.write("devices/notes.txt", "a file is no device")
        self.write("devices/cut.json", "")
        self.write("devices/none.json", '{ "meets": "", "version": 1 }')
        self.assertEqual({"attic": True, "web": False}, self.reads(MEETS))
        self.write("devices/phone.json", '{ "meets": "key", "version": 2 }')
        self.assertEqual({"attic": True, "web": True}, self.reads(MEETS))

        isos = json.loads(self.ask(ISOS, of="packages.x86_64-linux").stdout)
        held = self.data_in(isos["iso-web"])
        self.assertEqual(
            {
                f"devices/{name}.json"
                for name in ("cut", "none", "phone", "stick", "web")
            }
            | {"devices/notes.txt"},
            {name for name in held if name.startswith("devices/")},
        )

    def test_what_no_look_shows_and_a_server_change_no_machine(self) -> None:
        self.add_host("attic")
        self.add_host("web", role="server")
        self.add_person("alice", KEYED)
        systems = f"builtins.mapAttrs (_: {BUILDS})"
        before = self.reads(systems)
        server = {
            "address": "192.0.2.7",
            "identity": KEY,
            "later": {"signs": KEY},
            "version": 1,
        }
        self.write("devices/web.json", json.dumps(server))
        device = json.dumps({"meets": "key", "signs": KEY, "version": 1})
        for name in (".json", ".monad-folder-x.json"):
            self.write(f"devices/{name}", device)
        self.assertEqual(before, self.reads(systems))
        self.write("devices/.x.json", device)
        after = self.reads(systems)
        self.assertNotEqual(before["attic"], after["attic"])
        self.assertNotEqual(before["web"], after["web"])

    def test_a_host_that_reads_a_secret_is_made_from_its_iso_or_part(
        self,
    ) -> None:
        mail = "people/alice/deep/mail.sops.json"
        for host in ("attic", "web"):
            self.add_host(host)
            self.write(f"hosts/{host}/key.pub", f"age1pq1{host}")
        self.add_person("alice")
        self.write("people/alice/owner.pub", "age1pq1owner")
        self.write("people/alice/wifi.sops.json", OTHERS)
        self.write(mail, json.dumps(MAIL))
        self.name_a_secret()
        made = self.reads(MAKES, ".web")
        self.assertIsInstance(made, dict)
        part = {place: text for place, (_, text) in made["carries"].items()}
        isos = self.ask(ISOS, of="packages.x86_64-linux").stdout
        held = self.data_in(json.loads(isos)["iso-web"])
        for name, files in (("iso", held), ("part", part)):
            with self.subTest(name):
                self.assertEqual(
                    {
                        *("flake.lock", "flake.nix", mail),
                        "hosts/web/facter.json",
                        "hosts/web/host.nix",
                        "hosts/web/key.pub",
                        "people/alice/person.nix",
                    },
                    set(files) - {".gitignore"},
                )
                self.move_to(files)
                asked = self.ask(MAKES, ".web")
                self.assertEqual(made, json.loads(STORE.sub("", asked.stdout)))
                self.assertNotIn("monad.secrets", asked.stderr)
                self.assertIn(
                    "there is no people/alice/owner.pub",
                    self.ask(PLAN, of="lib.secrets.plan", status=1).stderr,
                )

    def test_the_folder_gives_the_command_of_the_cloud(self) -> None:
        output = "packages.x86_64-linux"
        self.assertEqual(["cloud", "iso"], self.reads(NAMES, of=output))
        self.assertEqual(
            self.run_in(
                MODULE,
                "nix",
                *FLAGS,
                "eval",
                "--raw",
                f"{MONAD}#{output}.cloud.drvPath",
            ).stdout,
            self.reads(RECIPE, ".cloud", of=output),
        )

    def test_the_folder_gives_each_person_a_system_in_memory(self) -> None:
        self.add_person("alice", KEYED)
        self.add_person("bob")
        self.assertEqual(["alice", "bob"], self.reads(NAMES, of="lib.inMemory"))
        self.assertRegex(
            str(self.reads(RECIPE, ".alice", of="lib.inMemory")), r"\.drv$"
        )
        self.assertIn(
            "Nobody could enter the system in memory: bob has no key",
            self.ask(RECIPE, ".bob", of="lib.inMemory", status=1).stderr,
        )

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
                lets_in = {
                    f"devices/{number}.json": json.dumps(
                        {"signs": signs, "version": 1}, separators=(",", ":")
                    )
                    for number, signs in enumerate(sorted(SIGNS))
                    if role != "host"
                }
                self.assertEqual(
                    files
                    | lets_in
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
                self.give(given)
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
        self.add_person("bob", '{ sshKeys.laptop = "ssh-rsa AAAAB3Nza"; }')
        asked = self.ask(RECIPE, ".iso", of="packages.x86_64-linux", status=1)
        said = asked.stderr
        self.assertIn("If it says sshKeys, write there ssh-ed25519 ", said)
        self.assertIn('/people/bob/person.nix\': "ssh-rsa AAAAB3Nza"', said)


class CopyTest(Folder):
    def state(self) -> object:
        return self.reads(STATE, of="lib.copy")

    def test_the_folder_starts_the_command_of_its_copy(self) -> None:
        asked = ("--no-write-lock-file", "--override-input", "monad", MONAD)
        starts = ("run", *asked, "path:.#copy", "--", "--help")
        said = self.run_in(self.folder, "nix", *FLAGS, *starts).stdout
        self.assertTrue(said.startswith("Usage: nix run path:.#copy"), said)

    def test_the_state_of_a_folder_is_of_what_its_owner_writes(self) -> None:
        empty = self.state()
        self.assertRegex(str(empty), r"^[0-9a-f]{64}$")
        self.add_host("web")
        host = self.state()
        self.add_person("alice")
        whole = self.state()
        self.write("flake.lock", LOCK.replace("7", " 7"))
        self.write("copied", "in another day")
        self.write("notes.txt", "a note is no machine")
        self.assertEqual(whole, self.state())
        flake = (self.folder / "flake.nix").read_text("utf-8")
        self.write("flake.nix", f"{flake}# a note")
        self.assertEqual(4, len({empty, host, whole, self.state()}))

    def test_a_folder_given_by_its_path_or_by_itself_has_one_state(
        self,
    ) -> None:
        self.add_host("web")
        self.write(
            "flake.nix",
            "{ outputs = { monad, self }: { lib.copy.state ="
            " map (folder: (monad.lib.machines folder).lib.copy.state)"
            " [ ./. self ]; }; }",
        )
        by_path, by_itself = self.state()
        self.assertEqual(by_path, by_itself)

    def test_a_folder_that_changed_after_its_copy_says_so(self) -> None:
        self.add_host("web")
        self.add_person("alice")
        never = self.ask(BUILDS, ".web")
        self.write("copied", f"{self.state()}\n")
        just = self.ask(BUILDS, ".web")
        for asked in (never, just):
            self.assertNotIn("last copy", asked.stderr)
        self.add_person("bob")
        after = self.ask(BUILDS, ".web")
        self.assertEqual(1, after.stderr.count("after the last copy"))
        self.assertIn(COPIES, after.stderr)
        self.assertEqual({never.stdout}, {just.stdout, after.stdout})


class GuideTest(Folder):
    def test_the_guide_starts_the_folder_and_opens_its_command(self) -> None:
        starts, _, opens = commands()
        self.assertEqual(
            [
                "flake",
                "init",
                "--template",
                "github:andreaaazo/monad/stable?dir=monados",
            ],
            starts[3:],
        )
        self.run_in(self.folder, "git", "init", "--quiet")
        *command, output = ["eval" if it == "shell" else it for it in opens]
        self.assertRegex(
            self.run_in(
                self.folder,
                *command,
                "--raw",
                "--no-write-lock-file",
                "--override-input",
                "monad",
                MONAD,
                f"{output}.drvPath",
            ).stdout,
            r"-cloud\.drv$",
        )

    def test_a_lost_device_leaves_a_server_by_the_steps_with_no_pc(
        self,
    ) -> None:
        text = (MODULE / "installer/README.md").read_text("utf-8")
        section = text.split("\n## Update a Server without Your PC\n")[1]
        step = section.split("\n4. ")[1].split("\n5. ")[0]
        typed = "\n".join(re.findall(r"```bash\n(.*?)```", step, re.DOTALL))
        second = KEY.replace("A" * 43, "D" * 43)
        self.fill("server")
        self.add_person(
            "alice",
            f'{{ sshKeys = {{ lost = "{KEY}"; second = "{second}"; }}; }}',
        )
        made = self.reads(MAKES, ".web")
        self.assertIsInstance(made, dict)
        self.move_to(
            {name: held for name, (_, held) in made["carries"].items()}
        )
        restricted = [f"restrict {key}" for key in (KEY, second)]
        self.assertEqual(
            {
                "alice": [KEY, second],
                "monad-folder": [
                    *(f"restrict {key}" for key in sorted(SIGNS)),
                    *restricted,
                ],
            },
            self.reads(ENTERS, ".web"),
        )
        for name, value in (("<person>", "alice"), ("<lost>", "lost")):
            self.assertIn(name, typed)
            typed = typed.replace(name, value)
        self.run_in(self.folder, "sh", "-e", "-c", typed)
        self.assertEqual(
            {"alice": [second], "monad-folder": restricted[1:]},
            self.reads(ENTERS, ".web"),
        )

    def test_the_guide_takes_the_folder_back_by_a_command_of_monad(
        self,
    ) -> None:
        text = (MODULE / "installer/README.md").read_text("utf-8")
        [line] = re.findall(r"^ *(nix .*#restore' .*)$", text, re.MULTILINE)
        words = shlex.split(line)[-4:]
        monad = "github:andreaaazo/monad/stable?dir=monados"
        self.assertEqual(["run", f"{monad}#restore", "--", "<stick>"], words)
        asked = ("eval", "--raw", f"{MONAD}#restore.meta.mainProgram")
        said = self.run_in(self.folder, "nix", *FLAGS, *asked).stdout
        self.assertEqual("restore", said)

    def test_the_guide_starts_a_server_from_the_newest_release(self) -> None:
        _, moves, _ = commands()
        with TemporaryDirectory() as monad:
            release = Path(monad).resolve() / "flake.nix"
            self.write(
                "flake.nix",
                f'{{ inputs.monad.url = "path:{release.parent}";'
                " outputs = { monad, ... }: { inherit (monad) version; }; }",
            )
            told = []
            for version in (1, 2):
                release.write_text(
                    f"{{ outputs = _: {{ version = {version}; }}; }}"
                )
                if told:
                    told.append(self.version())
                self.run_in(self.folder, *moves)
                self.assertTrue((self.folder / "flake.lock").exists())
                told.append(self.version())
            self.assertEqual(["1", "1", "2"], told)

    def test_a_person_written_as_the_guide_says_enters_a_cloud_server(
        self,
    ) -> None:
        [person] = re.findall(r"```nix\n(.*?)```", guide(), re.DOTALL)
        self.write(
            "people/alice/person.nix",
            person.replace("ssh-ed25519 AAAA...", KEY),
        )
        self.add_host("web")
        self.write(
            "hosts/web/host.nix",
            (MODULE / "tests/cloud.nix").read_text("utf-8"),
        )
        self.assertRegex(str(self.reads(BUILDS, ".web")), r"\.drv$")


if __name__ == "__main__":
    unittest.main()

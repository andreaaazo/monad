# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests, in the real Nix, of the ISOs that a folder of machines makes."""

import json
import re

from test_template import ISOS, MAKES, OTHERS, PLAN, RECIPE, STORE, Folder

MAIL = {
    "mail": "ENC[AES256_GCM,data:trial,type:str]",
    "sops": {
        "age": [
            {"recipient": key, "enc": "trial"}
            for key in ("age1pq1owner", "age1pq1web", "age1pq1attic")
        ]
    },
}


class IsoTest(Folder):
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

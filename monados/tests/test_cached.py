# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""A test, in the real Nix, of what a machine builds since no cache has it."""

import json
import re
import shutil
import subprocess  # ruff: ignore[S404]  # Nix is a program.
import unittest
from pathlib import Path

MODULE = Path(__file__).resolve().parents[1]
MONAD = f"git+file://{MODULE.parent}?dir=monados&exportIgnore=1&shallow=1"
FLAGS = (
    "--extra-experimental-features",
    "nix-command flakes",
    "--flake-registry",
    "",
)
CARRIED = {"gnupg-programs", "grub-programs", "grub-x86_64-efi"}
OURS = {
    "lando": {*CARRIED, "grub-i386-pc", "monad-guard"},
    "r2d2": {
        *CARRIED,
        "grub-i386-pc",
        "linux-firmware",
        "monad-disks",
        "monad-guard",
    },
    "vader": {
        *CARRIED,
        "bluez",
        "kitty",
        "mesa",
        "monad-folder",
        "unicode.pf2",
        "xdg-desktop-portal",
        "xdg-desktop-portal-gtk",
    },
}
ELSEWHERE = (
    "grub2",
    "grub2_efi",
    "libusb-compat-0_1",
    "lklWithFirewall",
    "microcode-amd",
)
SYSTEMS = """machines: builtins.mapAttrs
  (_: machine: machine.config.system.build.toplevel.drvPath) machines"""
NIXPKGS = """machines:
let
  inherit ((builtins.head (builtins.attrValues machines)).pkgs) path;
  packages = import path { system = "x86_64-linux"; };
  sets = [
    packages
    packages.nerd-fonts
    packages.nixos-artwork.wallpapers
    packages.perlPackages
    packages.python3Packages
  ];
  recipes = name: map (set:
    let found = builtins.tryEval (set.${name}.drvPath or null);
    in if found.success then found.value else null) sets;
  plain = import (path + "/nixos/lib/eval-config.nix") {
    system = null;
    modules = [ {
      boot.loader.grub.enable = false;
      fileSystems."/" = {
        device = "/dev/none";
        fsType = "btrfs";
      };
      nixpkgs.hostPlatform = "x86_64-linux";
    } ];
  };
in
[
  plain.config.system.build.toplevel.drvPath
]
++ builtins.filter (found: found != null)
  (builtins.concatMap recipes (builtins.fromJSON NAMES))"""


def run(*command: str) -> str:
    done = subprocess.run(  # ruff: ignore[S603] # Every word is of this file.
        command, capture_output=True, check=False, text=True
    )
    if done.returncode:
        raise AssertionError(done.stderr)
    return done.stdout


def name_of(recipe: str) -> str:
    text = Path(recipe).read_text(encoding="utf-8")
    text = text.replace('\\"', '"').replace('":"', '","')
    fields = dict(
        re.findall(r'"(name|outputHash|pname|version)","([^"]+)"', text)
    )
    if "version" not in fields or "outputHash" in fields:
        return ""
    return fields.get("pname") or re.split(r"-(?=\d)", fields["name"])[0]


class Cached(unittest.TestCase):
    def setUp(self) -> None:
        nix = shutil.which("nix")
        if nix is None:
            self.fail("nix is not in the PATH of this test")
        self.nix = (nix, *FLAGS)

    def recipes(self, *roots: str) -> set[str]:
        needed = run(
            *self.nix, "path-info", "--derivation", "--recursive", *roots
        ).split()
        return {path for path in needed if path.endswith(".drv")}

    def evaluate(self, function: str) -> str:
        machines = f"{MONAD}#nixosConfigurations"
        return run(*self.nix, "eval", "--json", machines, "--apply", function)

    def test_a_machine_builds_these_packages_and_no_other(self) -> None:
        packages = {
            host: {
                recipe: name
                for recipe in self.recipes(system)
                if (name := name_of(recipe))
            }
            for host, system in json.loads(self.evaluate(SYSTEMS)).items()
        }
        names = {name for host in packages.values() for name in host.values()}
        names |= {name.replace("-", "") for name in names}
        names |= {name.removeprefix("nerd-fonts-") for name in names}
        asked = json.dumps(json.dumps(sorted({*names, *ELSEWHERE})))
        found = self.evaluate(NIXPKGS.replace("NAMES", asked))
        cached = self.recipes(*json.loads(found))
        self.assertEqual(
            {
                host: {
                    name
                    for recipe, name in built.items()
                    if recipe not in cached
                }
                for host, built in packages.items()
            },
            OURS,
            "a machine builds what no cache has, and downloads at each update"
            " all that builds it: take it from nixpkgs as it is, or write it"
            " in OURS of tests/test_cached.py",
        )

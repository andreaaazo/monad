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
OURS = {
    "lando": {"monad-guard"},
    "r2d2": {"linux-firmware", "monad-disks", "monad-guard"},
    "vader": {
        "monad-folder",
        "xdg-desktop-portal-gtk",
    },
}
ELSEWHERE = (
    "cacert",
    "gnupg24",
    "gnupgMinimal",
    "grub2",
    "grub2_efi",
    "kmod-blacklist-ubuntu",
    "kmod-debian-aliases",
    "libusb-compat-0_1",
    "lklWithFirewall",
    "makeInitrdNGTool",
    "netcat",
    "stdenv",
    "switch-to-configuration-ng",
)
SYSTEM = "machine: machine.config.system.build.toplevel.drvPath"
NIXPKGS = """machine:
let
  inherit (machine.pkgs) path;
  packages = import path { system = "x86_64-linux"; };
  recipe = name:
    let found = builtins.tryEval (packages.${name}.drvPath or null);
    in if found.success then found.value else null;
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
  packages.haskellPackages.ShellCheck.drvPath
  packages.pkgsStatic.stdenv.drvPath
  plain.config.system.build.toplevel.drvPath
]
++ builtins.filter (found: found != null)
  (map recipe (builtins.fromJSON NAMES))"""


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
        self.nix = (str(shutil.which("nix")), *FLAGS)
        self.store = str(shutil.which("nix-store"))

    def recipes(self, *roots: str) -> set[str]:
        needed = run(self.store, "--query", "--requisites", *roots).split()
        return {path for path in needed if path.endswith(".drv")}

    def evaluate(self, host: str, function: str) -> object:
        machine = f"{MONAD}#nixosConfigurations.{host}"
        return json.loads(
            run(*self.nix, "eval", "--json", machine, "--apply", function)
        )

    def test_a_machine_builds_these_packages_and_no_other(self) -> None:
        for host, ours in OURS.items():
            with self.subTest(host=host):
                packages = {
                    recipe: name
                    for recipe in self.recipes(str(self.evaluate(host, SYSTEM)))
                    if (name := name_of(recipe))
                }
                names = json.dumps(sorted({*packages.values(), *ELSEWHERE}))
                roots = self.evaluate(
                    host, NIXPKGS.replace("NAMES", json.dumps(names))
                )
                cached = self.recipes(*map(str, list(roots)))
                self.assertEqual(
                    {
                        name
                        for recipe, name in packages.items()
                        if recipe not in cached
                    },
                    ours,
                    f"{host} builds what no cache has, and downloads at each"
                    " update all that builds it: take it from nixpkgs as it is,"
                    " or write it in OURS of tests/test_cached.py",
                )

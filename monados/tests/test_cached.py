# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""A test, in the real Nix, of what a machine builds since no cache has it."""

import ast
import json
import re
import shutil
import subprocess  # ruff: ignore[S404]  # Nix is a program.
import unittest
from functools import cache
from pathlib import Path
from typing import TYPE_CHECKING, NamedTuple

if TYPE_CHECKING:
    from collections.abc import Iterable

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
    "lando": {
        *CARRIED,
        "closure-info",
        "etc-dump",
        "etc-metadata.erofs",
        "grub-i386-pc",
        "hwdb-without-names.bin",
        "linux-modules-headless",
        "monad-guard",
        "persistence-create-directories",
    },
    "r2d2": {
        *CARRIED,
        "closure-info",
        "etc-dump",
        "etc-metadata.erofs",
        "grub-i386-pc",
        "hwdb-without-names.bin",
        "linux-firmware",
        "linux-firmware-pc-server-zstd",
        "linux-modules-headless",
        "monad-disks",
        "monad-guard",
        "persistence-create-directories",
    },
    "vader": {
        *CARRIED,
        "age-without-plugins",
        "bluez",
        "etc-dump",
        "etc-metadata.erofs",
        "gnome-settings-daemon-gsettings-schemas",
        "hm_hmfontconfigdefaultfonts.xml",
        "hm_hmfontconfigfonts.xml",
        "hm_hmfontconfignodejavu.xml",
        "home-manager-files",
        "hyprland-settings",
        "kitty",
        "llvm-lib",
        "mesa",
        "monad-folder",
        "persistence-create-directories",
        "plymouth-initrd-fonts",
        "security-wrapper-fusermount3-x86_64-unknown-linux-musl",
        "unicode.pf2",
        "xdg-desktop-portal",
        "xdg-desktop-portal-gtk",
        "xkb-console-keymap",
    },
}
TOOLS = {
    "lando": {
        "bash-interactive^dev",
        "composefs^dev",
        "cpio",
        "erofs-utils",
        "gnupg",
        "go",
        "grub",
        "jq^dev",
        "kmod^dev",
        "linux^modules",
        "lvm2",
        "python3",
        "zram-generator",
    },
    "r2d2": {
        "amd-ucode",
        "bash-interactive^dev",
        "composefs^dev",
        "cpio",
        "erofs-utils",
        "gnupg",
        "go",
        "gptfdisk",
        "grub",
        "jq^dev",
        "kmod^dev",
        "linux-firmware",
        "linux^modules",
        "lvm2",
        "python3",
        "zram-generator",
        "zstd^dev",
    },
}
ELSEWHERE = (
    "grub2",
    "grub2_efi",
    "libusb-compat-0_1",
    "lklWithFirewall",
    "microcode-amd",
)
STDENV = "stdenv-linux"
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
      documentation.enable = false;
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


class Recipe(NamedTuple):
    name: str
    package: str
    fetched: bool
    keeps: bool
    asks: frozenset[tuple[str, str]]


@cache
def read(path: str) -> Recipe:
    text = Path(path).read_text(encoding="utf-8").removeprefix("Derive")
    _, asked, *_, settings = ast.literal_eval(text)
    fields = dict(settings)
    fields |= json.loads(fields.get("__json", "{}"))
    name = Path(path).stem[33:]
    named = fields.get("pname") or re.split(r"-(?=\d)", name)[0]
    return Recipe(
        name=re.sub(r"-\d[\w.]*", "", name),
        package=named if fields.get("version") or named == STDENV else "",
        fetched=bool(fields.get("outputHash")),
        keeps=not {"chosenOutputs", "text"}.isdisjoint(fields),
        asks=frozenset(
            (recipe, output) for recipe, outputs in asked for output in outputs
        ),
    )


def built(system: str, cached: set[str]) -> dict[str, Recipe]:
    found: dict[str, Recipe] = {}
    left = [system]
    while left:
        path = left.pop()
        recipe = read(path)
        if path in found or recipe.fetched:
            continue
        if recipe.package and path in cached:
            continue
        found[path] = recipe
        left += [asked for asked, _ in recipe.asks]
    return found


def tools(ours: dict[str, Recipe], system: str) -> dict[str, set[str]]:
    kept = set(ours[system].asks)
    kept = kept.union(*(one.asks for one in ours.values() if one.keeps))
    asked: dict[str, set[str]] = {}
    for recipe in ours.values():
        for path, output in recipe.asks - kept:
            if path not in ours and (package := read(path).package):
                name = package if output == "out" else f"{package}^{output}"
                asker = recipe.package or recipe.name
                asked.setdefault(asker, set()).add(name)
    return asked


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

    def unchanged(self, systems: Iterable[str]) -> tuple[str, set[str]]:
        packages = {
            recipe.package
            for system in systems
            for path in self.recipes(system)
            if not (recipe := read(path)).fetched
        } | set(ELSEWHERE)
        names = {name.removeprefix("nerd-fonts-") for name in packages}
        names |= packages | {name.replace("-", "") for name in packages}
        asked = json.dumps(json.dumps(sorted(names - {""})))
        bare, *found = json.loads(
            self.evaluate(NIXPKGS.replace("NAMES", asked))
        )
        return bare, self.recipes(bare, *found)

    def test_a_machine_builds_these_and_downloads_these_for_it(self) -> None:
        systems = json.loads(self.evaluate(SYSTEMS))
        bare, cached = self.unchanged(systems.values())
        plain = built(bare, cached)
        usual = {recipe.name for recipe in plain.values()}
        known = tools(plain, bare)
        for host, system in systems.items():
            with self.subTest(host=host):
                ours = built(system, cached)
                asks = {
                    name: new
                    for name, asked in tools(ours, system).items()
                    if (new := asked - known.get(name, set()))
                }
                self.assertEqual(
                    {one.package for one in ours.values() if one.package}
                    | asks.keys() - usual,
                    OURS[host],
                    f"{host} builds what no cache has, and downloads at each"
                    " update what it asks for: take it from nixpkgs as it is,"
                    f" or write it in OURS of tests/test_cached.py. {asks}",
                )
                self.assertEqual(
                    set().union(*asks.values()),
                    TOOLS.get(host, set().union(*asks.values())),
                    f"{host} downloads these at an update only to build: ask"
                    " for less, or write them in TOOLS of"
                    f" tests/test_cached.py. {asks}",
                )

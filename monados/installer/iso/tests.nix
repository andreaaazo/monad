# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, nixosSystem, ... }:
let
  iso = nixosSystem {
    modules = [
      ./.
      {
        _file = toString ./tests.nix;
        nixpkgs.hostPlatform = "x86_64-linux";
      }
    ];
  };
in
{
  testIsCompressedWithoutTheRacesOfMksquashfs = {
    expr =
      let
        inherit (iso.pkgs.squashfs-tools) patches version;
        names = map (patch: patch.name) patches;
      in
      lib.versionAtLeast version "4.7.6"
      || lib.all (fix: lib.elem "${fix}.patch" names) [
        "58f659e105c6f42343805b9204ecd6657c482dc2"
        "c96f0ecd47aabedd489dc0f8241894c8d068ce4f"
      ];
    expected = true;
  };

  testStartsFromAUsbStick = {
    expr = iso.config.system.build.image.usbBootable;
    expected = true;
  };

  testCarriesAgeForTheKeyOfTheMachine = {
    expr =
      lib.elem iso.pkgs.age
        (import ./program.nix {
          inherit lib;
          inherit (iso) pkgs;
          installer = null;
          reference = null;
          repository = null;
          revision = null;
        }).environment.systemPackages;
    expected = true;
  };
}

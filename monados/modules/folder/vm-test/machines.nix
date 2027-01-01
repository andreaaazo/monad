# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";
in
{
  name = "folder";

  globalTimeout = 10 * 60;

  qemu.forceAccel = true;

  nodes.monados = { pkgs, ... }: {
    imports = [ slices ];

    monad = {
      folder.enable = true;
      nix = {
        enable = true;
        folder = true;
        leftovers = true;
      };
      persistence.enable = true;
      users = {
        enable = true;
        name = person;
      };
    };

    environment.systemPackages = [ pkgs.gitMinimal ];
    networking = {
      nftables.enable = true;
      resolvconf.enable = false;
    };
    services.userborn.enable = true;
    system.switch.enable = true;
    time.timeZone = "UTC";
    users.users = {
      root.hashedPassword = lib.mkForce null;
      ${person} = {
        hashedPasswordFile = lib.mkForce null;
        password = "disko";
      };
    };

    virtualisation = {
      additionalPaths = [ pkgs.hello ];
      diskImage = null;
      emptyDiskImages = [
        256
        256
      ];
      fileSystems = {
        "/persist" = {
          autoFormat = true;
          device = "/dev/vda";
          fsType = "btrfs";
          neededForBoot = true;
        };
        "/persist/monad" = {
          autoFormat = true;
          device = "/dev/vdb";
          fsType = "btrfs";
          options = [ "commit=300" ];
        };
      };
      graphics = false;
      memorySize = 2048;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./steps.py}
    main(monados, "${person}", "${nodes.monados.nixpkgs.pkgs.hello}")
  '';
}

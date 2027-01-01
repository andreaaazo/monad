# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";
in
{
  name = "folder-stick";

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

    environment.systemPackages = [
      pkgs.age
      pkgs.dosfstools
      pkgs.exfatprogs
      pkgs.expect
      pkgs.gitMinimal
      (pkgs.callPackage ../program/restore.nix { })
    ];
    networking = {
      nftables.enable = true;
      resolvconf.enable = false;
    };
    services.userborn.enable = true;
    time.timeZone = "UTC";
    users.users = {
      root.hashedPassword = lib.mkForce null;
      ${person} = {
        hashedPasswordFile = lib.mkForce null;
        password = "disko";
      };
    };

    virtualisation = {
      diskImage = null;
      emptyDiskImages = [ 128 ];
      fileSystems."/persist" = {
        autoFormat = true;
        device = "/dev/vda";
        fsType = "ext4";
        neededForBoot = true;
      };
      graphics = false;
      memorySize = 2048;
      qemu.options = [ "-device qemu-xhci,id=usb" ];
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./stick.py}
    main(monados, "${person}", "${nodes.monados.monad.folder.copy}")
  '';
}

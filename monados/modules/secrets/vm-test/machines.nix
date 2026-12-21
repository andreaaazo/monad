# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";
in
{
  name = "secrets";

  globalTimeout = 5 * 60;

  qemu.forceAccel = true;

  nodes.monados = {
    imports = [ slices ];

    monad = {
      persistence.enable = true;
      secrets = {
        enable = true;
        recipient = ./key.pub;
        values.trial = {
          file = ./trial.sops.json;
          user = person;
        };
      };
    };

    networking.resolvconf.enable = false;
    services.userborn.enable = true;
    time.timeZone = "UTC";
    users = {
      mutableUsers = false;
      users = {
        root.hashedPassword = lib.mkForce null;
        ${person}.isNormalUser = true;
      };
    };

    virtualisation = {
      diskImage = null;
      emptyDiskImages = [ 64 ];
      fileSystems."/persist" = {
        autoFormat = true;
        device = "/dev/vda";
        fsType = "ext4";
        neededForBoot = true;
      };
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(monados, "${./key.txt}", "${person}")
  '';
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  wire = import ../wire.nix;

  far = "192.0.2.3";

  pc = number: { pkgs, ... }: {
    imports = [ slices ];

    monad = {
      folder = {
        enable = true;
        others = true;
      };
      network = {
        enable = true;
        clients = "anywhere";
        wifi = "saving";
      };
      nix.enable = true;
      persistence.enable = true;
      users = {
        enable = true;
        name = person;
      };
    };

    environment.systemPackages = [
      pkgs.gitMinimal
      pkgs.wireguard-tools
    ];
    networking = {
      interfaces = lib.mkForce { };
      resolvconf.enable = false;
    };
    services = {
      chrony.enable = lib.mkForce false;
      userborn.enable = true;
    };
    systemd.network.networks."10-link" = {
      address = [ "192.0.2.${toString number}/24" ];
      gateway = [ far ];
      matchConfig.Name = "eth1";
    };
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
      emptyDiskImages = [ 256 ];
      fileSystems."/persist" = {
        autoFormat = true;
        device = "/dev/vda";
        fsType = "ext4";
        neededForBoot = true;
      };
      graphics = false;
      memorySize = 2048;
      restrictNetwork = true;
      vlans = [ 1 ];
    };
  };
in
{
  name = "folder-meet";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    desk = pc 1;
    lap = pc 2;

    stranger = { pkgs, ... }: {
      environment.systemPackages = [
        pkgs.tcpdump
        pkgs.wireguard-tools
      ];
      networking = {
        firewall.enable = false;
        interfaces.eth1.ipv4.addresses = lib.mkForce [
          {
            address = far;
            prefixLength = 24;
          }
        ];
      };
      virtualisation = {
        graphics = false;
        restrictNetwork = true;
        vlans = [ 1 ];
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./meet.py}
    main(desk, lap, stranger, "${person}", ${builtins.toJSON wire})
  '';
}

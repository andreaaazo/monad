# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  wire = "eth1";

  addresses = {
    owner = "192.0.2.2";
    holder = "192.0.2.3";
    stranger = "192.0.2.4";
  };

  machine = {
    networking = {
      interfaces = lib.mkForce { };
      useDHCP = lib.mkForce false;
      useNetworkd = true;
    };
    virtualisation = {
      graphics = false;
      vlans = [ 1 ];
    };
  };

  keys = pkgs: import (pkgs.path + "/nixos/tests/ssh-keys.nix") pkgs;
in
{
  name = "ssh";

  globalTimeout = 7 * 60;

  qemu.forceAccel = true;

  nodes = {
    server =
      { pkgs, ... }:
      let
        key = lib.removeSuffix " snakeoil" (keys pkgs).snakeOilEd25519PublicKey;
      in
      {
        imports = [
          machine
          slices
        ];

        monad = {
          network = {
            enable = true;
            wifi = "saving";
          };
          persistence.enable = true;
          ssh = {
            enable = true;
            keys.trial = key;
          };
          users = {
            enable = true;
            name = person;
          };
        };

        environment.systemPackages = [ pkgs.mkpasswd ];
        networking.wireless.iwd.enable = lib.mkForce false;
        services = {
          chrony.enable = lib.mkForce false;
          userborn.enable = true;
        };
        system.switch.enable = true;
        systemd.network.networks."99-ethernet-default-dhcp" = {
          matchConfig = lib.mkForce { Name = wire; };
          networkConfig.DHCP = "yes";
        };
        time.timeZone = "UTC";
        users.users = {
          bob = {
            isNormalUser = true;
            openssh.authorizedKeys.keys = [ key ];
          };
          root = {
            hashedPassword = lib.mkForce null;
            openssh.authorizedKeys.keys = [ key ];
          };
        };

        virtualisation = {
          diskImage = null;
          emptyDiskImages = [ 2048 ];
          fileSystems."/persist" = {
            autoFormat = true;
            device = "/dev/vda";
            fsType = "ext4";
            neededForBoot = true;
          };
        };
      };

    other = { pkgs, ... }: {
      imports = [ machine ];

      environment = {
        etc.key = {
          mode = "0400";
          source = (keys pkgs).snakeOilEd25519PrivateKey;
        };
        systemPackages = [
          pkgs.nmap
          pkgs.python3
        ];
      };
      networking.firewall.enable = false;
      systemd.network.networks.wire = {
        address = [
          "192.0.2.1/24"
          "2001:db8:1::1/64"
        ]
        ++ map (address: "${address}/24") (lib.attrValues addresses);
        dhcpServerConfig = {
          PoolOffset = 100;
          PoolSize = 1;
        };
        ipv6Prefixes = [ { Prefix = "2001:db8:1::/64"; } ];
        matchConfig.Name = wire;
        networkConfig = {
          DHCPServer = true;
          IPv6AcceptRA = false;
          IPv6SendRA = true;
        };
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(server, other, "${person}", ${builtins.toJSON addresses})
  '';
}

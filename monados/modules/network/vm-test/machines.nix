# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  far = "203.0.113.5";

  cards = {
    first = {
      model = "virtio-net-pci";
      network = 1;
      mac = "52:54:00:12:09:01";
      told = "5054:ff:fe12:901";
    };
    second = {
      model = "e1000e";
      network = 1;
      mac = "52:54:00:12:09:02";
      told = "5054:ff:fe12:902";
    };
    third = {
      model = "virtio-net-pci";
      network = 2;
      mac = "52:54:00:12:09:03";
      told = "5054:ff:fe12:903";
    };
  };

  near = address: prefix: name: {
    address = [ "${address}/24" ];
    ipv6Prefixes = [ { Prefix = prefix; } ];
    matchConfig.Name = name;
    networkConfig = {
      DHCPServer = true;
      IPv6SendRA = true;
    };
  };
in
{
  name = "network";

  globalTimeout = 5 * 60;

  qemu.forceAccel = true;

  nodes = {
    server = {
      imports = [ slices ];

      monad.network = {
        enable = true;
        clients = lib.mkDefault "wired";
        wifi = "saving";
      };

      networking.wireless.iwd.settings.DriverQuirks.DefaultInterface =
        "mac80211_hwsim";

      services.chrony.enable = lib.mkForce false;

      specialisation.pc.configuration.monad.network.clients = "anywhere";

      system.switch.enable = true;

      virtualisation = {
        graphics = false;
        qemu.networkingOptions = lib.mkForce (
          lib.concatLists (
            lib.mapAttrsToList (name: card: [
              "-device ${card.model},id=${name},netdev=${name},mac=${card.mac}"
              ''-netdev vde,id=${name},sock="$QEMU_VDE_SOCKET_${toString card.network}"''
            ]) cards
          )
        );
        vlans = [ ];
      };
    };

    other = {
      networking = {
        firewall.enable = false;
        interfaces = lib.mkForce { };
        useNetworkd = true;
      };

      systemd.network = {
        netdevs.far.netdevConfig = {
          Kind = "dummy";
          Name = "far";
        };
        networks = {
          "10-far" = {
            address = [ "${far}/32" ];
            matchConfig.Name = "far";
          };
          "10-first" = near "192.0.2.1" "2001:db8:1::/64" "eth1";
          "10-second" = near "198.51.100.1" "2001:db8:2::/64" "eth2";
        };
      };

      virtualisation = {
        graphics = false;
        restrictNetwork = true;
        vlans = [
          1
          2
        ];
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./machines.py}
    main(server, other, "${far}", ${builtins.toJSON cards})
  '';
}

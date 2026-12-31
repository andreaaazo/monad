# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  far = import ./internet.nix {
    inherit lib;
    server = "server";
  };

  router = "2001:db8::1";
in
{
  name = "clock";

  globalTimeout = 10 * 60;

  qemu.forceAccel = true;

  nodes = {
    internet = {
      imports = [ far.node ];

      networking.interfaces.eth1.ipv6.addresses = [
        {
          address = router;
          prefixLength = 64;
        }
      ];
    };

    server = { nodes, pkgs, ... }: {
      imports = [ slices ];

      boot.kernelParams = [ "no-kvmclock" ];

      monad.network = {
        enable = true;
        clients = "anywhere";
      };

      networking = {
        interfaces = lib.mkForce { };
        useNetworkd = true;
      };

      security.pki.certificateFiles = [
        "${far.certificates { inherit nodes pkgs; }}/authority.pem"
      ];

      systemd.network.networks = {
        "10-eth0" = {
          matchConfig.Name = "eth0";
          linkConfig.Unmanaged = true;
        };

        "10-eth1" = {
          address = [
            "10.9.0.2/24"
            "2001:db8::2/64"
          ];
          gateway = [
            "10.9.0.1"
            router
          ];
          matchConfig.Name = "eth1";
        };
      };

      virtualisation = {
        graphics = false;
        qemu.options = [ "-rtc base=2001-01-01T00:00:00" ];
        restrictNetwork = true;
        vlans = [ 1 ];
      };
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./clock.py}
    main(
        server,
        internet,
        ${builtins.toJSON (far.clocks nodes)},
        ${builtins.toJSON (far.resolvers nodes)},
    )
  '';
}

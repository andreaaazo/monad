# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  wire = import ../wire.nix;

  far = "192.0.2.3";

  pc = import ./pc.nix {
    inherit
      far
      lib
      person
      slices
      ;
  };
in
{
  name = "folder-meet";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    desk = pc 1 { monad.folder.others = true; };
    lap = pc 2 { monad.folder.others = true; };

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

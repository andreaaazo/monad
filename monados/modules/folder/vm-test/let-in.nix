# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  wire = import ../wire.nix;

  door = import ../guest.nix;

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
  name = "folder-let-in";

  globalTimeout = 10 * 60;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [ ./meet.py ])
  ];

  qemu.forceAccel = true;

  nodes = {
    desk = pc 1 { specialisation.among.configuration.monad.folder.others = true; };

    lap = pc 2 { monad.folder.others = true; };

    stranger = { pkgs, ... }: {
      environment.systemPackages = [
        pkgs.tcpdump
        pkgs.wireguard-tools
      ];
      networking.firewall.enable = false;
      virtualisation = {
        graphics = false;
        restrictNetwork = true;
        vlans = [ 1 ];
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./let-in.py}
    main(
        (desk, lap, stranger),
        "${person}",
        ${builtins.toJSON wire},
        ${builtins.toJSON door},
    )
  '';
}

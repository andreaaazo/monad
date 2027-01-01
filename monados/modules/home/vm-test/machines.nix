# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";
in
{
  name = "home";

  globalTimeout = 5 * 60;

  node.pkgsReadOnly = false;

  qemu.forceAccel = true;

  nodes.monados = {
    imports = [
      slices
      ../../../tests/without-a-role.nix
    ];

    monad = {
      desktop = {
        enable = true;
        compositor = "hyprland";
      };
      home = {
        enable = true;
        git = {
          author = "Alice Rossi";
          email = "alice@example.org";
        };
        keyboards.qemu-qemu-usb-keyboard = "ch";
      };
      keyboard = {
        enable = true;
        layout = "de";
      };
      persistence.enable = true;
      users = {
        enable = true;
        name = person;
      };
    };

    users.users.${person} = {
      hashedPasswordFile = lib.mkForce null;
      password = "disko";
    };

    virtualisation = {
      cores = 2;
      memorySize = 2048;
      qemu.options = [ "-device qemu-xhci,id=usb" ];
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./steps.py}
    main(
        monados,
        "${person}",
        "${lib.getExe nodes.monados.programs.hyprland.package}",
    )
  '';
}

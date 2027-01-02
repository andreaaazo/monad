# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choose,
  config,
  lib,
  ...
}:
let
  cores = 4;

  person = "alice";

  plays = seeds: ''main(machine, "${person}", ${toString cores}, "${seeds}")'';
in
{
  name = "folder-stories";
  passthru.pieces = {
    folder-stories = plays "1-20";
    folder-stories-more = plays "21-40";
  };

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  nodes.machine = { pkgs, ... }: {
    boot = {
      kernelParams = lib.mkAfter [ "clocksource=tsc" ];
      tmp.useTmpfs = true;
    };
    environment.systemPackages = [
      (pkgs.callPackage ../program/stories.nix {
        age = pkgs.callPackage ../age.nix { };
      })
    ];
    users.users.${person}.isNormalUser = true;
    virtualisation = {
      inherit cores;
      memorySize = 4096;
    };
  };

  testScript = ''
    ${builtins.readFile ./stories.py}
    ${choose config}
  '';
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  slices,
  ...
}:
let
  crasher = pkgs.writeShellScriptBin "crasher" ''kill -SEGV "$$"'';
  directory = "/var/lib/trial";
  file = "/var/lib/seed/kept";
  person = "alice";
  private = ".ssh";
in
{
  name = "persistence";

  globalTimeout = 5 * 60;

  qemu.forceAccel = true;

  nodes.monados = {
    imports = [
      slices
      ../../../tests/without-a-role.nix
    ];

    monad.persistence = {
      enable = true;
      directories = [ directory ];
      files = [ file ];
      users.${person} = {
        directories = [ ".local/state" ];
        private = [ private ];
      };
    };

    system.switch.enable = true;
    systemd.services."crasher@" = {
      environment.TOKEN = "token-in-the-environment";
      serviceConfig = {
        ExecStart = "${lib.getExe crasher} token-in-the-arguments";
        Type = "oneshot";
        User = "%i";
      };
    };
    users.users.${person}.isNormalUser = true;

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
    main(monados, "${directory}", "${person}", "${private}")
  '';
}

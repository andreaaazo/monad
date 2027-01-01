# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  server,
  ...
}:
{
  boot = {
    bcache.enable = false;
    swraid = {
      enable = true;
      mdadmConf = ''
        AUTO -all
        PROGRAM ${lib.getExe' pkgs.util-linux "logger"}
      '';
    };
  };

  hardware = {
    enableAllHardware = true;
    enableRedistributableFirmware = lib.mkForce false;
    firmware = [ server.pkgs.linux-firmware ];
  };
}

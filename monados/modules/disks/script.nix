# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  inherit (config.disko) checkScripts devices;

  enough = pkgs // {
    writers = pkgs.writers // {
      makeScriptWriter = pkgs.writers.makeScriptWriter.override {
        makeBinaryWrapper = pkgs.makeShellWrapper;
      };
    };
    zfs = pkgs.emptyDirectory;
  };
in
{
  config = lib.mkIf config.monad.disks.enable {
    system.build = {
      inherit
        (lib.mapAttrs (_: lib.mkForce) (
          devices._scripts {
            checked = checkScripts;
            pkgs = enough;
          }
        ))
        diskoScript
        ;
    };
  };
}

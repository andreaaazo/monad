# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.power;

  report = import ./report.nix { inherit config lib; };

  modes = lib.filter (lib.hasPrefix "amd_pstate=") config.boot.kernelParams;

  startsActive = lib.last ([ null ] ++ modes) == "amd_pstate=active";
in
{
  config =
    lib.mkIf (cfg.enable && (!cfg.battery || (report.cppc && startsActive)))
      {
        services.tlp.settings = {
          CPU_SCALING_GOVERNOR_ON_AC = "performance";
          CPU_SCALING_GOVERNOR_ON_SAV = "powersave";
        };
      };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.memory;

  swapsToDisk = config.swapDevices != [ ];
in
{
  config = lib.mkIf cfg.enable {
    boot.zswap.enable = swapsToDisk;

    zramSwap = {
      enable = !swapsToDisk;
      memoryMax = lib.mapNullable (
        gibibytes: gibibytes * 1024 * 1024 * 1024
      ) cfg.compressed;
      memoryPercent = 100;
    };
  };
}

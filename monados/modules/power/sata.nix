# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.power;
in
{
  config = lib.mkIf (cfg.enable && !cfg.battery) {
    boot.kernelParams = [ "ahci.mobile_lpm_policy=1" ];
  };
}

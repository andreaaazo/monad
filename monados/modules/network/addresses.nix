# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.network;
in
{
  config = lib.mkIf cfg.enable {
    hardware.facter.detected.dhcp.enable = false;

    networking.useNetworkd = true;
  };
}

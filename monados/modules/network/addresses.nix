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

    systemd.network.networks."99-ethernet-default-dhcp" = {
      dhcpV4Config.SendHostname = false;
      dhcpV6Config.SendHostname = false;
    };
  };
}

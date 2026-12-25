# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.network;
in
{
  config = lib.mkIf (cfg.enable && cfg.clients == "anywhere") {
    monad.persistence.directories = [ "/var/lib/iwd" ];

    networking.wireless.iwd = {
      enable = true;
      settings = lib.mkMerge [
        { General.AddressRandomization = "network"; }
        (lib.mkIf (cfg.wifi == "fast") {
          DriverQuirks.PowerSaveDisable = "*";
          Scan.MaximumPeriodicScanInterval = 60;
        })
      ];
    };

    systemd.network.networks."99-wireless-client-dhcp" = {
      dhcpV4Config.Anonymize = true;
      dhcpV6Config = {
        DUIDType = "link-layer";
        SendHostname = false;
      };
    };
  };
}

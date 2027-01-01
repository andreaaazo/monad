# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.network;

  wanted = cfg.clients == "anywhere" && options.monad.network.wifi.isDefined;
in
{
  config = lib.mkIf (cfg.enable && wanted) {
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
      ipv6AcceptRAConfig.Token = "prefixstable";
      networkConfig = {
        IPv6LinkLocalAddressGenerationMode = "random";
        IPv6PrivacyExtensions = lib.mkForce true;
      };
    };
  };
}

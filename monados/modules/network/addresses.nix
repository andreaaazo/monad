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

  provided = "systemd/network/50-provider.network";
in
{
  config = lib.mkIf cfg.enable {
    environment.etc = lib.mkIf (
      cfg.clients == "anywhere" && !options.monad.network.wifi.isDefined
    ) { ${provided}.source = "${config.monad.persistence.root}/etc/${provided}"; };

    hardware.facter.detected.dhcp.enable = false;

    networking.useNetworkd = true;

    systemd.network.networks."99-ethernet-default-dhcp" = {
      dhcpV4Config.SendHostname = false;
      dhcpV6Config.SendHostname = false;
      ipv6AcceptRAConfig.Token = "prefixstable";
      networkConfig.IPv6PrivacyExtensions = lib.mkForce config.networking.wireless.iwd.enable;
    };
  };
}

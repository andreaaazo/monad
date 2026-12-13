# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.network = {
    enable = lib.mkEnableOption "the network: wired and Wi-Fi, addresses from DHCP, DNS over TLS, authenticated time, and a firewall with no open port";
    wifi = lib.mkOption {
      type = lib.types.enum [
        "fast"
        "saving"
      ];
      description = "What the Wi-Fi card favours: `fast` keeps it always awake and looks for a lost network at least every minute, `saving` lets it sleep between packets and waits up to five minutes.";
    };
  };
}

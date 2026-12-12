# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  imports = [
    ./addresses.nix
    ./dns.nix
    ./firewall.nix
    ./tcp.nix
    ./wifi.nix
  ];

  options.monad.network.enable = lib.mkEnableOption "the network: wired and Wi-Fi, addresses from DHCP, DNS over TLS, and a firewall with no open port";
}

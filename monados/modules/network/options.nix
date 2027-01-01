# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.network = {
    enable = lib.mkEnableOption "the network: wired and Wi-Fi, addresses from DHCP, by cable an IPv6 one that does not hold the MAC, where the Wi-Fi is on also a temporary one, which is all that sites see, DNS over TLS, a clock that follows two authenticated servers that agree, and a firewall that opens no port but those that another slice asks for, and lets no ICMP redirect in or out";
    clients = lib.mkOption {
      type = lib.types.enum [
        "anywhere"
        "wired"
      ];
      description = "Who gets an answer from the ports that the firewall opens, and from a ping: `wired`, only a machine on a network that a cable of this one reaches, whatever its router lets through, and the Wi-Fi is off, since its way out would let the Internet in; `anywhere`, the Internet too, and with no `wifi` the machine also takes the static addresses of `/persist/etc/systemd/network/50-provider.network`, which the installer writes. The console of the machine never depends on it.";
    };
    wifi = lib.mkOption {
      type = lib.types.enum [
        "fast"
        "saving"
      ];
      description = "What the Wi-Fi card favours: `fast` keeps it always awake and looks for a lost network at least every minute, `saving` lets it sleep between packets and waits up to five minutes. Not set, the Wi-Fi is off.";
    };
  };
}

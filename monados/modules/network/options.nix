# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.network = {
    enable = lib.mkEnableOption "the network: wired and Wi-Fi, addresses from DHCP, IPv6 ones for the Internet made without the MAC but in the cloud, and temporary ones too where the Wi-Fi is on, DNS over TLS, a clock that follows two authenticated servers that agree and answer within a second, or else the one of the board, and a firewall that opens no port but those that another slice asks for, and lets no ICMP redirect in or out; without `systemd-machined`, the registry of containers and virtual machines";
    clients = lib.mkOption {
      type = lib.types.enum [
        "anywhere"
        "wired"
      ];
      description = "Who gets an answer from the ports that the firewall opens, and from a ping: `wired`, only a machine on a network that a cable of this one reaches, whatever its router lets through, and the Wi-Fi is off, since its way out would let the Internet in; `anywhere`, the Internet too, and with no `wifi` the Wi-Fi is off and the machine also takes the static addresses of `/persist/etc/systemd/network/50-provider.network`, which the installer writes. The console of the machine never depends on it.";
    };
    hosted = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Whether a host may stop this machine while it runs, as a provider does to a virtual one: its clock comes back behind by as long as the stop, and for some minutes still counts as right. The hardware report says that a machine is virtual, never who may stop it. With it, a clock more than thirty seconds off is right again in one step whenever two time servers agree, and one less off within six minutes of that. The date then jumps under the programs that run, nearly always forward, and one that counts on a date that only goes on may be hurt. Without it the date jumps only when the service starts; later an hour takes half a day. Whoever holds the network and passes for two time servers, by their keys or by an authority that signs for both, moves the clock at a start, and with this at any time; one time server alone never does. The network alone moves it by seconds once it runs, by up to 47 in a day in which it keeps every answer away, and by some two minutes at a start with a wrong clock.";
    };
    wifi = lib.mkOption {
      type = lib.types.enum [
        "fast"
        "saving"
      ];
      description = "What the Wi-Fi card favours: `fast` keeps it always awake and looks for a lost network at least every minute, `saving` lets it sleep between packets and waits up to five minutes.";
    };
  };
}

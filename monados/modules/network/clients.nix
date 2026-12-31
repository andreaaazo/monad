# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.network;

  wiredCards = 1;

  question = 1;

  wayOut = 100;

  wayOutBy = gateway: {
    Gateway = gateway;
    Table = wayOut;
  };
in
{
  config = lib.mkIf (cfg.enable && cfg.clients == "wired") {
    networking.nftables.tables.clients = {
      family = "inet";
      content = ''
        chain input {
          type filter hook input priority filter - 1; policy accept;
          iifname "lo" accept
          ct state != new accept
          iifgroup != ${toString wiredCards} drop
          meta mark set ${toString question} fib saddr . mark oif missing drop
        }
      '';
    };

    systemd.network.networks."99-ethernet-default-dhcp" = {
      dhcpV4Config = {
        RoutesToDNS = false;
        RoutesToNTP = false;
        UseGateway = false;
        UseRoutes = false;
      };
      ipv6AcceptRAConfig = {
        UseGateway = false;
        UseRedirect = false;
        UseRoutePrefix = false;
      };
      linkConfig.Group = wiredCards;
      routes = map wayOutBy [
        "_dhcp4"
        "_ipv6ra"
      ];
      routingPolicyRules = [
        {
          Family = "both";
          FirewallMark = question;
          InvertRule = true;
          Priority = 32767;
          Table = wayOut;
        }
      ];
    };
  };
}

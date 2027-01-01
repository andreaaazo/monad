# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.folder;

  door = import ./guest.nix;

  answers = "ip6 saddr fe80::/10 udp dport @${door.open} udp length 100 @th,64,32 0x02000000";

  command = pkgs.writeShellApplication {
    name = "monad-folder";
    text = ''
      exec ${
        lib.getExe' (pkgs.callPackage ./program {
          nix = config.nix.package;
        }) "monad-folder"
      } /etc/monad-folder.json "$@"
    '';
  };
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion =
          config.networking.firewall.enable && config.networking.nftables.enable;
        message = "monad.folder opens its ports to the machines of a link alone, by rules of nftables in the firewall: enable monad.network, or networking.firewall with networking.nftables.";
      }
    ];

    environment.systemPackages = [ command ];

    networking = {
      firewall.extraInputRules = "${answers} socket wildcard 1 accept";
      nftables.tables.nixos-fw.content = lib.mkBefore ''
        set ${door.open} {
          type inet_service
          flags timeout
        }

        set ${door.heard} {
          type ipv6_addr
          size 64
          flags dynamic, timeout
          timeout 1m
        }

        chain ${door.heard} {
          type filter hook input priority filter - 1; policy accept;
          ${answers} add @${door.heard} { ip6 saddr }
        }
      '';
    };
  };
}

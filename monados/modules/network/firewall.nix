# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.network;

  noRedirectAt = hook: ''
    chain ${hook} {
      type filter hook ${hook} priority filter; policy accept;
      icmp type redirect drop
      icmpv6 type nd-redirect drop
    }
  '';
in
{
  config = lib.mkIf cfg.enable {
    networking.nftables = {
      enable = true;
      tables.redirects = {
        family = "inet";
        content = noRedirectAt "input" + noRedirectAt "output";
      };
    };
  };
}

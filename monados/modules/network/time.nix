# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.network;
in
{
  config = lib.mkIf cfg.enable {
    monad.persistence.directories = [ "/var/lib/chrony" ];

    services.chrony = {
      enable = true;
      enableMemoryLocking = false;
      enableNTS = true;
      enableRTCTrimming = false;
      extraConfig = "rtcsync";
      servers = [
        "any.time.nl"
        "nts.netnod.se"
        "ptbtime1.ptb.de"
        "time.cloudflare.com"
      ];
    };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.network;

  clocks = lib.importJSON ./clocks.json;

  authorities = "/etc/${
    config.environment.etc."ssl/certs/ca-certificates.crt".target
  }";
in
{
  config = lib.mkIf cfg.enable {
    monad.persistence.directories = [ "/var/lib/chrony" ];

    networking.hosts = lib.zipAttrs (
      lib.mapAttrsToList (name: addresses: lib.genAttrs addresses (_: name)) clocks
    );

    services.chrony = {
      enable = true;
      enableMemoryLocking = false;
      enableNTS = true;
      enableRTCTrimming = false;
      makestep = lib.mkIf cfg.hosted {
        threshold = 30;
        limit = -1;
      };
      extraConfig = lib.concatLines (
        map (name: "pool ${name} iburst maxntsretry 10 maxsources 1 nts") (
          lib.attrNames clocks
        )
        ++ [
          "minsources 2"
          "nocerttimecheck 1"
          "nosystemcert"
          "ntstrustedcerts ${authorities}"
          "rtcsync"
        ]
      );
      servers = [ ];
    };
  };
}

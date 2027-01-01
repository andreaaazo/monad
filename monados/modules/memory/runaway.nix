# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.memory;
in
{
  config = lib.mkIf cfg.enable {
    systemd = {
      oomd.enable = false;

      tmpfiles.settings = lib.mkIf (cfg.kept != null) {
        memory."/sys/kernel/mm/lru_gen/min_ttl_ms".w.argument = toString cfg.kept;
      };
    };
  };
}

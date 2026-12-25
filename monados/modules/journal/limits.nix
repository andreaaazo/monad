# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.journal;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.journal keeps the journal under monad.persistence.root: enable monad.persistence.";
      }
    ];

    services.journald.settings.Journal = {
      MaxFileSec = "7day";
      MaxRetentionSec = "90day";
      SplitMode = "none";
      Storage = "persistent";
      SystemMaxUse = "1G";
    };
  };
}

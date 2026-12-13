# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;
in
{
  config = lib.mkIf cfg.enable {
    systemd.coredump.settings.Coredump.Storage = "none";
  };
}

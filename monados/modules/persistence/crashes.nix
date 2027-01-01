# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;

  withoutTheJournal.serviceConfig.TemporaryFileSystem = "/run/systemd/journal:ro";
in
{
  config = lib.mkIf cfg.enable {
    systemd = {
      coredump.settings.Coredump = {
        ProcessSizeMax = 0;
        Storage = "none";
      };
      services = {
        "systemd-coredump@" = withoutTheJournal;
        systemd-coredumpd = withoutTheJournal;
      };
    };
  };
}

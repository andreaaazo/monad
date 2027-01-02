# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.ssh;
in
{
  config = lib.mkIf (cfg.enable && cfg.keepsMemory) {
    systemd = {
      services = lib.mapAttrs (_: amount: { serviceConfig.MemoryMin = amount; }) {
        dbus-broker = "16M";
        sshd = "32M";
        systemd-journald = "32M";
        systemd-logind = "16M";
      };

      slices = {
        system = {
          overrideStrategy = "asDropin";
          sliceConfig.MemoryMin = "96M";
        };
        user.sliceConfig.MemoryMin = "96M";
      };

      units."init.scope" = {
        overrideStrategy = "asDropin";
        text = ''
          [Scope]
          MemoryMin=32M
        '';
      };
    };
  };
}

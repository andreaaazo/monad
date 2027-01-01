# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.ssh.enable {
    systemd = {
      services =
        lib.genAttrs
          [
            "dbus-broker"
            "sshd"
            "systemd-journald"
            "systemd-logind"
          ]
          (_: {
            serviceConfig.Slice = "entry.slice";
          });

      slices = {
        entry = {
          description = "What lets a person in, with memory of its own";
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

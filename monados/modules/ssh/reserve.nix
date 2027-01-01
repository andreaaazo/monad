# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.ssh.enable {
    systemd = {
      services =
        lib.mapAttrs
          (_: amount: {
            serviceConfig = {
              MemoryMin = amount;
              Slice = "entry.slice";
            };
          })
          {
            dbus-broker = "16M";
            sshd = "32M";
            systemd-journald = "32M";
            systemd-logind = "16M";
          };

      slices = {
        entry = {
          description = "What lets a person in, with memory of its own";
          sliceConfig.MemoryMin = "96M";
          unitConfig.DefaultDependencies = false;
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

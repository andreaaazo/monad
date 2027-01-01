# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.boot;
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    boot = {
      initrd.systemd = {
        dbus.enable = false;
        tpm2.enable = false;
      };
      kexec.enable = false;
    };
    systemd.tpm2.enable = false;
  };
}

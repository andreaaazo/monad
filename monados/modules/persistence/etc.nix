# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;
in
{
  config = lib.mkIf cfg.enable {
    system.etc.overlay = {
      enable = true;
      mutable = false;
    };

    boot.initrd.systemd = {
      tmpfiles.settings.machine-id."/sysroot${cfg.root}/etc/machine-id".f.argument =
        "uninitialized";
      mounts = [
        {
          what = "/sysroot${cfg.root}/etc/machine-id";
          where = "/sysroot/etc/machine-id";
          type = "none";
          options = "bind";
          unitConfig.DefaultDependencies = false;
          after = [ "systemd-tmpfiles-setup-sysroot.service" ];
          before = [ "initrd.target" ];
          requiredBy = [ "initrd.target" ];
        }
      ];
    };
  };
}

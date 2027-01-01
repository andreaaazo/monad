# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = !config.networking.resolvconf.enable;
        message = "monad.persistence makes /etc read-only, where resolvconf writes resolv.conf: use systemd-resolved.";
      }
      {
        assertion = config.time.timeZone != null;
        message = "monad.persistence makes /etc read-only, where timedated writes localtime: set time.timeZone.";
      }
      {
        assertion = !config.users.mutableUsers;
        message = "monad.persistence makes /etc read-only, where passwd and the other shadow tools create their lock files: set users.mutableUsers to false.";
      }
    ];

    system.etc.overlay = {
      enable = true;
      mutable = false;
    };

    boot.initrd.systemd = {
      managerEnvironment.SYSTEMD_DEFAULT_MOUNT_RATE_LIMIT_INTERVAL_SEC = "0";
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

    systemd.managerEnvironment.SYSTEMD_DEFAULT_MOUNT_RATE_LIMIT_INTERVAL_SEC = "1";
  };
}

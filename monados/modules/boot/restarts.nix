# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  cfg = config.monad.boot;

  state = "monad-boot";
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    monad.persistence.directories = [ "/var/lib/${state}" ];

    systemd.services.monad-boot-restarts = {
      description = "Let a panic restart this server, three times in a row at most";
      wantedBy = [ "sysinit.target" ];
      before = [
        "shutdown.target"
        "sysinit.target"
        "systemd-modules-load.service"
        "systemd-udev-trigger.service"
      ];
      conflicts = [ "shutdown.target" ];
      restartIfChanged = false;
      unitConfig.DefaultDependencies = false;
      serviceConfig = {
        Type = "exec";
        ExecStart = "${
          lib.getExe' (pkgs.callPackage ./program {
            programs = [ "monad-boot" ];
          }) "monad-boot"
        } restarts";
        RemainAfterExit = true;
        CapabilityBoundingSet = "";
        DevicePolicy = "closed";
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        NoNewPrivileges = true;
        PrivateNetwork = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectSystem = "strict";
        RestrictAddressFamilies = "none";
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        StateDirectory = state;
        StateDirectoryMode = "0700";
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
      };
    };
  };
}

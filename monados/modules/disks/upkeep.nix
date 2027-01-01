# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  utils,
  ...
}:
let
  inherit (config.monad.disks) server;

  inherit (import ./legs.nix { inherit config lib; })
    behind
    check
    disks
    leg
    md
    mirrors
    mounts
    onBtrfs
    part
    partition
    ran
    reading
    renewing
    results
    returning
    setsOf
    trying
    ;

  program = pkgs.callPackage ./program { };

  monthly = {
    OnCalendar = "monthly";
    AccuracySec = "1d";
    Persistent = true;
  };

  confined = {
    Type = "oneshot";
    StateDirectory = results;
    CapabilityBoundingSet = [ "CAP_SYS_ADMIN" ];
    LockPersonality = true;
    MemoryDenyWriteExecute = true;
    NoNewPrivileges = true;
    PrivateNetwork = true;
    PrivateTmp = true;
    ProtectClock = true;
    ProtectControlGroups = true;
    ProtectHome = true;
    ProtectHostname = true;
    ProtectKernelLogs = true;
    ProtectKernelModules = true;
    ProtectSystem = "strict";
    RestrictNamespaces = true;
    RestrictRealtime = true;
    RestrictSUIDSGID = true;
    SystemCallArchitectures = "native";
    SystemCallFilter = [ "@system-service" ];
  };

  adding = confined // {
    KillMode = "process";
    TimeoutStopSec = 10;
    DeviceAllow = [
      "block-device-mapper rw"
      "block-md rw"
    ];
    DevicePolicy = "closed";
    ReadWritePaths = [
      "-/run/mdadm"
      "-${behind}"
      "-${ran}"
    ];
    RestrictAddressFamilies = "AF_UNIX";
  };

  reads =
    adding
    // {
      RuntimeDirectory = reading;
    }
    // lib.optionalAttrs md {
      DeviceAllow = adding.DeviceAllow ++ [
        "/dev/loop-control rw"
        "/dev/mapper/control rw"
        "block-loop rw"
      ];
      SystemCallFilter = adding.SystemCallFilter ++ [ "@mount" ];
    };

  replaces = adding // {
    Type = "exec";
    DeviceAllow =
      adding.DeviceAllow
      ++ [ "/dev/mapper/control rw" ]
      ++ lib.concatMap (
        disk:
        map (held: "${partition held disk} rw") (
          map (set: part set disk) (setsOf disk) ++ lib.optional (onBtrfs disk) "data"
        )
      ) disks;
    PrivateNetwork = false;
    ReadWritePaths = adding.ReadWritePaths ++ [ "-/run/cryptsetup" ];
    RestrictAddressFamilies = "AF_NETLINK AF_UNIX";
    RuntimeDirectory = "monad-disks";
    RuntimeDirectoryMode = "0700";
    RuntimeDirectoryPreserve = true;
    SystemCallFilter = adding.SystemCallFilter ++ [ "@mount" ];
  };
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
        assertions = [
          {
            assertion =
              server.alone
              || lib.all (swap: lib.hasPrefix "/dev/" swap.device) config.swapDevices;
            message = "monad.disks.server has two disks or more, and swaps to a file: the read before an old disk comes back skips the blocks around it.";
          }
        ];

        monad.persistence.directories = [
          "/var/lib/btrfs"
          "/var/lib/${results}"
        ];

        services.btrfs.autoScrub = {
          enable = true;
          fileSystems = [ "/" ] ++ lib.attrValues mounts;
        };

        systemd = {
          services = {
            "btrfs-scrub@" = {
              after = [ "${reading}.service" ];
              restartIfChanged = false;
              serviceConfig = {
                ExecStop = lib.mkForce "${lib.getExe (pkgs.callPackage ./cancel.nix { })} %f";
                ExecStopPost = "${lib.getExe' program "monad-disks"} record-scrub %f \${EXIT_STATUS}";
                StateDirectory = [ results ];
              };
            };
            ${check} = {
              description = "Read both copies of each block of %i";
              restartIfChanged = false;
              serviceConfig = confined // {
                ExecStart = "${lib.getExe' program "monad-disks"} check-array %i";
                BindPaths = [ "/dev/mapper/control" ];
                DeviceAllow = [ "/dev/mapper/control rw" ];
                KillMode = "mixed";
                PrivateDevices = true;
                RestrictAddressFamilies = "none";
              };
            };
            ${trying} = {
              description = "Try whether the key stick opens the system";
              restartIfChanged = false;
              serviceConfig = confined // {
                ExecStart = "${lib.getExe' program "monad-disks"} try-stick";
                CapabilityBoundingSet = "";
                DeviceAllow = [
                  "/dev/md_system r"
                  "/dev/disk/by-partuuid/${server.stick} r"
                ];
                DevicePolicy = "closed";
                KillMode = "mixed";
                RestrictAddressFamilies = "AF_ALG";
              };
            };
          }
          // lib.optionalAttrs (!server.alone) {
            ${returning} = {
              description = "Add again the disks that the start left out of their arrays";
              wantedBy = [ "multi-user.target" ];
              before = [
                "systemd-user-sessions.service"
              ]
              ++ lib.optional md "systemd-cryptsetup@fast.service";
              restartIfChanged = false;
              serviceConfig = adding // {
                ExecStart = "${lib.getExe' program "monad-disks"} return-disks";
                RemainAfterExit = true;
                TimeoutStartSec = 50;
                RuntimeDirectory = returning;
                RuntimeDirectoryPreserve = true;
              };
            };
            ${reading} = {
              description = "Read what the disks in use hold before an old disk comes back";
              wants = lib.optional md "modprobe@loop.service";
              after = [ "${returning}.service" ] ++ lib.optional md "modprobe@loop.service";
              restartIfChanged = false;
              serviceConfig = reads // {
                ExecStart = "${lib.getExe' program "monad-disks"} read-disks";
              };
            };
            ${renewing} = {
              description = "Go on with the replace of a disk that was cut";
              wantedBy = [ "${returning}.service" ];
              after = [
                "${returning}.service"
                "${reading}.service"
              ]
              ++ map (mount: "${utils.escapeSystemdPath mount}.mount") (lib.attrValues mounts)
              ++ map (disk: "unlock-${leg disk}.service") (lib.filter onBtrfs disks);
              unitConfig.ConditionPathExists = "/var/lib/${results}/replace.json";
              restartIfChanged = false;
              serviceConfig = replaces // {
                ExecStart = "${lib.getExe' program "monad-disks"} resume-replace";
              };
            };
          };
          timers = {
            ${check} = {
              description = "Read both copies of each block of %i each month";
              timerConfig = monthly;
            };
            ${trying} = {
              description = "Try each month whether the key stick opens the system";
              wantedBy = [ "timers.target" ];
              timerConfig = monthly;
            };
          };
          targets.timers.wants = map (array: "${check}${array}.timer") mirrors;
        };

        system.preSwitchChecks.monad-disks = "${lib.getExe' program "monad-disks"} lets-update";
      };
}

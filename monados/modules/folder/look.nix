# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.folder;

  inherit (config.monad) nix users;

  program = pkgs.callPackage ./program { nix = config.nix.package; };

  settings = "monad-folder.json";

  does = word: "${lib.getExe' program "monad-folder"} /etc/${settings} ${word}";

  asTheLook = lib.concatLists (
    lib.mapAttrsToList
      (
        name: value:
        map (one: "--property=${name}=${if one == true then "yes" else toString one}") (
          lib.toList value
        )
      )
      (
        removeAttrs config.systemd.services.monad-folder.serviceConfig [
          "CPUSchedulingPolicy"
          "ExecStart"
          "ExecStopPost"
          "IOSchedulingClass"
          "TimeoutStartSec"
          "Type"
        ]
      )
  );

  profiles = "/nix/var/nix/profiles";

  run = "monad-folder";
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = nix.enable && nix.folder;
        message = "monad.folder keeps the history of monad.nix.repository, which holds no whole folder here: enable monad.nix, with monad.nix.folder.";
      }
      {
        assertion = config.monad.persistence.enable;
        message = "monad.folder loses its history and its key at each start without monad.persistence: enable it.";
      }
      {
        assertion = users.enable;
        message = "monad.folder works as the person of monad.users, whose folder it is: enable monad.users.";
      }
    ];

    environment.etc.${settings}.text = builtins.toJSON {
      agent = config.systemd.services.monad-folder-key.environment.SSH_AUTH_SOCK;
      cache = "/var/cache/${run}";
      carry = import ./door.nix;
      enter = {
        confined = asTheLook;
        door = import ./guest.nix;
        held = "/run/monad-folder-let-in";
        key = "${dirOf cfg.key}/folder_wireguard";
        wire = import ./wire.nix;
      };
      folder = nix.repository;
      host = config.networking.hostName;
      kept = "${profiles}/system";
      lib = "${pkgs.path + "/lib"}";
      meet =
        if cfg.others then
          {
            called = "/run/monad-folder-call/called.json";
            gives = does "give";
            wire = import ./wire.nix;
          }
        else
          null;
      meets = "/run/monad-folder-meets/key";
      opens = "/run/monad-folder-opens/key";
      person = users.name;
      run = "/run/${run}";
      inherit (cfg) state;
    };

    monad.persistence.directories = [ cfg.state ];

    systemd = {
      paths.monad-folder = {
        description = "Look at the owner's folder once this machine keeps another system, or its owner chose";
        wantedBy = [ "paths.target" ];
        pathConfig.PathChanged = [
          profiles
          "${cfg.state}/answer.json"
        ];
      };

      services.monad-folder = {
        description = "Sign what changed in the owner's folder";
        requires = [ "monad-folder-key.service" ];
        after = [ "monad-folder-key.service" ];
        restartIfChanged = false;
        startLimitIntervalSec = 0;
        unitConfig.RequiresMountsFor = [
          cfg.state
          nix.repository
        ];
        serviceConfig = import ./sight.nix { inherit (config) monad; } // {
          BindPaths = [ nix.repository ];
          CPUSchedulingPolicy = "idle";
          CapabilityBoundingSet = [ "" ];
          CacheDirectory = run;
          CacheDirectoryMode = "0700";
          ExecStart = "-${does "look"}";
          ExecStopPost = "-${does "stopped"}";
          IOSchedulingClass = "idle";
          KillMode = "mixed";
          LockPersonality = true;
          MemoryMax = "2G";
          NoNewPrivileges = true;
          OOMPolicy = "continue";
          PrivateDevices = true;
          PrivateTmp = true;
          ProtectClock = true;
          ProtectControlGroups = true;
          ProtectHome = true;
          ProtectHostname = true;
          ProtectKernelLogs = true;
          ProtectKernelModules = true;
          ProtectKernelTunables = true;
          ProtectSystem = "strict";
          ReadWritePaths = [ nix.repository ];
          RestrictAddressFamilies = [
            "AF_INET"
            "AF_INET6"
            "AF_NETLINK"
            "AF_UNIX"
          ];
          RestrictNamespaces = true;
          RestrictRealtime = true;
          RestrictSUIDSGID = true;
          RuntimeDirectory = run;
          RuntimeDirectoryPreserve = true;
          StateDirectory = baseNameOf cfg.state;
          StateDirectoryMode = "0700";
          SystemCallArchitectures = "native";
          SystemCallFilter = [ "@system-service" ];
          TimeoutStartSec = "10min";
          Type = "oneshot";
          User = users.name;
        };
      };

      timers.monad-folder = {
        description = "Look at the owner's folder each minute";
        wantedBy = [ "timers.target" ];
        timerConfig = {
          AccuracySec = "10s";
          OnActiveSec = "0";
          OnUnitInactiveSec = "1min";
        };
      };
    };
  };
}

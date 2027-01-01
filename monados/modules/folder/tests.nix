# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  onEachRole,
  ...
}:
let
  inherit ((machine { }).config)
    environment
    monad
    programs
    services
    systemd
    ;

  off = option: { settings.monad.${option}.enable = lib.mkForce false; };

  withoutStore =
    text:
    lib.concatStringsSep " " (
      map (
        word:
        let
          end = builtins.match "([-+]*)/nix/store/[^/]+/bin/(.+)" word;
        in
        if end == null then word else lib.concatStrings end
      ) (lib.splitString " " text)
    );

  confined = {
    CapabilityBoundingSet = [ "" ];
    LockPersonality = true;
    NoNewPrivileges = true;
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
    RestrictNamespaces = true;
    RestrictRealtime = true;
    RestrictSUIDSGID = true;
    SystemCallArchitectures = "native";
    SystemCallFilter = [ "@system-service" ];
    User = "alice";
  };
in
{
  testKeepsTheHistoryOfAWorkstationAlone = {
    expr = onEachRole (config: config.monad.folder.enable);
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testTellsTheProgramWhereEverythingIs = {
    expr = builtins.fromJSON environment.etc."monad-folder.json".text;
    expected = {
      agent = "/run/monad-folder-key/agent";
      cache = "/var/cache/monad-folder";
      folder = "/persist/monad";
      host = "example";
      kept = "/nix/var/nix/profiles/system";
      meets = "/run/monad-folder-meets/key";
      person = "alice";
      run = "/run/monad-folder";
      state = "/var/lib/monad-folder";
    };
  };

  testKeepsTheHistoryThroughAReboot = {
    expr = lib.elem monad.folder.state monad.persistence.directories;
    expected = true;
  };

  testLooksAsThePersonAndWritesInTwoFolders = {
    expr =
      let
        service = systemd.services.monad-folder;
      in
      {
        inherit (service)
          after
          requires
          restartIfChanged
          startLimitIntervalSec
          ;
        config =
          service.serviceConfig
          // lib.genAttrs [ "ExecStart" "ExecStopPost" ] (
            name: withoutStore service.serviceConfig.${name}
          );
        mounts = service.unitConfig.RequiresMountsFor;
      };
    expected = {
      after = [
        "monad-folder-key.service"
        "monad-folder-meets.service"
      ];
      requires = [ "monad-folder-key.service" ];
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      config = confined // {
        CPUSchedulingPolicy = "idle";
        CacheDirectory = "monad-folder";
        CacheDirectoryMode = "0700";
        ExecStart = "-monad-folder /etc/monad-folder.json look";
        ExecStopPost = "-monad-folder /etc/monad-folder.json stopped";
        IOSchedulingClass = "idle";
        KillMode = "mixed";
        MemoryMax = "2G";
        OOMPolicy = "continue";
        ReadWritePaths = [ "/persist/monad" ];
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_NETLINK"
          "AF_UNIX"
        ];
        RuntimeDirectory = "monad-folder";
        RuntimeDirectoryPreserve = true;
        StateDirectory = "monad-folder";
        StateDirectoryMode = "0700";
        TimeoutStartSec = "10min";
        Type = "oneshot";
      };
      mounts = [
        "/var/lib/monad-folder"
        "/persist/monad"
      ];
    };
  };

  testSaysInEachNewTerminalWhatWaits = {
    expr = lib.hasInfix "/var/lib/monad-folder/notices.txt" programs.bash.interactiveShellInit;
    expected = true;
  };

  testLooksEachMinuteAndAfterASwitch = {
    expr = {
      path = { inherit (systemd.paths.monad-folder) pathConfig wantedBy; };
      timer = { inherit (systemd.timers.monad-folder) timerConfig wantedBy; };
    };
    expected = {
      path = {
        pathConfig.PathChanged = "/nix/var/nix/profiles";
        wantedBy = [ "paths.target" ];
      };
      timer = {
        timerConfig = {
          AccuracySec = "10s";
          OnActiveSec = "0";
          OnUnitInactiveSec = "1min";
        };
        wantedBy = [ "timers.target" ];
      };
    };
  };

  testCopiesTheFolderOnAKnownStickWhenItIsPluggedIn = {
    expr =
      let
        service = systemd.services."monad-folder-stick@";
        steps = service.serviceConfig;
      in
      {
        inherit (service)
          after
          bindsTo
          restartIfChanged
          startLimitIntervalSec
          ;
        config = steps // {
          ExecCondition = withoutStore steps.ExecCondition;
          ExecStart = withoutStore steps.ExecStart;
          ExecStartPost = map withoutStore steps.ExecStartPost;
          ExecStartPre = withoutStore steps.ExecStartPre;
          ExecStopPost = withoutStore steps.ExecStopPost;
        };
        home = service.environment.HOME;
        mounts = service.unitConfig.RequiresMountsFor;
        rule = lib.filter (lib.hasInfix "monad-folder") (
          lib.splitString "\n" services.udev.extraRules
        );
      };
    expected = {
      after = [ "dev-%i.device" ];
      bindsTo = [ "dev-%i.device" ];
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      config = removeAttrs confined [ "PrivateDevices" ] // {
        CacheDirectory = "monad-folder";
        CacheDirectoryMode = "0700";
        DeviceAllow = [ "/dev/%I rw" ];
        DevicePolicy = "closed";
        ExecCondition = "monad-folder-stick known /dev/%I";
        ExecStart = "-monad-folder-stick copies /run/media/monad-folder-stick-%i %n";
        ExecStartPost = [
          "-+systemd-umount /run/media/monad-folder-stick-%i"
          "-monad-folder-stick ends /dev/%I"
        ];
        ExecStartPre = "-+systemd-mount --quiet --collect --fsck=no --owner=alice --options=nosuid,nodev,noexec,umask=0077 /dev/%I /run/media/monad-folder-stick-%i";
        ExecStopPost = "-+systemd-umount /run/media/monad-folder-stick-%i";
        MemoryMax = "2G";
        OOMPolicy = "continue";
        ReadWritePaths = [
          "/persist/monad"
          "-/run/media/monad-folder-stick-%i"
        ];
        RemainAfterExit = true;
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_NETLINK"
          "AF_UNIX"
        ];
        RuntimeDirectory = "monad-folder-stick/%i";
        RuntimeDirectoryMode = "0700";
        Type = "oneshot";
        WorkingDirectory = "/persist/monad";
      };
      home = "/var/cache/monad-folder";
      mounts = [
        "/var/lib/monad-folder"
        "/persist/monad"
      ];
      rule = [
        ''ACTION=="add", SUBSYSTEM=="block", ENV{ID_BUS}=="usb", ENV{ID_FS_TYPE}=="vfat|exfat", TAG+="systemd", ENV{SYSTEMD_WANTS}+="monad-folder-stick@%k.service"''
      ];
    };
  };

  testHoldsTheKeyWhereNoProgramOfThePersonReadsIt = {
    expr =
      let
        service = systemd.services.monad-folder-key;
      in
      {
        config =
          service.serviceConfig
          // lib.genAttrs [ "ExecStart" "ExecStartPost" "ExecStartPre" ] (
            name: withoutStore service.serviceConfig.${name}
          );
        environment = service.environment.SSH_AUTH_SOCK;
        inherit (service)
          after
          requires
          restartIfChanged
          startLimitIntervalSec
          ;
        unitConfig = removeAttrs service.unitConfig [
          "After"
          "Description"
          "Requires"
          "StartLimitIntervalSec"
        ];
        socket = {
          inherit (systemd.sockets.monad-folder-key)
            socketConfig
            startLimitIntervalSec
            wantedBy
            ;
          unneeded = systemd.sockets.monad-folder-key.unitConfig.StopWhenUnneeded;
        };
      };
    expected = {
      after = [ "monad-folder-key.socket" ];
      requires = [ "monad-folder-key.socket" ];
      config = confined // {
        ExecStart = "ssh-agent -D";
        ExecStartPost = "-+ssh-add -q /persist/keys/folder_ed25519";
        ExecStartPre = "-+monad-folder-key /persist/keys/folder_ed25519";
        MemoryDenyWriteExecute = true;
        PrivateNetwork = true;
        RestrictAddressFamilies = "AF_UNIX";
        StandardOutput = "null";
        SuccessExitStatus = "2 SIGKILL";
      };
      environment = "/run/monad-folder-key/agent";
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      unitConfig = {
        RequiresMountsFor = [ "/persist/keys/folder_ed25519" ];
        StopWhenUnneeded = true;
      };
      socket = {
        socketConfig = {
          DirectoryMode = "0755";
          ListenStream = "/run/monad-folder-key/agent";
          RemoveOnStop = true;
          SocketMode = "0600";
          SocketUser = "alice";
          TriggerLimitIntervalSec = 0;
        };
        startLimitIntervalSec = 0;
        unneeded = true;
        wantedBy = [ ];
      };
    };
  };

  testMakesTheKeyThatTheOthersMeetWhereRootAloneWrites = {
    expr =
      let
        service = systemd.services.monad-folder-meets;
      in
      {
        inherit (service) restartIfChanged startLimitIntervalSec;
        config = service.serviceConfig // {
          ExecStart = withoutStore service.serviceConfig.ExecStart;
        };
        unit = lib.getAttrs [
          "ConditionPathExists"
          "RequiresMountsFor"
        ] service.unitConfig;
      };
    expected = {
      config = removeAttrs confined [ "User" ] // {
        ExecStart = "-monad-folder-meets /persist/keys/folder_wireguard";
        MemoryDenyWriteExecute = true;
        PrivateNetwork = true;
        ReadWritePaths = [ "/persist" ];
        RestrictAddressFamilies = "none";
        RuntimeDirectory = "monad-folder-meets";
        RuntimeDirectoryPreserve = true;
        Type = "oneshot";
      };
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      unit = {
        ConditionPathExists = "!/run/monad-folder-meets/key";
        RequiresMountsFor = [ "/persist/keys/folder_wireguard" ];
      };
    };
  };

  testAsksForTheFolderWhole = {
    expr = evaluate { settings.monad.nix.folder = lib.mkForce false; };
    expectedError.msg = "monad.folder keeps the history of monad.nix.repository, which holds no whole folder here";
  };

  testAsksForWhatSurvivesAReboot = {
    expr =
      let
        inherit ((machine (off "persistence")).config) assertions;
      in
      lib.any (
        { assertion, message }:
        !assertion
        && lib.hasPrefix "monad.folder loses its history and its key at each start" message
      ) assertions;
    expected = true;
  };

  testAsksForThePerson = {
    expr = evaluate (off "users");
    expectedError.msg = "monad.folder works as the person of monad.users";
  };
}

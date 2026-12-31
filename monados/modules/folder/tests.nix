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
  inherit ((machine { }).config) environment monad systemd;

  off = option: { settings.monad.${option}.enable = lib.mkForce false; };

  withoutStore =
    text:
    lib.concatStringsSep " " (
      map (
        word:
        let
          end = builtins.match "([+]?)/nix/store/[^/]+/bin/(.+)" word;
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
      folder = "/persist/monad";
      host = "example";
      kept = "/nix/var/nix/profiles/system";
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
        inherit (service) after requires;
        config = service.serviceConfig // {
          ExecStart = withoutStore service.serviceConfig.ExecStart;
        };
        mounts = service.unitConfig.RequiresMountsFor;
      };
    expected = {
      after = [ "monad-folder-key.service" ];
      requires = [ "monad-folder-key.service" ];
      config = confined // {
        CPUSchedulingPolicy = "idle";
        ExecStart = "monad-folder /etc/monad-folder.json look";
        IOSchedulingClass = "idle";
        MemoryMax = "2G";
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
        mounts = service.unitConfig.RequiresMountsFor;
        socket = { inherit (systemd.sockets.monad-folder-key) socketConfig wantedBy; };
      };
    expected = {
      config = confined // {
        ExecStart = "ssh-agent -D";
        ExecStartPost = "+ssh-add -q /persist/keys/folder_ed25519";
        ExecStartPre = "+monad-folder-key /persist/keys/folder_ed25519";
        MemoryDenyWriteExecute = true;
        PrivateNetwork = true;
        RestrictAddressFamilies = "AF_UNIX";
      };
      environment = "/run/monad-folder-key/agent";
      mounts = [ "/persist/keys/folder_ed25519" ];
      socket = {
        socketConfig = {
          ListenStream = "/run/monad-folder-key/agent";
          SocketMode = "0600";
          SocketUser = "alice";
        };
        wantedBy = [ "sockets.target" ];
      };
    };
  };

  testAsksForTheFolderWhole = {
    expr = evaluate { settings.monad.nix.folder = lib.mkForce false; };
    expectedError.msg = "monad.folder keeps the history of monad.nix.repository, which holds no whole folder here";
  };

  testAsksForThePerson = {
    expr = evaluate (off "users");
    expectedError.msg = "monad.folder works as the person of monad.users";
  };
}

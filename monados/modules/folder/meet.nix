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

  wire = import ./wire.nix;

  does =
    word:
    "-${
      lib.getExe' (pkgs.callPackage ./program {
        nix = config.nix.package;
      }) "monad-folder"
    } /etc/monad-folder.json ${word}";

  asked = "/run/monad-folder/meeting.json";

  finder = "monad-folder-call";

  key = "${dirOf cfg.key}/folder_wireguard";

  confined = {
    LockPersonality = true;
    MemoryDenyWriteExecute = true;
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
  };

  ofThePerson = confined // {
    CapabilityBoundingSet = [ "" ];
    MemoryMax = "1G";
    OOMPolicy = "continue";
    ReadWritePaths = [ (dirOf asked) ];
    StateDirectory = baseNameOf cfg.state;
    StateDirectoryMode = "0700";
    User = users.name;
  };

in
{
  config = lib.mkIf (cfg.enable && cfg.others) {
    assertions = [
      {
        assertion = config.networking.nftables.enable;
        message = "monad.folder opens its port to the machines of a link alone, by a rule of nftables: enable monad.network, or networking.nftables.";
      }
    ];

    networking.firewall = {
      extraInputRules = "ip6 saddr fe80::/10 udp dport ${toString wire.port} socket wildcard 1 accept";
      interfaces.${wire.interface}.allowedTCPPorts = [ wire.port ];
    };

    systemd = {
      paths = {
        monad-folder-news = {
          description = "Look at the folder once a visit brought something";
          wantedBy = [ "paths.target" ];
          pathConfig = {
            PathChanged = "${cfg.state}/history/refs/devices";
            Unit = "monad-folder.service";
          };
        };

        monad-folder-visit = {
          description = "Visit the other devices of the folder once a look asks for it";
          wantedBy = [ "paths.target" ];
          pathConfig.PathExists = asked;
        };
      };

      services = {
        monad-folder-call = {
          description = "Find the other devices of the folder on the networks of this one";
          restartIfChanged = false;
          startLimitIntervalSec = 0;
          unitConfig.ConditionPathExists = key;
          serviceConfig = confined // {
            AmbientCapabilities = [ "CAP_NET_ADMIN" ];
            CapabilityBoundingSet = [ "CAP_NET_ADMIN" ];
            ExecStart = does "call";
            LoadCredential = "key:${key}";
            RestrictAddressFamilies = [
              "AF_INET6"
              "AF_NETLINK"
              "AF_UNIX"
            ];
            RuntimeDirectory = finder;
            RuntimeDirectoryPreserve = true;
            TimeoutStartSec = "5min";
            Type = "oneshot";
            User = finder;
          };
        };

        "monad-folder-hear@" = {
          description = "Give the folder to another of its devices";
          requires = [ "monad-folder-key.service" ];
          after = [ "monad-folder-key.service" ];
          restartIfChanged = false;
          startLimitIntervalSec = 0;
          unitConfig.CollectMode = "inactive-or-failed";
          serviceConfig = ofThePerson // {
            ExecStart = does "hear";
            PrivateNetwork = true;
            RestrictAddressFamilies = [
              "AF_INET6"
              "AF_UNIX"
            ];
            RuntimeDirectory = "monad-folder-hear/%i";
            RuntimeDirectoryMode = "0700";
            RuntimeMaxSec = "1h";
            StandardError = "journal";
            StandardInput = "socket";
          };
        };

        monad-folder-visit = {
          description = "Take what the other devices of the folder give";
          wants = [
            "monad-folder-call.service"
            "monad-folder-hear.socket"
            "monad-folder-key.service"
          ];
          after = [
            "monad-folder-call.service"
            "monad-folder-hear.socket"
            "monad-folder-key.service"
          ];
          restartIfChanged = false;
          startLimitIntervalSec = 0;
          unitConfig.RequiresMountsFor = [
            cfg.state
            nix.repository
          ];
          serviceConfig = ofThePerson // {
            ExecStart = does "visit";
            IPAddressAllow = wire.network;
            IPAddressDeny = "any";
            LimitFSIZE = "256M";
            RestrictAddressFamilies = [
              "AF_INET6"
              "AF_NETLINK"
              "AF_UNIX"
            ];
            TimeoutStartSec = "10min";
            Type = "oneshot";
          };
        };
      };

      sockets.monad-folder-hear = {
        description = "The door for the other devices of the folder, in the tunnel alone";
        startLimitIntervalSec = 0;
        socketConfig = {
          Accept = true;
          BindIPv6Only = "ipv6-only";
          BindToDevice = wire.interface;
          ListenStream = "[::]:${toString wire.port}";
          MaxConnections = 8;
          TriggerLimitIntervalSec = 0;
        };
      };
    };

    users = {
      groups.${finder} = { };
      users.${finder} = {
        group = finder;
        isSystemUser = true;
      };
    };
  };
}

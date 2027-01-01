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
  cfg = config.monad.boot;

  inherit (cfg.server) partitions;

  inherit (import ./mirror-of-host.nix { inherit config lib pkgs; }) mirror told;

  mount = partition: "${utils.escapeSystemdPath partition}.mount";

  align =
    n: partition:
    lib.nameValuePair "monad-boot-align-${toString n}" {
      description = "Bring ${partition} in line with the last version written on this server";
      wantedBy = [ (mount partition) ];
      requires = [ (mount partition) ];
      after = map mount partitions;
      restartIfChanged = false;
      serviceConfig = {
        Type = "exec";
        ExecStart = "${lib.getExe mirror} --align ${partition}";
        CapabilityBoundingSet = [ "CAP_LINUX_IMMUTABLE" ];
        DeviceAllow = [
          "block-* r"
        ]
        ++
          lib.optional (lib.length partitions > 1)
            "${lib.removeSuffix "-part1" config.fileSystems.${partition}.device} rw";
        DevicePolicy = "closed";
        InaccessiblePaths = map (key: "${cfg.keys}/${key}") [
          "gnupg/private-keys-v1.d"
          "keys/KEK/KEK.key"
          "keys/PK/PK.key"
          "keys/db/db.key"
        ];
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
        ReadWritePaths = [
          "${cfg.keys}/gnupg"
          "/nix/var/nix/gcroots"
          partition
        ];
        RestrictAddressFamilies = [ "AF_UNIX" ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        RuntimeDirectory = told;
        RuntimeDirectoryPreserve = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
      };
    };
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    systemd.services = lib.listToAttrs (lib.imap0 align partitions);
  };
}

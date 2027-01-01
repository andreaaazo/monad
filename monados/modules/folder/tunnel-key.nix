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

  key = "${dirOf cfg.key}/folder_wireguard";

  make = pkgs.writeShellApplication {
    name = "monad-folder-meets";
    runtimeInputs = [
      pkgs.coreutils
      pkgs.wireguard-tools
    ];
    text = ''
      key=$1
      if [[ ! -e $key ]]; then
        folder=$(dirname -- "$key")
        umask 077
        mkdir --parents -- "$folder"
        wg genkey >"$key.new"
        sync -- "$key.new"
        mv --no-target-directory -- "$key.new" "$key"
        sync -- "$folder"
        umask 022
      fi
      wg pubkey <"$key" >"$RUNTIME_DIRECTORY/key.new"
      mv --no-target-directory -- "$RUNTIME_DIRECTORY/key.new" "$RUNTIME_DIRECTORY/key"
    '';
  };
in
{
  config = lib.mkIf cfg.enable {
    systemd.services = {
      monad-folder = {
        wants = [ "monad-folder-meets.service" ];
        after = [ "monad-folder-meets.service" ];
      };

      monad-folder-meets = {
        description = "Make the key by which the other devices of the folder meet this one";
        restartIfChanged = false;
        startLimitIntervalSec = 0;
        unitConfig = {
          ConditionPathExists = "!/run/monad-folder-meets/key";
          RequiresMountsFor = [ key ];
        };
        serviceConfig = {
          CapabilityBoundingSet = [ "" ];
          ExecStart = "-${lib.getExe make} ${key}";
          LockPersonality = true;
          MemoryDenyWriteExecute = true;
          NoNewPrivileges = true;
          PrivateDevices = true;
          PrivateNetwork = true;
          PrivateTmp = true;
          ProtectClock = true;
          ProtectControlGroups = true;
          ProtectHome = true;
          ProtectHostname = true;
          ProtectKernelLogs = true;
          ProtectKernelModules = true;
          ProtectKernelTunables = true;
          ProtectSystem = "strict";
          ReadWritePaths = [ config.monad.persistence.root ];
          RestrictAddressFamilies = "none";
          RestrictNamespaces = true;
          RestrictRealtime = true;
          RestrictSUIDSGID = true;
          RuntimeDirectory = "monad-folder-meets";
          RuntimeDirectoryPreserve = true;
          SystemCallArchitectures = "native";
          SystemCallFilter = [ "@system-service" ];
          Type = "oneshot";
        };
      };
    };
  };
}

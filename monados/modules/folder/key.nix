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

  run = "monad-folder-key";

  openssh = config.programs.ssh.package;

  make = pkgs.writeShellApplication {
    name = "monad-folder-key";
    runtimeInputs = [
      openssh
      pkgs.coreutils
      pkgs.findutils
    ];
    text = ''
      key=$1
      if [[ -e $key ]]; then
        exit 0
      fi
      umask 077
      folder=$(dirname -- "$key")
      mkdir --parents -- "$folder"
      find "$folder" -maxdepth 1 -name '.folder.*' -exec rm --recursive -- {} +
      draft=$(mktemp --directory -- "$folder/.folder.XXXXXXXXXX")
      ssh-keygen -q -t ed25519 -N "" -C "" -f "$draft/key"
      sync -- "$draft/key"
      mv --no-target-directory -- "$draft/key" "$key"
      rm --recursive -- "$draft"
      sync -- "$folder"
    '';
  };
in
{
  config = lib.mkIf cfg.enable {
    systemd.services.monad-folder-key = {
      description = "Hold the key that signs the changes of the owner's folder";
      environment.SSH_AUTH_SOCK = "/run/${run}/agent";
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      unitConfig = {
        RequiresMountsFor = [ cfg.key ];
        StopWhenUnneeded = true;
      };
      serviceConfig = {
        CapabilityBoundingSet = [ "" ];
        ExecStart = "${openssh}/bin/ssh-agent -a /run/${run}/agent";
        ExecStartPost = "-+${openssh}/bin/ssh-add -q ${cfg.key}";
        ExecStartPre = "-+${lib.getExe make} ${cfg.key}";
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
        RestrictAddressFamilies = "AF_UNIX";
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        RuntimeDirectory = run;
        RuntimeDirectoryMode = "0700";
        StandardOutput = "null";
        SuccessExitStatus = "2 SIGKILL";
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
        Type = "forking";
        User = config.monad.users.name;
      };
    };
  };
}

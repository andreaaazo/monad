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

  agent = "/run/monad-folder-key/agent";

  openssh = config.programs.ssh.package;

  make = pkgs.writeShellApplication {
    name = "monad-folder-key";
    runtimeInputs = [
      openssh
      pkgs.coreutils
    ];
    text = ''
      key=$1
      if [[ -e $key ]]; then
        exit 0
      fi
      umask 077
      folder=$(dirname -- "$key")
      mkdir --parents -- "$folder"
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
    systemd = {
      services.monad-folder-key = {
        description = "Hold the key that signs the changes of the owner's folder";
        unitConfig.RequiresMountsFor = [ cfg.key ];
        serviceConfig = {
          CapabilityBoundingSet = [ "" ];
          ExecStart = "${openssh}/bin/ssh-agent -D";
          ExecStartPost = "+${openssh}/bin/ssh-add -q ${cfg.key}";
          ExecStartPre = "+${lib.getExe make} ${cfg.key}";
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
          SystemCallArchitectures = "native";
          SystemCallFilter = [ "@system-service" ];
          User = config.monad.users.name;
        };
        environment.SSH_AUTH_SOCK = agent;
      };

      sockets.monad-folder-key = {
        description = "The agent that signs the changes of the owner's folder";
        wantedBy = [ "sockets.target" ];
        socketConfig = {
          ListenStream = agent;
          SocketMode = "0600";
          SocketUser = config.monad.users.name;
        };
      };
    };
  };
}

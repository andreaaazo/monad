# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

set:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  state = "${config.monad.disks.data.${set}}/trial";

  secret = config.monad.secrets.values.trial.path;
in
{
  monad.secrets.values.trial = {
    file = ../../secrets/vm-test + "/trial.sops.json";
    user = "trial";
  };

  networking.firewall.allowedTCPPorts = [ 8080 ];

  systemd = {
    services."trial@" = {
      after = [ "sops-install-secrets.service" ];
      unitConfig = {
        ConditionPathExists = secret;
        RequiresMountsFor = state;
      };
      serviceConfig = {
        ExecStartPre = "+${lib.getExe' pkgs.coreutils "install"} --directory --mode=0700 --owner=trial ${state}";
        StandardError = "journal";
        StandardInput = "socket";
        User = "trial";
      };
      script = ''
        echo visit >>${state}/visits
        echo "$(<${secret})"
        cat ${state}/visits
      '';
    };
    sockets.trial = {
      listenStreams = [ "8080" ];
      socketConfig.Accept = true;
      wantedBy = [ "sockets.target" ];
    };
  };

  users = {
    groups.trial = { };
    users.trial = {
      group = "trial";
      isSystemUser = true;
    };
  };
}

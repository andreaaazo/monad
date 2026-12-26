# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  lib,
  slices,
  ...
}:
let
  servers = import ../../disks/vm-test/server-nodes.nix { inherit lib slices; };
in
{
  imports = [ ./server.nix ];

  name = lib.mkForce "update-running";
  globalTimeout = lib.mkForce (25 * 60);

  nodes.monados = { pkgs, ... }: {
    monad = {
      boot.server.minutes = 1;
      journal.enable = true;
    };

    specialisation.third.configuration = {
      boot.loader.grub.enable = false;
      monad.boot.enable = lib.mkForce false;
      systemd.services = {
        broken.enable = lib.mkForce false;
        slow = {
          wantedBy = [ "multi-user.target" ];
          preStop = "sleep 20; touch /persist/stopped";
          serviceConfig = {
            RemainAfterExit = true;
            Type = "oneshot";
          };
          script = "sleep 5";
        };
      };
    };

    systemd.services.broken = {
      wantedBy = [ "multi-user.target" ];
      serviceConfig.ExecStart = lib.getExe' pkgs.coreutils "false";
      unitConfig.ConditionPathExists = "/persist/fault";
    };

    virtualisation.writableStoreUseTmpfs = false;
  };

  testScript = lib.mkForce (
    { nodes, ... }: ''
      ${import ./server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        inherit (servers) stick;
      }}
      running(installer, monados, server)
    ''
  );
}

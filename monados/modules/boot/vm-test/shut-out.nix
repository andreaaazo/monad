# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choose,
  config,
  hostPkgs,
  lib,
  slices,
  ...
}:
let
  servers = import ../../disks/vm-test/server-nodes.nix { inherit lib slices; };

  faults = import ./faults.nix {
    inherit lib;
    pkgs = hostPkgs;
  };
in
{
  imports = [ ./parts.nix ];

  name = lib.mkOverride 40 "update-shut-out";
  passthru.pieces = lib.mkForce {
    update-restarted = "restarted(installer, monados, client, server)";
    update-shut-out = "shut_out(installer, monados, client, server)";
  };
  globalTimeout = lib.mkForce (25 * 60);

  nodes.monados = { options, pkgs, ... }: {
    monad = {
      boot.server.minutes = 1;
      journal.enable = true;
    };

    specialisation = lib.mkForce (
      faults.shutOut
      // {
        second.configuration.monad.boot.server.menu = lib.mkForce 3;
        panics.configuration.boot = {
          kernelParams = lib.mkForce (faults.ownWords options);
          initrd.systemd.services.panics = {
            before = [ "initrd-nixos-activation.service" ];
            requiredBy = [ "initrd-nixos-activation.service" ];
            script = "echo c >/proc/sysrq-trigger";
            serviceConfig.Type = "oneshot";
          };
        };
        stuck.configuration.boot.initrd.systemd.services.stuck = {
          before = [ "initrd-nixos-activation.service" ];
          requiredBy = [ "initrd-nixos-activation.service" ];
          script = "exit 1";
          serviceConfig.Type = "oneshot";
        };
      }
    );

    systemd.services.earlier = {
      wantedBy = [ "multi-user.target" ];
      unitConfig.ConditionPathExists = "/persist/earlier";
      serviceConfig = {
        ExecStart = lib.getExe' pkgs.coreutils "false";
        Type = "oneshot";
      };
    };

    virtualisation.interfaces.cable.vlan = 1;
  };

  testScript = lib.mkOverride 40 (
    { nodes, ... }: ''
      ${builtins.readFile ./shut-out.py}
      ${import ./server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        inherit (servers) stick;
      }}
      ${choose config}
    ''
  );
}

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
in
{
  imports = [ ./server.nix ];

  name = lib.mkForce "update-running";
  passthru.pieces = lib.mkForce {
    update-hung = "hung(installer, monados, server)";
    update-running = "running(installer, monados, server)";
  };
  globalTimeout = lib.mkForce (25 * 60);

  nodes.monados = { pkgs, ... }: {
    monad = {
      boot.server.minutes = 1;
      journal.enable = true;
    };

    specialisation = {
      fewer.configuration.monad.disks.server = {
        disks = lib.mkForce [
          {
            device = "/dev/disk/by-id/virtio-a";
            type = "nvme";
            set = "fast";
          }
        ];
        fastStack = lib.mkForce "md";
      };
      larger.configuration.boot.initrd.systemd.contents."/larger".source =
        pkgs.runCommand "larger" { nativeBuildInputs = [ pkgs.openssl ]; }
          ''
            head --bytes=8M /dev/zero | openssl enc -aes-256-ctr -pass pass:larger -nosalt -pbkdf2 >"$out"
          '';
      third.configuration = {
        boot.loader.grub.enable = false;
        monad = {
          boot.enable = lib.mkForce false;
          disks.startProgram = "/run/booted-system/sw/bin/monad-boot";
        };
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
      ${builtins.readFile ./running.py}
      ${import ./server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        inherit (servers) stick;
      }}
      ${choose config}
    ''
  );
}

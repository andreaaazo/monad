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

  reached = import ./reached.nix { inherit lib; };

  size = 6144;
in
{
  name = "update-cloud";

  globalTimeout = 30 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = { pkgs, ... }: {
      imports = [ (servers.installer { virtual = size; }) ];

      environment.systemPackages = [
        pkgs.gnupg
        pkgs.mkpasswd
        pkgs.python3Packages.virt-firmware
        pkgs.sbctl
      ];

      virtualisation = {
        cores = 4;
        useEFIBoot = true;
      };
    };

    monados = { config, pkgs, ... }: {
      imports = [
        (servers.cloud size)
        reached.server
      ];

      boot.kernelParams = [ "no-kvmclock" ];

      monad = {
        boot = {
          enable = true;
          server = {
            menu = 1;
            minutes = 1;
            partitions = config.monad.disks.startPartitions;
            wayBack = "switch";
          };
        };
        journal.enable = true;
      };

      specialisation = {
        cable.configuration.systemd.services.cable = {
          wantedBy = [ "multi-user.target" ];
          serviceConfig = {
            ExecStart = "${lib.getExe' pkgs.iproute2 "ip"} link set cable down";
            ExecStop = "${lib.getExe' pkgs.iproute2 "ip"} link set cable up";
            RemainAfterExit = true;
            Type = "oneshot";
          };
        };
        hangs.configuration.systemd.services.hangs = {
          wantedBy = [ "multi-user.target" ];
          serviceConfig = {
            ExecStart = "${lib.getExe' pkgs.coreutils "sleep"} infinity";
            TimeoutStartSec = "infinity";
            Type = "oneshot";
          };
        };
        second.configuration.boot.initrd.kernelModules = [ "loop" ];
      };

      virtualisation = {
        bootPartition = null;
        cores = 2;
        efi.keepVariables = false;
        fileSystems."/nix" = {
          inherit (config.virtualisation.fileSystems."/") device fsType;
          neededForBoot = true;
          options = [ "subvol=@nix" ];
        };
        installBootLoader = false;
        interfaces.cable.vlan = 1;
        memorySize = 2048;
        mountHostNixStore = true;
        useBootLoader = true;
        useEFIBoot = true;
        writableStoreUseTmpfs = false;
      };
    };

    client.imports = [ reached.client ];
  };

  testScript = { nodes, ... }: ''
    ${import ./server-script.nix {
      inherit hostPkgs lib;
      inherit (nodes) monados;
      inherit (servers) stick;
    }}
    cloud(installer, monados, client, server)
  '';
}

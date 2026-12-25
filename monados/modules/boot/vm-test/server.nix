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

  sizes = lib.genAttrs [ "a" "b" ] (_: 6144);

  machine.virtualisation = {
    cores = 4;
    qemu.options = map (size: "-set device.b.${size}_block_size=4096") [
      "logical"
      "physical"
    ];
    useEFIBoot = true;
  };
in
{
  name = "boot-server";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = { pkgs, ... }: {
      imports = [
        (servers.installer sizes)
        machine
      ];

      environment.systemPackages = [
        pkgs.gnupg
        pkgs.python3Packages.virt-firmware
        pkgs.sbctl
      ];
    };

    monados = { config, ... }: {
      imports = [
        (servers.server sizes {
          disks = map (serial: {
            device = "/dev/disk/by-id/virtio-${serial}";
            type = "nvme";
            set = "fast";
          }) (lib.attrNames sizes);
          systemSize = 512;
          partner = null;
          partnerSize = null;
          fastStack = "btrfs";
          alone = false;
        })
        machine
        {
          virtualisation.fileSystems."/nix" = {
            inherit (config.virtualisation.fileSystems."/") device fsType;
            neededForBoot = true;
            options = [ "subvol=@nix" ];
          };
        }
      ];

      monad.boot = {
        enable = true;
        server = {
          menu = 1;
          partitions = config.monad.disks.startPartitions;
        };
      };

      specialisation.second.configuration = {
        boot.initrd.kernelModules = [ "loop" ];
        monad.boot.server.menu = lib.mkForce 3;
      };

      virtualisation = {
        bootPartition = null;
        efi.keepVariables = false;
        fileSystems = lib.mapAttrs' (
          _: disk:
          let
            inherit (disk.content.partitions) esp;
          in
          lib.nameValuePair esp.content.mountpoint {
            inherit (esp) device;
            fsType = "vfat";
            options = esp.content.mountOptions ++ [ "x-systemd.device-timeout=10s" ];
          }
        ) config.disko.devices.disk;
        installBootLoader = false;
        mountHostNixStore = true;
        useBootLoader = true;
      };
    };
  };

  testScript =
    { nodes, ... }:
    let
      inherit (nodes) monados;
    in
    ''
      ${builtins.readFile ./steps.py}
      servers(
          installer,
          monados,
          Server(
              target="${monados.monad.boot.keys}",
              template="${monados.virtualisation.efi.variables}",
              script="${monados.system.build.diskoScript}",
              stick="${servers.stick}",
              partitions=("${lib.concatStringsSep "\", \"" monados.monad.boot.server.partitions}"),
              editenv="${hostPkgs.grub2_efi}/bin/grub-editenv",
              efibootmgr="${hostPkgs.efibootmgr}/bin/efibootmgr",
              nh="${lib.getExe monados.programs.nh.package}",
              closure="${
                hostPkgs.closureInfo { rootPaths = monados.system.build.toplevel; }
              }",
              first="${monados.system.build.toplevel}",
              second="${monados.specialisation.second.configuration.system.build.toplevel}",
              wait=${toString monados.specialisation.second.configuration.monad.boot.server.menu},
          ),
      )
    '';
}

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

  sizes = lib.genAttrs [ "a" "b" ] (_: 6144);

  another = import ./another.nix { pkgs = hostPkgs; };

  besideAnother = "-drive if=none,id=another,format=raw,snapshot=on,file=${another} -device virtio-blk-pci,drive=another";

  beside = ''create_machine("QEMU_OPTS='${besideAnother}' ${lib.getExe config.nodes.monados.system.build.vm}", name="beside")'';

  byBios = lib.getExe config.nodes.monados.specialisation.bios.configuration.system.build.vm;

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
  passthru.pieces = {
    boot-each-disk = ''alone(installer, monados, server, create_machine, "${byBios}")'';
    boot-halves = "halves(installer, monados, ${beside}, server)";
    boot-server = "servers(installer, monados, server)";
  };

  globalTimeout = 25 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../tests/typed.py
      ./steps.py
    ])
  ];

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
          fastStack = "btrfs";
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
          choice = config.monad.disks.startChoice;
          disksProgram = config.monad.disks.program;
          menu = 1;
          partitions = config.monad.disks.startPartitions;
        };
      };

      monad.disks = {
        inherit (config.monad.boot) startNotes;
        startProgram = lib.mkOverride 900 config.monad.boot.program;
      };

      boot.kernelParams = [ "no-kvmclock" ];

      specialisation = {
        bios.configuration.virtualisation.useEFIBoot = lib.mkForce false;
        second.configuration = {
          boot.initrd.kernelModules = [ "loop" ];
          monad.boot.server.menu = lib.mkForce 3;
        };
      };

      virtualisation = {
        bootPartition = null;
        efi.keepVariables = false;
        installBootLoader = false;
        mountHostNixStore = true;
        useBootLoader = true;
      };
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./server.py}
    ${import ./server-script.nix {
      inherit hostPkgs lib;
      inherit (nodes) monados;
      inherit (servers) stick;
    }}
    ${choose config}
  '';
}

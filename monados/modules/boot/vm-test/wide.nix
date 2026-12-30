# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  lib,
  module,
  ...
}:
let
  servers = import ../../disks/vm-test/server-nodes.nix {
    inherit lib;
    slices = module;
  };

  reached = import ./reached.nix { inherit lib; };

  secrets = ../../secrets/vm-test;

  nvme = name: {
    device = "/dev/disk/by-id/nvme-QEMU_NVMe_Ctrl_${name}_1";
    set = "fast";
    type = "nvme";
  };

  ssd = name: {
    device = "/dev/disk/by-id/ata-QEMU_HARDDISK_${name}";
    set = "large";
    type = "ssd";
  };

  sas = name: {
    device = "/dev/disk/by-id/scsi-0QEMU_QEMU_HARDDISK_${name}";
    set = "large";
    type = "hdd";
  };

  disks = {
    a = nvme "a";
    b = nvme "b";
    c = ssd "c";
    d = ssd "d";
    e = sas "e";
    f = sas "f";
    g = sas "g";
    h = sas "h";
  };

  sizes = lib.mapAttrs (_: _: 6144) disks;

  drives = lib.imap0 (
    index: name:
    "-drive if=none,id=${name},file=empty${toString index}.qcow2,discard=unmap"
  ) (lib.attrNames sizes ++ [ "stick" ]);

  cards = [
    "-machine q35"
    "-device nvme,drive=a,serial=a"
    "-device nvme,drive=b,serial=b,logical_block_size=4096,physical_block_size=4096"
    "-device ide-hd,bus=ide.0,drive=c,serial=c,rotation_rate=1"
    "-device ide-hd,bus=ide.1,drive=d,serial=d,rotation_rate=1"
    "-device megasas-gen2,id=sas"
  ]
  ++
    map (name: "-device scsi-hd,bus=sas.0,drive=${name},serial=${name},dpofua=off")
      [
        "e"
        "f"
        "g"
        "h"
      ];

  opensSlowly = { pkgs, ... }: {
    systemd = {
      services = lib.listToAttrs (
        lib.imap0 (
          index: disk:
          lib.nameValuePair "unlock-${disk.set}-${toString index}" {
            serviceConfig.ExecStartPre = pkgs.writeShellScript "open-slowly" ''
              if [[ -e /persist/slow ]]; then
                ${lib.getExe' pkgs.util-linux "flock"} /run/open-slowly \
                  ${lib.getExe' pkgs.coreutils "sleep"} "$(</persist/slow)"
              fi
            '';
          }
        ) (lib.attrValues disks)
      );
      settings.Manager.DefaultDeviceTimeoutSec = lib.mkForce 90;
    };
  };

  card = driver: { driver_modules = [ driver ]; };

  report = {
    version = 1;
    system = "x86_64-linux";
    virtualisation = "none";
    hardware = {
      cpu = lib.genList (_: {
        features = [ "aes" ];
        vendor_name = "GenuineIntel";
      }) 4;
      memory = [
        {
          resources = [
            {
              range = 2147483648;
              type = "phys_mem";
            }
          ];
        }
      ];
      network_controller = map card [
        "e1000e"
        "virtio_net"
      ];
      storage_controller = map card [
        "ahci"
        "megaraid_sas"
        "nvme"
      ];
    };
  };
in
{
  name = "server-wide";

  globalTimeout = 30 * 60;

  node.pkgsReadOnly = false;

  qemu.forceAccel = true;

  nodes = {
    installer = { pkgs, ... }: {
      imports = [ (servers.installer sizes) ];

      environment.systemPackages = [
        pkgs.gnupg
        pkgs.mkpasswd
        pkgs.python3Packages.virt-firmware
        pkgs.sbctl
      ];

      virtualisation = {
        cores = 4;
        diskImage = null;
        fileSystems."/" = {
          device = "tmpfs";
          fsType = "tmpfs";
        };
        memorySize = 4096;
        qemu = {
          drives = lib.mkForce [ ];
          options =
            drives ++ cards ++ [ "-device virtio-blk-pci,drive=stick,serial=stick" ];
        };
        useDefaultFilesystems = false;
        useEFIBoot = true;
      };
    };

    monados = { config, pkgs, ... }: {
      imports = [ (servers.whole sizes) ];

      disabledModules = [
        ../../../core/true-keys.nix
        ../../../core/vm.nix
      ];

      boot = {
        blacklistedKernelModules = [ "megaraid_sas" ];
        initrd.systemd = {
          extraBin.grep = lib.getExe pkgs.gnugrep;
          services.late-card = {
            wantedBy = [ "initrd.target" ];
            unitConfig.DefaultDependencies = false;
            serviceConfig.Type = "oneshot";
            script = ''
              grep --max-count=1 'waiting up to 90 seconds for' /dev/kmsg
              modprobe megaraid_sas
            '';
          };
        };
        kernelParams = [ "no-kvmclock" ];
      };

      hardware.facter.report = lib.mkForce report;

      monad = {
        host = {
          name = "wide";
          facter = builtins.toFile "facter.json" (builtins.toJSON report);
          recipient = secrets + "/key.pub";
          role.server = {
            disks = {
              alone = false;
              disks = lib.attrValues disks;
              fastStack = "btrfs";
              partner = null;
              partnerSize = null;
              inherit (servers) stick;
              systemSize = 512;
            };
            repository = "alice/homelab";
            user = "alice";
          };
          stateVersion = lib.trivial.release;
          timeZone = "UTC";
        };
        people.alice = import ../../../tests/person.nix // {
          sshKeys = reached.keys pkgs;
        };
      };

      specialisation.second.configuration =
        { config, ... }:
        let
          state = "${config.monad.disks.data.large}/trial";

          secret = config.monad.secrets.values.trial.path;
        in
        {
          imports = [ opensSlowly ];

          monad.secrets.values.trial = {
            file = secrets + "/trial.sops.json";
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
        };

      virtualisation = {
        bootPartition = null;
        cores = 4;
        efi.keepVariables = false;
        emptyDiskImages = lib.mkForce [ ];
        fileSystems."/nix" = {
          inherit (config.virtualisation.fileSystems."/") device fsType;
          neededForBoot = true;
          options = [ "subvol=@nix" ];
        };
        installBootLoader = false;
        memorySize = 2048;
        mountHostNixStore = true;
        qemu = {
          networkingOptions = lib.mkForce [
            "-device virtio-net-pci,netdev=first"
            ''-netdev vde,id=first,sock="$QEMU_VDE_SOCKET_1"''
            "-device e1000e,netdev=second"
            ''-netdev vde,id=second,sock="$QEMU_VDE_SOCKET_2"''
          ];
          options =
            drives
            ++ cards
            ++ [
              "-vga none"
              "-device qemu-xhci"
              "-device usb-storage,drive=stick"
            ];
        };
        useBootLoader = true;
        useEFIBoot = true;
        writableStoreUseTmpfs = false;
      };
    };

    client = {
      imports = [ reached.client ];

      systemd.network.networks."10-second" = {
        address = [ "198.51.100.1/24" ];
        matchConfig.Name = "eth2";
        networkConfig.DHCPServer = true;
      };

      virtualisation.vlans = lib.mkForce [
        1
        2
      ];
    };
  };

  testScript = { nodes, ... }: ''
    ${import ./server-script.nix {
      inherit hostPkgs lib;
      inherit (nodes) monados;
      inherit (servers) stick;
    }}
    wide(installer, monados, client, server, "${secrets}/key.txt")
  '';
}

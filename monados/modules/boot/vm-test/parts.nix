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

  keys = pkgs: import (pkgs.path + "/nixos/tests/ssh-keys.nix") pkgs;

  renamed = lib.concatMapStrings (disk: ''
    ENV{ID_SERIAL}=="*QEMU*_${disk}|*QEMU*_${disk}_1", ENV{DEVTYPE}=="disk", SYMLINK+="disk/by-id/virtio-${disk}"
    ENV{ID_SERIAL}=="*QEMU*_${disk}|*QEMU*_${disk}_1", ENV{DEVTYPE}=="partition", SYMLINK+="disk/by-id/virtio-${disk}-part%n"
  '') (lib.stringToCharacters "ab");
in
{
  imports = [ ./server.nix ];

  name = lib.mkForce "boot-parts";

  nodes = {
    installer = { pkgs, ... }: { environment.systemPackages = [ pkgs.mkpasswd ]; };

    monados = { pkgs, ... }: {
      boot.initrd.services.udev.rules = renamed;

      monad = {
        network = {
          enable = true;
          clients = "wired";
          wifi = "saving";
        };
        ssh = {
          enable = true;
          keys.trial = lib.removeSuffix " snakeoil" (keys pkgs).snakeOilEd25519PublicKey;
        };
        users = {
          enable = true;
          name = "alice";
        };
      };

      networking = {
        interfaces = lib.mkForce { };
        useNetworkd = true;
        wireless.iwd.enable = lib.mkForce false;
      };

      services = {
        chrony.enable = lib.mkForce false;
        udev.extraRules = renamed;
      };

      specialisation.second.configuration = {
        monad.boot.server.menu = lib.mkOverride 40 10;
        systemd.services.broken = {
          wantedBy = [ "multi-user.target" ];
          serviceConfig.ExecStart = lib.getExe' pkgs.coreutils "false";
        };
        virtualisation.fileSystems."/gone" = {
          device = "/dev/disk/by-id/gone";
          fsType = "ext4";
          options = [ "x-systemd.device-timeout=1s" ];
        };
      };

      virtualisation.writableStoreUseTmpfs = false;
    };

    changed.virtualisation = {
      bootPartition = null;
      cores = 2;
      diskImage = null;
      efi.keepVariables = false;
      fileSystems."/" = {
        device = "tmpfs";
        fsType = "tmpfs";
      };
      graphics = false;
      installBootLoader = false;
      memorySize = 3072;
      mountHostNixStore = true;
      qemu = {
        networkingOptions = lib.mkForce [
          "-device e1000e,netdev=cable"
          ''-netdev vde,id=cable,sock="$QEMU_VDE_SOCKET_1"''
        ];
        options = [
          "-machine q35"
          "-cpu kvm64"
          "-vga none"
          "-drive file=empty0.qcow2,if=none,id=a"
          "-device pvscsi,id=card"
          "-device scsi-hd,bus=card.0,drive=a,serial=a"
          "-drive file=empty1.qcow2,if=none,id=b"
          "-device nvme,drive=b,serial=b,logical_block_size=4096,physical_block_size=4096"
          "-device qemu-xhci"
          "-drive file=empty2.qcow2,if=none,id=stick"
          "-device usb-storage,drive=stick"
        ];
      };
      useBootLoader = true;
      useDefaultFilesystems = false;
      useEFIBoot = true;
      vlans = [ ];
    };

    client = { pkgs, ... }: {
      environment.etc.key = {
        mode = "0400";
        source = (keys pkgs).snakeOilEd25519PrivateKey;
      };
      networking = {
        firewall.enable = false;
        useNetworkd = true;
      };
      systemd.network.networks."10-cable" = {
        address = [ "192.0.2.1/24" ];
        matchConfig.Name = "eth1";
        networkConfig.DHCPServer = true;
      };
      virtualisation = {
        graphics = false;
        restrictNetwork = true;
        vlans = [ 1 ];
      };
    };
  };

  testScript = lib.mkForce (
    { nodes, ... }: ''
      ${import ./server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        inherit (servers) stick;
      }}
      parts(installer, monados, changed, client, server)
    ''
  );
}

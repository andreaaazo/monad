# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choose,
  config,
  lib,
  slices,
  ...
}:
let
  passphrase = "/tmp/passphrase";
  written = lib.mkForce passphrase;

  disk = serial: size: {
    inherit size;
    driveConfig.deviceExtraOpts.serial = serial;
  };

  wait = lib.mkOverride 10 "20s";

  labels = ''
    ENV{ID_SERIAL}=="old", OPTIONS+="link_priority=100"
  '';

  machine = {
    virtualisation = {
      emptyDiskImages = [
        (disk "main" 8192)
        (disk "bulk" 512)
        (disk "old" 256)
      ];
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };
in
{
  name = "disks";
  passthru.pieces = {
    disks = "main(installer, monados, script, passphrase)";
    disks-cleared = "cleared(installer, script, passphrase)";
  };

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = (import ./server-nodes.nix { inherit lib slices; }).steps;

  nodes = {
    installer = { pkgs, ... }: {
      imports = [ machine ];

      boot.supportedFilesystems = [ "btrfs" ];

      environment.systemPackages = [
        pkgs.bcache-tools
        pkgs.cryptsetup
        pkgs.mdadm
      ];
    };

    monados =
      { config, ... }:
      let
        inherit (config.disko.devices.disk.main.content.partitions) ESP;
        system = config.disko.devices.disk.main.content.partitions.system.content;
        bulk = config.disko.devices.disk.bulk.content.partitions.bulk.content;

        mount = luks: name: {
          ${luks.content.subvolumes.${name}.mountpoint} = {
            device = "/dev/mapper/${luks.name}";
            fsType = luks.content.type;
            neededForBoot = lib.elem name [
              "@root"
              "@persist"
            ];
            options = luks.content.subvolumes.${name}.mountOptions ++ [ "subvol=${name}" ];
          };
        };
      in
      {
        imports = [
          machine
          slices
          ../../../tests/without-a-role.nix
        ];

        boot = {
          initrd = {
            services.udev.rules = labels;
            systemd = {
              services.panic-on-fail.enable = false;
              settings.Manager.DefaultDeviceTimeoutSec = wait;
            };
          };
          kernelParams = [ "plymouth.ignore-serial-consoles" ];
          plymouth.enable = true;
        };

        disko.devices.disk = {
          main.content.partitions.system.content = {
            enrollRecovery = lib.mkForce false;
            extraFormatArgs = [
              "--cipher"
              "xchacha12,aes-adiantum-plain64"
            ];
            passwordFile = written;
          };
          bulk.content.partitions.bulk.content = {
            enrollRecovery = lib.mkForce false;
            passwordFile = written;
          };
        };

        hardware.facter.report = {
          version = 1;
          system = "x86_64-linux";
          hardware = {
            cpu = [ { features = [ "aes" ]; } ];
            memory = [ ];
          };
        };

        monad = {
          disks = {
            enable = true;
            battery = false;
            bulk = {
              device = "/dev/disk/by-id/virtio-bulk";
              holds = [ "data" ];
              type = "hdd";
            };
            hibernation = false;
            main = {
              device = "/dev/disk/by-id/virtio-main";
              holds = [ "gaming" ];
              type = "ssd";
            };
          };
          persistence.enable = true;
          users = {
            enable = true;
            name = "alice";
          };
        };

        services.udev.extraRules = labels;
        systemd.settings.Manager.DefaultDeviceTimeoutSec = wait;

        virtualisation = {
          diskImage = null;
          fileSystems =
            mount system "@root"
            // mount system "@persist"
            // mount system "@gaming"
            // mount bulk "@data"
            // {
              "/boot" = {
                inherit (ESP) device;
                fsType = ESP.content.format;
              };
            };
          useDefaultFilesystems = false;
        };
      };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./machines.py}
    ${builtins.readFile ./cleared.py}
    script = "${nodes.monados.system.build.diskoScript}"
    passphrase = "${passphrase}"
    ${choose config}
  '';
}

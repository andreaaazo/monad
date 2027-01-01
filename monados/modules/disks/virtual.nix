# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.disks;

  inherit (import ./report.nix { inherit config lib; }) aes;

  inherit
    (import ./shared.nix {
      inherit lib aes;
      reader = config.monad.disks.readable;
    })
    esp
    luks
    readable
    recovery
    root
    subvolumes
    ;

  persist = config.monad.persistence.root;

  disk.type = "virtual";

  encrypted = luks {
    name = "system";
    inherit disk;
    battery = false;
    content = root // {
      subvolumes = subvolumes disk (
        import ./system.nix {
          inherit persist;
          inherit (config.monad.nix) repository;
        }
        // {
          "@fast" = {
            mountpoint = cfg.data.fast;
            hardened = true;
            noexec = false;
          };
        }
      );
    };
  };

  alone =
    lib.throwIf
      (options.monad.disks.main.isDefined || options.monad.disks.server.isDefined)
      "monad.disks.virtual is a layout alone: set neither main nor server beside it."
      true;
in
{
  config = lib.mkIf (cfg.enable && options.monad.disks.virtual.isDefined) {
    boot = {
      initrd = {
        availableKernelModules = [
          "virtio_blk"
          "virtio_pci"
          "virtio_scsi"
        ];
        systemd = {
          repart = {
            enable = true;
            inherit (config.boot.initrd.luks.devices.system) device;
            discard = false;
            extraArgs = [ "--grain-size=1M" ];
          };
          services.systemd-repart.before = [ "systemd-cryptsetup@system.service" ];
        };
      };
      kernelParams = [ "gpt" ];
    };

    disko.devices.disk = lib.mkIf alone {
      main = {
        type = "disk";
        device = cfg.virtual;
        preCreateHook = readable cfg.virtual + ''
          grep -Eqxz '[cbdefghijklnrtuv]{64}' ${recovery}
        '';
        content = {
          type = "gpt";
          partitions = {
            start = {
              label = "monad-part1";
              priority = 1;
              size = "1G";
              type = "EF00";
              content = esp (lib.head cfg.startPartitions) [ ];
            };
            bios = {
              alignment = 1;
              end = "2047";
              label = "monad-part3";
              priority = 3;
              start = "34";
              type = "EF02";
            };
            system = {
              label = "monad-part2";
              priority = 2;
              size = "100%";
              type = "8309";
              content = encrypted // {
                enrollRecovery = false;
                passwordFile = recovery;
                settings = encrypted.settings // {
                  crypttabExtraOpts = [ "tries=0" ];
                };
              };
            };
          };
        };
      };
    };

    fileSystems."/".autoResize = true;

    systemd.repart.partitions."10-system".Type =
      "ca7d7ccb-63ed-4c53-861c-1742536059cc";
  };
}

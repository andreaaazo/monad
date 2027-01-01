# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  ruler,
  slices,
  ...
}:
let
  measured = { config, pkgs, ... }: {
    boot.kernel.sysctl."vm.panic_on_oom" = 0;

    environment = {
      etc."benchmark.json".text = builtins.toJSON {
        settings = {
          zramSwap = { inherit (config.zramSwap) algorithm enable memoryPercent; };
          inherit (config.boot) zswap;
        };
        versions = {
          NixOS = lib.version;
          Linux = config.boot.kernelPackages.kernel.version;
          fio = pkgs.fio.version;
        }
        // ruler ./machines.nix;
      };
      systemPackages = [ pkgs.fio ];
    };

    virtualisation = {
      cores = 2;
      graphics = false;
      memorySize = 2048;
      vlans = [ ];
    };
  };

  swapDisk = {
    swapDevices = lib.mkOverride 5 [
      {
        device = "/dev/disk/by-id/virtio-swap";
        options = [ "x-systemd.makefs" ];
      }
    ];

    virtualisation.emptyDiskImages = [
      {
        size = 8192;
        driveConfig = {
          driveExtraOpts = {
            cache = "unsafe";
            discard = "unmap";
            "throttling.bps-total" = toString (550 * 1048576);
            "throttling.iops-total" = toString 90000;
          };
          deviceExtraOpts.serial = "swap";
        };
      }
    ];
  };

  monados = {
    imports = [ slices ];

    monad.memory.enable = true;
  };
in
{
  name = "memory";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  nodes = {
    disk_before.imports = [
      measured
      swapDisk
    ];

    disk_after.imports = [
      measured
      swapDisk
      monados
    ];

    ram_before.imports = [ measured ];

    ram_after.imports = [
      measured
      monados
    ];
  };

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [disk_before, disk_after, ram_before, ram_after])
  '';
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  lib,
  ruler,
  slices,
  ...
}:
let
  passphrase = "/tmp/passphrase";
  written = lib.mkForce passphrase;

  devices = {
    nvme = "/dev/disk/by-id/nvme-benchmark";
    ssd = "/dev/disk/by-id/virtio-ssd";
    hdd = "/dev/disk/by-id/virtio-hdd";
  };

  machine = modules: (hostPkgs.nixos { imports = [ slices ] ++ modules; }).config;

  settings =
    disk:
    let
      contents = map (partition: partition.content) (
        lib.attrValues disk.content.partitions
      );
      luks = lib.head (lib.filter (content: content.type == "luks") contents);
      btrfs = luks.content;
      properties = lib.filter (lib.hasInfix "$MNTPOINT/") (
        lib.splitString "\n" btrfs.postCreateHook
      );
    in
    {
      luks = { inherit (luks) extraFormatArgs extraOpenArgs settings; };
      btrfs = {
        inherit (btrfs) extraArgs;
        mountOptions = lib.mapAttrs (
          _: subvolume: subvolume.mountOptions
        ) btrfs.subvolumes;
        properties = map (
          line: lib.trim (lib.last (lib.splitString "/bin/" line))
        ) properties;
      };
    };

  unattended = disk: partition: {
    disko.devices.disk.${disk}.content.partitions.${partition}.content = {
      enrollRecovery = lib.mkForce false;
      passwordFile = written;
    };
  };

  monados =
    {
      aes ? true,
      battery ? false,
      main,
      bulk ? null,
    }:
    let
      disk = type: holds: {
        device = devices.${type};
        inherit type holds;
      };
      layout = machine (
        [
          (unattended "main" "system")
          {
            hardware.facter.report = {
              version = 1;
              system = "x86_64-linux";
              hardware = {
                cpu = [ { features = lib.optional aes "aes"; } ];
                memory = [ ];
              };
            };

            monad = {
              persistence.enable = true;

              disks = {
                enable = true;
                hibernation = false;
                inherit battery;
                main = disk main [
                  "gaming"
                  "vms"
                ];
                bulk = if bulk == null then null else disk bulk [ "gaming" ];
              };
            };
          }
        ]
        ++ lib.optional (bulk != null) (unattended "bulk" "bulk")
      );
    in
    {
      after = layout.system.build.diskoScript;
      settings =
        settings
          layout.disko.devices.disk.${if bulk == null then "main" else "bulk"};
    };

  diskoDefault =
    {
      type,
      name,
      mountpoints,
    }:
    (machine [
      {
        disko.devices.disk.${name} = {
          type = "disk";
          device = devices.${type};
          content = {
            type = "gpt";
            partitions.${name} = {
              size = "100%";
              content = {
                type = "luks";
                inherit name;
                passwordFile = passphrase;
                content = {
                  type = "btrfs";
                  subvolumes = lib.mapAttrs (_: mountpoint: { inherit mountpoint; }) mountpoints;
                };
              };
            };
          };
        };
      }
    ]).system.build.diskoScript;

  systemDisk =
    type:
    diskoDefault {
      inherit type;
      name = "system";
      mountpoints = {
        "@gaming" = "/persist/gaming";
        "@nix" = "/nix";
        "@vms" = "/persist/vms";
      };
    };

  scenarios = {
    desktop = {
      title = "Desktop, NVMe";
      device = devices.nvme;
      mapping = "system";
      before = systemDisk "nvme";
    }
    // monados { main = "nvme"; };

    laptop = {
      title = "Laptop, NVMe";
      device = devices.nvme;
      mapping = "system";
      before = systemDisk "nvme";
    }
    // monados {
      main = "nvme";
      battery = true;
    };

    ssd = {
      title = "SATA SSD";
      device = devices.ssd;
      mapping = "system";
      before = systemDisk "ssd";
    }
    // monados { main = "ssd"; };

    hdd = {
      title = "HDD as the second disk";
      device = devices.hdd;
      mapping = "bulk";
      before = diskoDefault {
        type = "hdd";
        name = "bulk";
        mountpoints."@gaming" = "/persist/bulk/gaming";
      };
    }
    // monados {
      main = "ssd";
      bulk = "hdd";
    };

    noAes = {
      title = "CPU without AES, NVMe";
      device = devices.nvme;
      mapping = "system";
      before = systemDisk "nvme";
    }
    // monados {
      main = "nvme";
      aes = false;
    };
  };

  measured = names: { config, pkgs, ... }: {
    boot.supportedFilesystems = [ "btrfs" ];

    environment = {
      etc."benchmark.json".text = builtins.toJSON {
        inherit passphrase;
        game = pkgs.supertuxkart.assets;
        programs = pkgs.firefox-unwrapped;
        scenarios = map (name: scenarios.${name} // { inherit name; }) names;
        versions = {
          NixOS = lib.version;
          Linux = config.boot.kernelPackages.kernel.version;
          btrfs-progs = pkgs.btrfs-progs.version;
          cryptsetup = pkgs.cryptsetup.version;
          "Firefox written" = pkgs.firefox-unwrapped.version;
          "SuperTuxKart written" = pkgs.supertuxkart.version;
        }
        // ruler ./machines.nix;
      };
      systemPackages = [
        pkgs.compsize
        pkgs.cryptsetup
        pkgs.e2fsprogs
        pkgs.fio
      ];
    };

    virtualisation = {
      cores = 4;
      graphics = false;
      memorySize = 8192;
      vlans = [ ];
    };
  };

  nvmeInMemory = {
    boot = {
      extraModprobeConfig = "options null_blk nr_devices=1 gb=16 bs=512 memory_backed=1 discard=1 queue_mode=2 irqmode=0 submit_queues=4 hw_queue_depth=128";
      kernelModules = [ "null_blk" ];
    };

    services.udev.extraRules = ''
      KERNEL=="nullb0", SYMLINK+="disk/by-id/nvme-benchmark"
      KERNEL=="nullb0p*", SYMLINK+="disk/by-id/nvme-benchmark-part%n disk/by-partlabel/$env{PARTNAME}"
    '';
  };

  emulatedDisk =
    {
      serial,
      mebibytesPerSecond,
      operationsPerSecond,
    }:
    {
      size = 16384;
      driveConfig = {
        driveExtraOpts = {
          cache = "unsafe";
          discard = "unmap";
          "throttling.bps-total" = toString (mebibytesPerSecond * 1048576);
          "throttling.iops-total" = toString operationsPerSecond;
        };
        deviceExtraOpts = { inherit serial; };
      };
    };
in
{
  name = "disks";

  globalTimeout = 80 * 60;

  qemu.forceAccel = true;

  nodes = {
    fast.imports = [
      (measured [
        "desktop"
        "laptop"
      ])
      nvmeInMemory
    ];

    slow = {
      imports = [
        (measured [
          "ssd"
          "hdd"
        ])
      ];

      services.udev.extraRules = ''
        KERNEL=="vd?", ENV{ID_SERIAL}=="ssd", ATTR{queue/rotational}="0"
        KERNEL=="vd?", ENV{ID_SERIAL}=="hdd", ATTR{queue/rotational}="1"
      '';

      virtualisation.emptyDiskImages = [
        (emulatedDisk {
          serial = "ssd";
          mebibytesPerSecond = 550;
          operationsPerSecond = 90000;
        })
        (emulatedDisk {
          serial = "hdd";
          mebibytesPerSecond = 200;
          operationsPerSecond = 120;
        })
      ];
    };

    old = {
      imports = [
        (measured [ "noAes" ])
        nvmeInMemory
      ];

      virtualisation.qemu.options = [ "-cpu qemu64,+ssse3,+sse4.1,+sse4.2,+popcnt" ];
    };
  };

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [fast, slow, old])
  '';
}

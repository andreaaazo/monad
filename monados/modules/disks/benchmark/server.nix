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

  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  systemSize = 2560;

  partnerSize = 2560;

  nvmes = lib.genList (index: "nvme-${toString index}") 2;

  hdds = lib.genList (index: "virtio-hdd-${toString index}") 3;

  nvme = lib.head nvmes;

  partner = lib.head hdds;

  device = name: "/dev/disk/by-id/${name}";

  machine = modules: (hostPkgs.nixos { imports = [ slices ] ++ modules; }).config;

  quick = import ../vm-test/quick-keys.nix;

  onlyOneKey = quick // {
    additionalKeyFiles = lib.mkForce [ ];
  };

  monados =
    server: arrays: disks:
    machine [
      {
        disko.devices = {
          mdadm = lib.genAttrs arrays (_: {
            content = onlyOneKey;
          });
          disk = lib.genAttrs disks (_: {
            content.partitions.data.content = onlyOneKey;
          });
        };
      }
      {
        hardware.facter.report = {
          version = 1;
          system = "x86_64-linux";
          hardware = {
            cpu = [ { features = [ "aes" ]; } ];
            memory = [ ];
          };
        };

        monad = {
          persistence.enable = true;
          disks = {
            enable = true;
            server = {
              partner = null;
              partnerSize = null;
              alone = false;
              fastStack = "md";
              inherit stick systemSize;
            }
            // server;
          };
        };
      }
    ];

  used = type: set: name: {
    inherit type set;
    device = device name;
  };

  alone = monados {
    disks = [ (used "nvme" "fast" nvme) ];
    alone = true;
  } [ "system" "fast" ] [ ];

  pair = monados {
    disks = map (used "nvme" "fast") nvmes;
    fastStack = "btrfs";
  } [ "system" ] [ "disk-0" "disk-1" ];

  mixed = monados {
    disks = [ (used "nvme" "fast" nvme) ] ++ map (used "hdd" "large") hdds;
    partner = device partner;
    inherit partnerSize;
  } [ "system" "fast" ] [ "disk-1" "disk-2" "disk-3" ];

  plain = devices: machine [ { disko = { inherit devices; }; } ];

  whole = name: partitions: {
    type = "disk";
    device = device name;
    content = {
      type = "gpt";
      inherit partitions;
    };
  };

  sized = size: content: { inherit size content; };

  luks = name: content: {
    inherit (quick) type extraFormatArgs;
    inherit name content;
    passwordFile = passphrase;
  };

  btrfs = extraArgs: mountpoints: {
    type = "btrfs";
    inherit extraArgs;
    subvolumes = lib.mapAttrs (_: mountpoint: { inherit mountpoint; }) mountpoints;
  };

  programsAndFast = btrfs [ ] {
    "@nix" = "/nix";
    "@fast" = "/persist/fast";
  };

  one =
    name:
    plain {
      disk.${name} = whole name {
        data = sized "100%" (luks "data" programsAndFast);
      };
    };

  copied =
    mirrored: size: mirror: spread: area:
    let
      others = lib.concatMapStringsSep " " (name: "/dev/mapper/${name}") (
        lib.init spread
      );
      last = btrfs [ "--data raid1 --metadata raid1 ${others}" ] {
        "@${area}" = "/persist/${area}";
      };
      partitions =
        name:
        lib.optionalAttrs (lib.elem name mirrored) {
          mirror = sized "${toString size}M" {
            type = "mdraid";
            name = "mirror";
          };
        }
        // lib.optionalAttrs (lib.elem name spread) {
          spread = sized "100%" (
            luks name (if name == lib.last spread then last else null)
          );
        };
    in
    plain {
      disk = lib.genAttrs (lib.unique (mirrored ++ spread)) (
        name: whole name (partitions name)
      );
      mdadm.mirror = {
        type = "mdadm";
        level = 1;
        content = luks "mirror" mirror;
      };
    };

  plainPair = copied nvmes systemSize (btrfs [ ] {
    "@nix" = "/nix";
    "@persist" = "/persist";
  }) nvmes "fast";

  plainMixed = copied [ nvme partner ] (
    systemSize + partnerSize
  ) programsAndFast hdds "large";

  settings =
    server:
    let
      inherit (server.disko) devices;
      layout = lib.fromJSON server.environment.etc."monad-disks/layout.json".text;
      data = lib.filterAttrs (_: content: content.type or null == "luks") (
        lib.mapAttrs (
          _: disk: disk.content.partitions.data.content or null
        ) devices.disk
      );
    in
    {
      format = lib.concatMap (disk: disk.format) layout.disks;
      md = lib.mapAttrs (_: array: {
        inherit (array) extraArgs;
        inherit (array.content) extraFormatArgs settings;
        btrfs = array.content.content.extraArgs;
      }) devices.mdadm;
      data = lib.mapAttrs (_: luks: {
        inherit (luks) extraFormatArgs settings;
        btrfs = luks.content.extraArgs or [ ];
      }) data;
      mounts = lib.mapAttrs (_: mount: mount.options) server.fileSystems;
    };

  table = title: settings: before: after: {
    inherit title settings;
    columns = [
      "one.fast"
      before
      after
    ];
  };

  layout = name: server: areas: {
    inherit name areas;
    script = server.system.build.diskoScript;
  };

  blocks = {
    nvme = 512;
    hdd = 4096;
  };

  measured = memory: spinning: layouts: tables: { config, pkgs, ... }: {
    boot = {
      kernelModules = [ "dm_integrity" ];
      supportedFilesystems = [ "btrfs" ];
      swraid = {
        enable = true;
        mdadmConf = "PROGRAM ${lib.getExe' pkgs.util-linux "logger"}";
      };
    };

    environment = {
      etc."benchmark.json".text = builtins.toJSON {
        held = lib.genAttrs spinning (_: speed);
        inherit
          passphrase
          stick
          layouts
          tables
          ;
        programs = pkgs.firefox-unwrapped;
        versions = {
          NixOS = lib.version;
          Linux = config.boot.kernelPackages.kernel.version;
          btrfs-progs = pkgs.btrfs-progs.version;
          cryptsetup = pkgs.cryptsetup.version;
          mdadm = pkgs.mdadm.version;
          "Firefox written" = pkgs.firefox-unwrapped.version;
        }
        // ruler ./server.nix;
      };
      systemPackages = [
        pkgs.compsize
        pkgs.cryptsetup
        pkgs.fio
        pkgs.gptfdisk
      ];
    };

    virtualisation = {
      cores = 4;
      emptyDiskImages = [
        {
          size = 64;
          driveConfig.deviceExtraOpts.serial = "stick";
        }
      ]
      ++ map simulated spinning;
      graphics = false;
      memorySize = memory;
      vlans = [ ];
    };
  };

  inMemory = names: {
    boot = {
      extraModprobeConfig = "options null_blk nr_devices=${toString (lib.length names)} gb=9 bs=${toString blocks.nvme} memory_backed=1 discard=1 queue_mode=2 irqmode=0 submit_queues=4 hw_queue_depth=128";
      kernelModules = [ "null_blk" ];
    };

    services.udev.extraRules = lib.concatStrings (
      lib.imap0 (index: name: ''
        KERNEL=="nullb${toString index}", SYMLINK+="disk/by-id/${name}"
        KERNEL=="nullb${toString index}p*", SYMLINK+="disk/by-id/${name}-part%n disk/by-partlabel/$env{PARTNAME}"
      '') names
    );
  };

  speed = {
    bytes = 200 * 1048576;
    operations = 120;
  };

  simulated = name: {
    size = 12288;
    driveConfig = {
      driveExtraOpts = {
        cache = "unsafe";
        detect-zeroes = "unmap";
        discard = "unmap";
      };
      deviceExtraOpts = {
        id = name;
        physical_block_size = toString blocks.hdd;
        serial = lib.removePrefix "virtio-" name;
      };
    };
  };
in
{
  name = "disks-server";

  globalTimeout = 85 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../benchmarks/clock.py
      ../../../benchmarks/history.py
      ./limits.py
      ./losses.py
      ./measures.py
    ])
  ];

  nodes = {
    fast.imports = [
      (inMemory nvmes)
      (measured 12288 [ ]
        {
          one = layout "One NVMe" (one nvme) { fast = true; };
          plain = layout "Plain NixOS" plainPair {
            system = true;
            fast = false;
          };
          alone = layout "monados" alone { fast = true; };
          pair = layout "monados" pair {
            system = true;
            fast = false;
          };
        }
        [
          (table "One NVMe" (settings alone) "one.fast" "alone.fast")
          (table "Two NVMe, the system" (settings pair) "plain.system" "pair.system")
          (table "Two NVMe, the fast data" (settings pair) "plain.fast" "pair.fast")
        ]
      )
    ];

    mixed = {
      imports = [
        (inMemory [ nvme ])
        (measured 8192 hdds
          {
            one = layout "One HDD" (one partner) { fast = true; };
            plain = layout "Plain NixOS" plainMixed {
              fast = true;
              large = false;
            };
            mixed = layout "monados" mixed {
              fast = true;
              large = false;
            };
          }
          [
            (table "One NVMe and its partner, an HDD" (settings mixed) "plain.fast"
              "mixed.fast"
            )
            (table "Three HDDs, the large data" (settings mixed) "plain.large"
              "mixed.large"
            )
          ]
        )
      ];

      services.udev.extraRules = ''
        KERNEL=="vd?", ENV{ID_SERIAL}=="hdd-*", ATTR{queue/rotational}="1"
      '';
    };
  };

  testScript = ''
    ${builtins.readFile ./server.py}
    measure_server(driver, [fast, mixed])
  '';
}

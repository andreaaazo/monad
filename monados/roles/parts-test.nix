# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, onEachRole, ... }:
let
  roles = onEachRole (config: config.monad);

  isOn =
    value:
    (builtins.tryEval (
      lib.elem true [
        value
        (value.enable or false)
      ]
    )).value;

  slices = lib.attrNames (
    lib.filterAttrs (_: lib.any (slice: lib.any isOn (lib.attrValues slice))) (
      lib.zipAttrs [
        roles.cloud
        roles.server
      ]
    )
  );

  read =
    file:
    let
      parts = lib.path.subpath.components (lib.path.removePrefix ../. file);
      name = lib.last parts;
    in
    lib.any (suffix: lib.hasSuffix suffix name) [
      ".cfg"
      ".go"
      ".nix"
      ".sh"
    ]
    && !lib.any (suffix: lib.hasSuffix suffix name) [
      "-test.nix"
      "_test.go"
      "tests.nix"
    ]
    && lib.mutuallyExclusive parts [
      "benchmark"
      "seal-test"
      "tests"
      "vm-test"
    ];

  ofTheWorkstation = [
    ../modules/folder/carry.nix
    ../modules/folder/look.nix
    ../modules/folder/meet.nix
    ../modules/folder/stick.nix
    ../modules/power/governor.nix
    ../modules/power/pci.nix
    ../modules/power/profiles.nix
    ../modules/power/sata.nix
  ];

  files = lib.subtractLists ([ ../modules/disks/cards.nix ] ++ ofTheWorkstation) (
    lib.filter read (
      [
        ./base.nix
        ./cloud.nix
        ./host.nix
        ./server.nix
      ]
      ++ lib.concatMap (
        slice: lib.filesystem.listFilesRecursive (../modules + "/${slice}")
      ) slices
    )
  );

  within =
    names: "(.*[-_/:.])?(${lib.concatStringsSep "|" names})([-_/:.0-9].*)?";

  parts = map (names: "(${names})") [
    (within [
      "amd"
      "amdgpu"
      "broadcom"
      "crucial"
      "dell"
      "hewlett"
      "intel"
      "kingston"
      "lenovo"
      "marvell"
      "mediatek"
      "mellanox"
      "micron"
      "nvidia"
      "qualcomm"
      "radeon"
      "realtek"
      "samsung"
      "seagate"
      "supermicro"
      "toshiba"
    ])
    (within [
      "ahci"
      "e1000e?"
      "i915"
      "igb"
      "igc"
      "ixgbe"
      "megaraid"
      "mlx[45]"
      "mpt[23]sas"
      "nouveau"
      "r81[0-9]+"
      "tg3"
      "uas"
      "usb_storage"
      "virtio"
      "xe"
      "xhci"
    ])
    "alderlake|athlon|authenticamd|epyc|genuineintel|opteron|ryzen|skylake|threadripper|xeon|znver[0-9]+"
    (lib.toLower (
      lib.concatStringsSep "|" (lib.remove "nvme" (import ../modules/disks/cards.nix))
    ))
    ".*[0-9a-f]{4}:[0-9a-f]{2}:[0-9a-f]{2}[.][0-7].*|[0-9a-f]{4}:[0-9a-f]{4}"
    "(.*/)?(eth[0-9]+|en[ops][0-9][0-9a-z]*|wl(an|[ops])[0-9][0-9a-z]*)(/.*)?"
    "(.*/)?([sv]d[a-z][0-9]*|nvme[0-9][0-9a-z]*|mmcblk[0-9][0-9a-z]*)(/.*)?"
    "allowedcpus|cores|cpuaffinity|gomaxprocs|gomemlimit|isolcpus|max-?jobs|maxcpus|mem|memory(high|low|max|min|swapmax)|nr_cpus"
  ];

  part = "[-_/:.]*(${lib.concatStringsSep "|" parts})[-_/:.]*";

  named =
    text:
    lib.unique (
      lib.filter (word: lib.isString word && lib.match part word != null) (
        lib.split "[^a-z0-9_/:.-]+" (lib.toLower text)
      )
    );
in
{
  testNamesNoPartOfAMachineInAServer = {
    expr = lib.filterAttrs (_: words: words != [ ]) (
      lib.listToAttrs (
        map (
          file:
          lib.nameValuePair (lib.path.removePrefix ../. file) (named (lib.readFile file))
        ) files
      )
    );
    expected = {
      "./modules/disks/missing.nix" = [
        "uas"
        "usb_storage"
      ];
      "./modules/disks/options.nix" = [
        "/dev/disk/by-id/nvme-samsung_ssd_990_pro_2tb_s7khnj0x000000x"
        "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0"
      ];
      "./modules/disks/start.nix" = [
        "usb_storage"
        "uas"
      ];
      "./modules/disks/virtual.nix" = [
        "virtio_blk"
        "virtio_pci"
        "virtio_scsi"
      ];
      "./modules/firmware/options.nix" = [
        "nvidia"
        "nouveau"
      ];
      "./modules/firmware/server.nix" = [
        "amd.updatemicrocode"
        "intel.updatemicrocode"
        "intel/"
        "mediatek"
      ];
      "./modules/firmware/unused.nix" = [
        "mediatek/mt8"
        "mellanox"
        "nvidia/"
        "nvidia/tegra"
        "microcode-amd"
        "prev.microcode-amd.override"
      ];
      "./modules/headless/virtualisation.nix" = [
        "kvm-amd"
        "kvm-intel"
      ];
      "./modules/memory/compression.nix" = [ "memorymax" ];
      "./modules/power/server.nix" = [ "amd_pstate" ];
      "./modules/ssh/reserve.nix" = [ "memorymin" ];
    };
  };

  testReadsEachSliceThatAServerTurnsOnInPart = {
    expr = lib.subtractLists slices [
      "folder"
      "power"
    ];
    expected = [ ];
  };

  testLeavesOutOnlyTheFilesOfAWorkstationThatNameAPart = {
    expr = map (lib.path.removePrefix ../modules) (
      lib.filter (file: named (lib.readFile file) == [ ]) ofTheWorkstation
    );
    expected = [ ];
  };

  testReadsEachKindOfCodeOfAServer = {
    expr = lib.unique (
      lib.naturalSort (
        map (file: lib.last (lib.splitString "." (baseNameOf file))) files
      )
    );
    expected = [
      "cfg"
      "go"
      "nix"
      "sh"
    ];
  };

  testKnowsEachPartOfAMachineByItsName = {
    expr = map named [
      ''vendor = "GenuineIntel" NVIDIA kvm-amd linux-firmware/intel''
      ''[ "igb" "virtio_net" "snd-xhci" "r8169" ]''
      "gcc.arch = znver5; EPYC: the rest."
      "pci-0000:01:00.0-nvme-1 8086:1533"
      "eth0 enp1s0 wlan0 wlp2s0 /sys/class/net/eth1/address"
      "/dev/sda1 vdb /dev/nvme0n1p2 mmcblk0 /sys/block/sdb/queue"
      "cores maxJobs max-jobs GOMAXPROCS mem=4G maxcpus=4 nr_cpus isolcpus=2-7 AllowedCPUs=0-3 CPUAffinity MemoryMax=4G memoryMax GOMEMLIMIT"
      "hpsa qla2xxx BusLogic Opteron Skylake Threadripper Athlon"
      ''x86_64-linux aes hdd nvme ssd usb 12:30:45 end lan sda-like $(nproc) MemTotal: "network" ''
    ];
    expected = [
      [
        "genuineintel"
        "nvidia"
        "kvm-amd"
        "linux-firmware/intel"
      ]
      [
        "igb"
        "virtio_net"
        "snd-xhci"
        "r8169"
      ]
      [
        "znver5"
        "epyc:"
      ]
      [
        "pci-0000:01:00.0-nvme-1"
        "8086:1533"
      ]
      [
        "eth0"
        "enp1s0"
        "wlan0"
        "wlp2s0"
        "/sys/class/net/eth1/address"
      ]
      [
        "/dev/sda1"
        "vdb"
        "/dev/nvme0n1p2"
        "mmcblk0"
        "/sys/block/sdb/queue"
      ]
      [
        "cores"
        "maxjobs"
        "max-jobs"
        "gomaxprocs"
        "mem"
        "maxcpus"
        "nr_cpus"
        "isolcpus"
        "allowedcpus"
        "cpuaffinity"
        "memorymax"
        "gomemlimit"
      ]
      [
        "hpsa"
        "qla2xxx"
        "buslogic"
        "opteron"
        "skylake"
        "threadripper"
        "athlon"
      ]
      [ ]
    ];
  };
}

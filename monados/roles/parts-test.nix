# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, onEachRole, ... }:
let
  roles = onEachRole (config: config.monad);

  slices = lib.zipAttrs [
    roles.cloud
    roles.server
  ];

  whole = lib.filterAttrs (_: lib.any (slice: slice.enable or false)) slices;

  isOn =
    value:
    (builtins.tryEval (
      lib.elem true [
        value
        (value.enable or false)
      ]
    )).value;

  switches = lib.filterAttrs (_: on: on != [ ]) (
    lib.mapAttrs (
      _: found:
      lib.unique (
        lib.concatMap (
          slice: lib.filter (name: isOn slice.${name}) (lib.attrNames slice)
        ) found
      )
    ) (removeAttrs slices (lib.attrNames whole))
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

  filesOf = slice: lib.filesystem.listFilesRecursive (../modules + "/${slice}");

  besideIt =
    file:
    lib.concatMap
      (
        named:
        let
          path = dirOf file + "/${lib.last named}";
        in
        if !lib.pathExists path then
          [ ]
        else if lib.pathIsDirectory path then
          lib.filesystem.listFilesRecursive path
        else
          [ path ]
      )
      (
        lib.filter lib.isList (
          lib.split "(^|[^.])[.]/([a-z0-9/._-]*[a-z0-9])" (lib.readFile file)
        )
      );

  filesInPart = lib.mapAttrs (
    slice: on:
    map (node: node.key) (
      lib.genericClosure {
        startSet = map (key: { inherit key; }) (
          lib.filter (
            file:
            read file && lib.any (name: lib.hasInfix ".${name}" (lib.readFile file)) on
          ) (filesOf slice)
        );
        operator =
          { key }: map (key: { inherit key; }) (lib.filter read (besideIt key));
      }
    )
  ) switches;

  files = lib.remove ../modules/disks/cards.nix (
    lib.filter read (
      [
        ./base.nix
        ./cloud.nix
        ./host.nix
        ./server.nix
      ]
      ++ lib.concatLists (lib.attrValues filesInPart)
      ++ lib.concatMap filesOf (lib.attrNames whole)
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
      "./modules/firmware/server.nix" = [
        "amd.updatemicrocode"
        "intel.updatemicrocode"
        "intel/"
        "mediatek"
      ];
      "./modules/firmware/unused.nix" = [ "mellanox" ];
      "./modules/memory/compression.nix" = [ "memorymax" ];
      "./modules/power/server.nix" = [ "amd_pstate" ];
    };
  };

  testReadsTheFilesOfEachSliceThatAServerTurnsOnInPart = {
    expr = lib.mapAttrs (
      _: found: lib.naturalSort (map (lib.path.removePrefix ../modules) found)
    ) filesInPart;
    expected = {
      folder = [
        "./folder/door.nix"
        "./folder/options.nix"
        "./folder/server.nix"
      ];
      power = [ "./power/server.nix" ];
    };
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

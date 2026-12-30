# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  aes,
  reader,
}:
let
  readable = devices: ''
    ${lib.getExe reader} ${devices}
  '';

  readsFirst = readable ''"$device"'';

  hardened = [
    "nosuid"
    "nodev"
  ];

  btrfs =
    disk: compress:
    [ "noatime" ]
    ++ lib.optional compress "compress=zstd:1"
    ++ lib.optional (disk.type == "hdd") "autodefrag"
    ++ lib.optional (disk.type == "virtual") "ssd";
in
{
  inherit
    hardened
    btrfs
    readable
    readsFirst
    ;

  bootSize = 4 * 1024;

  recovery = "/tmp/recovery";

  esp = mountpoint: options: {
    type = "filesystem";
    format = "vfat";
    preCreateHook = readsFirst;
    extraArgs = [
      "-F"
      "32"
    ];
    inherit mountpoint;
    mountOptions = [
      "fmask=0177"
      "dmask=0077"
      "noexec"
      "nosuid"
      "nodev"
      "nosymfollow"
    ]
    ++ options;
  };

  luks =
    {
      name,
      disk,
      battery,
      content,
      prepare ? "",
    }:
    {
      type = "luks";
      inherit name;
      preCreateHook = readsFirst + prepare;
      content = lib.mapNullable (
        held: { preCreateHook = readsFirst; } // held
      ) content;
      extraFormatArgs =
        lib.optionals (!aes) [
          "--cipher"
          "xchacha12,aes-adiantum-plain64"
        ]
        ++ [
          "--sector-size"
          "4096"
          "--luks2-metadata-size"
          "64k"
        ];
      settings =
        lib.optionalAttrs
          (lib.elem disk.type [
            "nvme"
            "ssd"
          ])
          {
            allowDiscards = true;
            bypassWorkqueues = aes && disk.type == "ssd";
          };
      extraOpenArgs = lib.optionals (aes && disk.type == "nvme" && battery) [
        "--perf-no_write_workqueue"
      ];
      enrollRecovery = true;
    };

  root = {
    type = "btrfs";
    extraArgs = [
      "-f"
      "--csum"
      "xxhash"
      "-L"
      "monad"
    ];
  };

  subvolumes =
    disk: system:
    lib.mapAttrs (_: subvolume: {
      inherit (subvolume) mountpoint;
      mountOptions =
        btrfs disk true
        ++ lib.optionals subvolume.hardened hardened
        ++ lib.optional subvolume.noexec "noexec";
    }) system;
}

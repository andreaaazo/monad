# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  aes,
  pkgs,
}:
let
  readable = devices: ''
    ${lib.getExe (pkgs.callPackage ./readable.nix { })} ${devices}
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
    ++ lib.optional (disk.type == "hdd") "autodefrag";
in
{
  inherit
    hardened
    btrfs
    readable
    readsFirst
    ;

  bootSize = 4 * 1024;

  espOptions = [
    "fmask=0177"
    "dmask=0077"
    "noexec"
    "nosuid"
    "nodev"
    "nosymfollow"
  ];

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
      settings = lib.optionalAttrs (disk.type != "hdd") {
        allowDiscards = true;
        bypassWorkqueues = aes && disk.type == "ssd";
      };
      extraOpenArgs = lib.optionals (aes && disk.type == "nvme" && battery) [
        "--perf-no_write_workqueue"
      ];
      enrollRecovery = true;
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

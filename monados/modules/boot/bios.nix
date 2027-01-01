# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  keys,
  lib,
  pkgs,
  uefi,
}:
let
  grub = import ./grub.nix { inherit lib pkgs; };

  modules =
    lib.filter (name: !(lib.hasPrefix "efi" name)) (import ./image-modules.nix)
    ++ [ "biosdisk" ];

  platform = grub.platform {
    format = "i386-pc";
    from = pkgs.grub2;
    images = [
      "boot.img"
      "diskboot.img"
      "kernel.img"
      "lzma_decompress.img"
    ];
    inherit modules;
  };

  stamp = "EFI/monados/bios";
in
pkgs.writeShellApplication {
  name = "monad-boot-bios";
  passthru = {
    inherit
      modules
      platform
      stamp
      uefi
      ;
  };
  inheritPath = false;
  runtimeInputs = [
    pkgs.coreutils
    pkgs.diffutils
    grub.programs
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_EARLY = "${./bios.cfg}";
    MONAD_KEYS = keys;
    MONAD_MODULES = modules;
    MONAD_PLATFORM = platform;
    MONAD_STAMP = stamp;
    MONAD_UEFI = uefi;
  };
  text = builtins.readFile ./bios.sh;
}

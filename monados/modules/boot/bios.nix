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
  platform = pkgs.runCommand "grub-i386-pc" { } ''
    mkdir "$out"
    cd ${pkgs.grub2}/lib/grub/i386-pc
    cp *.mod {boot,diskboot,kernel,lzma_decompress}.img moddep.lst "$out"
  '';

  modules = lib.filter (name: !(lib.hasPrefix "efi" name)) (
    import ./image-modules.nix
  );

  stamp = "EFI/monados/bios";
in
pkgs.writeShellApplication {
  name = "monad-boot-bios";
  passthru = { inherit stamp uefi; };
  inheritPath = false;
  runtimeInputs = [
    pkgs.coreutils
    pkgs.diffutils
    pkgs.grub2_efi
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_EARLY = "${./bios.cfg}";
    MONAD_KEYS = keys;
    MONAD_MODULES = modules ++ [ "biosdisk" ];
    MONAD_PLATFORM = "${platform}";
    MONAD_STAMP = stamp;
    MONAD_UEFI = uefi;
  };
  text = builtins.readFile ./bios.sh;
}

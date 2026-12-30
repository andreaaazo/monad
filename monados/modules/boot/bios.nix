# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  keys,
  lib,
  pkgs,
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
in
pkgs.writeShellApplication {
  name = "monad-boot-bios";
  inheritPath = false;
  runtimeInputs = [
    pkgs.coreutils
    pkgs.diffutils
    pkgs.grub2_efi
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_EARLY = "${./grub/early.cfg}";
    MONAD_KEYS = keys;
    MONAD_MODULES = modules ++ [ "biosdisk" ];
    MONAD_PLATFORM = "${platform}";
  };
  text = builtins.readFile ./bios.sh;
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  dispatcher,
  esp,
  guarded ? false,
  keys,
  lib,
  pkgs,
  steps,
  timeout,
}:
let
  grub = pkgs.grub2_efi;

  modules = import ./image-modules.nix;
in
pkgs.writeShellApplication {
  name = "monad-boot-seal";
  passthru = { inherit grub; };
  inheritPath = false;
  runtimeInputs = [
    grub
    pkgs.coreutils
    pkgs.diffutils
    pkgs.efibootmgr
    pkgs.findutils
    pkgs.gnugrep
    pkgs.gnupg
    pkgs.jq
    pkgs.sbctl
    pkgs.sbsigntool
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_DISPATCHER = dispatcher;
    MONAD_ESP = esp;
    MONAD_KEYS = keys;
    MONAD_GRUB = "${grub}";
    MONAD_GRUB_FILES = "${./grub}";
    MONAD_GRUB_MODULES = lib.concatStringsSep " " modules;
    MONAD_GUARDED = lib.boolToString guarded;
    MONAD_STEPS = steps;
    MONAD_TIMEOUT = if timeout == null then "-1" else toString timeout;
  };
  text = builtins.readFile ./seal.sh;
}

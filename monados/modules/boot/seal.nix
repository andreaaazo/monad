# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bios ? null,
  dispatcher,
  efibootmgr ? pkgs.efibootmgr,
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
    efibootmgr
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
  text =
    lib.optionalString (bios != null) ''
      step_bios() {
        [[ -n ''${from} ]] || ${lib.getExe bios} --esp "''${esp}" --keys "''${keys}" || exit
      }
    ''
    + builtins.readFile ./seal.sh;
}

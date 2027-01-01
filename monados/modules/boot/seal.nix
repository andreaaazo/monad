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
  grub = import ./grub.nix { inherit lib pkgs; };

  modules = import ./image-modules.nix;

  platform = grub.platform {
    format = "x86_64-efi";
    images = [ "kernel.img" ];
    inherit modules;
  };
in
pkgs.writeShellApplication {
  name = "monad-boot-seal";
  passthru = { inherit grub modules platform; };
  inheritPath = false;
  runtimeInputs = [
    pkgs.coreutils
    pkgs.diffutils
    efibootmgr
    pkgs.findutils
    pkgs.gnugrep
    (pkgs.callPackage ./gnupg.nix { })
    grub.programs
    pkgs.jq
    pkgs.sbsigntool
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_DISPATCHER = dispatcher;
    MONAD_ESP = esp;
    MONAD_KEYS = keys;
    MONAD_GRUB = platform;
    MONAD_GRUB_FILES = "${./grub}";
    MONAD_GRUB_MODULES = lib.concatStringsSep " " modules;
    MONAD_GUARDED = lib.boolToString guarded;
    MONAD_STEPS = steps;
    MONAD_TIMEOUT = if timeout == null then "-1" else toString timeout;
  };
  text =
    lib.optionalString (bios != null) ''
      step_bios() {
        local status=0
        ${lib.getExe bios} --esp "''${esp}" --keys "''${keys}" ''${from:+--from "''${from}"} || status=$?
        ((status != 0)) || return 0
        [[ -d ${bios.uefi} ]] || exit "''${status}"
        rm --force -- "''${esp}/${bios.stamp}"
        printf '%s: warning: the disk of %s may not start by BIOS, for the error above. There is nothing to do while UEFI starts this server.\n' \
          "''${PROGRAM_NAME}" "''${esp}" >&2
      }
    ''
    + builtins.readFile ./seal.sh;
}

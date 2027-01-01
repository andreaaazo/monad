# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  blocks ? "/sys/block",
  choice ? null,
  devices,
  keys,
  lib,
  lock,
  notes,
  partitions,
  pkgs,
  state ? "/run/monad-boot",
  timeout,
  turn,
  uefi ? "/sys/firmware/efi",
}:
let
  efibootmgr = import ./entries.nix { inherit lib pkgs uefi; };

  seal = import ./seal.nix {
    inherit
      efibootmgr
      keys
      lib
      pkgs
      timeout
      ;
    bios = import ./bios.nix {
      inherit
        keys
        lib
        pkgs
        uefi
        ;
    };
    dispatcher = "server.cfg";
    esp = lib.head partitions;
    guarded = true;
    steps = [
      "clear"
      "image"
      "bios"
      "entry"
      "slot"
    ];
  };
in
pkgs.writeShellApplication {
  name = "monad-boot-mirror";
  inheritPath = false;
  runtimeInputs = [
    pkgs.coreutils
    efibootmgr
    pkgs.findutils
    (import ./grub.nix { inherit lib pkgs; }).programs
    pkgs.jq
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_BLOCKS = blocks;
    MONAD_CHOICE = if choice == null then "" else choice;
    MONAD_DEVICES = devices;
    MONAD_ESPS = partitions;
    MONAD_LOCK = lock;
    MONAD_NOTES = notes;
    MONAD_SEAL = lib.getExe seal;
    MONAD_STATE = state;
    MONAD_TURN = turn;
  };
  text = builtins.readFile ./mirror.sh;
}

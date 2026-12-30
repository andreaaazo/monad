# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bios ? false,
  blocks ? "/sys/block",
  choice ? null,
  devices,
  keys,
  lib,
  notes,
  partitions,
  pkgs,
  state ? "/run/monad-boot",
  timeout,
  turn,
  uefi ? "/sys/firmware/efi",
}:
let
  efibootmgr =
    if bios then
      import ./entries.nix { inherit lib pkgs uefi; }
    else
      pkgs.efibootmgr;

  seal = import ./seal.nix {
    inherit
      efibootmgr
      keys
      lib
      pkgs
      timeout
      ;
    bios = if bios then import ./bios.nix { inherit keys lib pkgs; } else null;
    dispatcher = "server.cfg";
    esp = lib.head partitions;
    guarded = true;
    steps = lib.filter (step: step != "bios" || bios) [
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
    pkgs.grub2_efi
    pkgs.jq
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_BLOCKS = blocks;
    MONAD_CHOICE = if choice == null then "" else choice;
    MONAD_DEVICES = devices;
    MONAD_ESPS = partitions;
    MONAD_NOTES = notes;
    MONAD_SEAL = lib.getExe seal;
    MONAD_STATE = state;
    MONAD_TURN = turn;
  };
  text = builtins.readFile ./mirror.sh;
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  blocks ? "/sys/block",
  choice ? null,
  devices,
  greeting,
  keys,
  lib,
  partitions,
  pkgs,
  state ? "/run/monad-boot",
  timeout,
  turn,
}:
let
  seal = import ./seal.nix {
    inherit
      keys
      lib
      pkgs
      timeout
      ;
    dispatcher = "server.cfg";
    esp = lib.head partitions;
    guarded = true;
    steps = [
      "image"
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
    pkgs.efibootmgr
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
    MONAD_GREETING = greeting;
    MONAD_SEAL = lib.getExe seal;
    MONAD_STATE = state;
    MONAD_TURN = turn;
  };
  text = builtins.readFile ./mirror.sh;
}

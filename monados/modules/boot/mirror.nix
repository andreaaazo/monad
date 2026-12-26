# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  blocks ? "/sys/block",
  devices,
  keys,
  lib,
  partitions,
  pkgs,
  state ? "/run/monad-boot",
  timeout,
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
    pkgs.jq
    pkgs.util-linux
  ];
  runtimeEnv = {
    MONAD_BLOCKS = blocks;
    MONAD_DEVICES = devices;
    MONAD_ESPS = partitions;
    MONAD_SEAL = lib.getExe seal;
    MONAD_STATE = state;
  };
  text = builtins.readFile ./mirror.sh;
}

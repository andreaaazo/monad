# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
}:
let
  cfg = config.monad.boot;

  inherit (cfg.server) choice partitions;

  told = baseNameOf (dirOf cfg.startNotes);

  disks = map (partition: {
    inherit partition;
    inherit (config.fileSystems.${partition}) device;
  }) partitions;

  mirror = import ./mirror.nix {
    inherit
      choice
      lib
      partitions
      pkgs
      ;
    inherit (cfg) keys;
    inherit (config.boot.loader) timeout;
    devices = map (disk: disk.device) disks;
    lock = "/run/${told}/lock";
    notes = cfg.startNotes;
    turn = "/run/${told}/turn";
  };
in
{
  inherit disks mirror told;
}

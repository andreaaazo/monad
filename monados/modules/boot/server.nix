# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.boot;

  mounted = lib.filter (
    partition: config.fileSystems ? ${partition}
  ) cfg.server.partitions;
  unmounted = lib.subtractLists mounted cfg.server.partitions;
  later = lib.filter (
    partition: !(lib.hasSuffix "-part1" config.fileSystems.${partition}.device)
  ) mounted;
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    assertions = [
      {
        assertion = unmounted == [ ];
        message = "monad.boot writes the start in ${lib.concatStringsSep ", " unmounted}, where no file system is mounted: name in monad.boot.server.partitions the EFI system partitions of the disks.";
      }
      {
        assertion = later == [ ];
        message = "monad.boot reads the versions on the first partition of each disk alone, and the device of ${lib.concatStringsSep ", " later} does not end in -part1: make it the first, and name it by its path.";
      }
    ];

    boot.loader.timeout = cfg.server.menu;
  };
}

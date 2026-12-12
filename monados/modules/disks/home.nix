# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  home =
    config.disko.devices.disk.main.content.partitions.system.content.content.subvolumes."@home";
in
{
  config = lib.mkIf config.monad.disks.enable {
    fileSystems.${home.mountpoint}.neededForBoot = true;
  };
}

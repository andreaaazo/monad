# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit
    ((import ./system.nix {
      persist = config.monad.persistence.root;
      inherit (config.monad.nix) repository;
    })."@home"
    )
    mountpoint
    ;
in
{
  config = lib.mkIf config.monad.disks.enable {
    fileSystems.${mountpoint}.neededForBoot = true;
  };
}

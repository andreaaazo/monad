# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.disks;

  keys = import ./keys.nix { persist = config.monad.persistence.root; };
in
{
  config = lib.mkIf (cfg.enable && cfg.bulk != null) {
    environment.etc.crypttab.text = ''
      bulk ${config.disko.devices.disk.bulk.content.partitions.bulk.device} ${keys.bulk} nofail
    '';
  };
}

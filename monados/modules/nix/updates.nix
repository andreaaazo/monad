# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;
in
{
  config = lib.mkIf (cfg.enable && cfg.folder) {
    programs.nh.flake = "path:${cfg.repository}";
  };
}

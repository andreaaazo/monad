# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.nix;
in
{
  config = lib.mkIf (cfg.enable && !cfg.tools) {
    environment.systemPackages = [ pkgs.dix ];

    system.tools = {
      nixos-build-vms.enable = false;
      nixos-option.enable = false;
      nixos-rebuild.enable = false;
    };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;
in
{
  config = lib.mkIf cfg.enable {
    nix = {
      channel.enable = false;
      settings = {
        allowed-users = [ "@wheel" ];
        experimental-features = [
          "flakes"
          "nix-command"
        ];
        flake-registry = "";
      };
    };

    programs.nh.enable = true;
  };
}

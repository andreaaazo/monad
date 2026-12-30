# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;
in
{
  config = lib.mkIf (cfg.enable && !cfg.sources) {
    nix.registry.nixpkgs.to = {
      inherit (cfg.nixpkgs) narHash;
      type = "tarball";
      url = "https://github.com/NixOS/nixpkgs/archive/${cfg.nixpkgs.rev}.tar.gz";
    };
  };
}

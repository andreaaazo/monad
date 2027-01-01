# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;

  inherit (config.system.nixos) revision;
in
{
  config = lib.mkIf (cfg.enable && !cfg.folder) {
    assertions = [
      {
        assertion = revision != null;
        message = "monad.nix leads nixpkgs#<program> to its commit on GitHub, and this nixpkgs has none: take nixpkgs from a commit of github:NixOS/nixpkgs.";
      }
    ];

    nix.registry.nixpkgs.to = {
      inherit (cfg.nixpkgs) narHash;
      type = "tarball";
      url = "https://github.com/NixOS/nixpkgs/archive/${revision}.tar.gz";
    };
  };
}

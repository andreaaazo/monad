# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  cfg = config.monad.boot;

  inherit (cfg.server) partitions;

  mirror = import ./mirror.nix {
    inherit lib partitions pkgs;
    inherit (cfg) keys;
    inherit (config.boot.loader) timeout;
    devices = map (partition: config.fileSystems.${partition}.device) partitions;
  };
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    boot.loader.external = {
      enable = true;
      installHook = lib.getExe mirror;
    };
  };
}

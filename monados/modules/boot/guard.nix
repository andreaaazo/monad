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
  archive = pkgs.callPackage ./program/archive.nix { };
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    boot = {
      bootspec.extensions."org.monados.boot.v1".guard = "${archive}/initrd";
      kernelParams = [
        "monad.minutes=${toString cfg.server.minutes}"
        "monad.back=${cfg.server.wayBack}"
      ];
    };

    systemd.tmpfiles.settings.monad-guard."/run/nixos/switch-to-configuration.lock".f.mode =
      "0600";
  };
}

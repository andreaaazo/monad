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
  cfg = config.monad.graphics;

  report = import ./report.nix { inherit config lib; };
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = report.listsACard;
        message = "monad.graphics chooses the drivers from the facter report, which lists no graphics card: write it again on the machine, with the card in place.";
      }
    ];

    hardware.graphics = {
      enable = true;
      extraPackages = lib.mkIf report.hasIntel [ pkgs.intel-media-driver ];
    };
  };
}

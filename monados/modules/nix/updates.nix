# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.nix.enable {
    programs.nh.flake = "github:andreaaazo/monad/stable?dir=monados";
  };
}

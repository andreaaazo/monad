# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.keyboard;
in
{
  config = lib.mkIf cfg.enable {
    services.xserver.xkb.layout = cfg.layout;

    console.useXkbConfig = true;
  };
}

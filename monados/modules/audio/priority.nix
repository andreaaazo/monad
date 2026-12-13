# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.audio;
in
{
  config = lib.mkIf cfg.enable { security.rtkit.enable = true; };
}

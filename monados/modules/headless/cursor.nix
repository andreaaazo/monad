# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  shape = {
    drawnAsText = 16;
    inverse = 119 * 256;
    underlineOfTheCard = 2;
  };
in
{
  config = lib.mkIf config.monad.headless.enable {
    boot.kernelParams = [
      "vt.cur_default=${toString (lib.foldl' lib.add 0 (lib.attrValues shape))}"
    ];
  };
}

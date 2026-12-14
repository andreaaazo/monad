# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ machine, workstation, ... }:
let
  compression =
    hibernation:
    let
      inherit (machine { host = workstation { inherit hibernation; }; }) config;
    in
    {
      beforeTheDisk = config.boot.zswap.enable;
      inTheRam = config.zramSwap.enable;
    };
in
{
  testCompressesBeforeTheSwapFile = {
    expr = compression true;
    expected = {
      beforeTheDisk = true;
      inTheRam = false;
    };
  };

  testCompressesInTheRamWithoutASwapFile = {
    expr = compression false;
    expected = {
      beforeTheDisk = false;
      inTheRam = true;
    };
  };
}

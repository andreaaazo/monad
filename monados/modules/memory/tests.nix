# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  onEachRole,
  workstation,
  ...
}:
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

  mebibyte = 1024 * 1024;

  page = 4096;

  tableEntry = 16;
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

  testKeepsTheTableOfTheCompressionSmallOnAnyServer = {
    expr = onEachRole (
      { zramSwap, ... }:
      map
        (
          gibibytes:
          let
            compressed = gibibytes * 1024 * zramSwap.memoryPercent / 100;

            most =
              if zramSwap.memoryMax == null then
                compressed
              else
                lib.min compressed (zramSwap.memoryMax / mebibyte);
          in
          most * tableEntry / page
        )
        [
          2
          16
          1024
        ]
    );
    expected =
      let
        server = [
          8
          64
          128
        ];
      in
      {
        inherit server;
        cloud = server;
        workstation = [
          8
          64
          4096
        ];
      };
  };

  testCompressesByTheAlgorithmThatItsBenchmarkMeasured = {
    expr = onEachRole (config: config.zramSwap.algorithm);
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: "zstd");
  };
}

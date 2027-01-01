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
  compression = config: {
    beforeTheDisk = config.boot.zswap.enable;
    inTheRam = config.zramSwap.enable;
    onADisk = config.swapDevices != [ ] || config.zramSwap.writebackDevice != null;
  };

  ofAWorkstation =
    hibernation:
    compression (machine { host = workstation { inherit hibernation; }; }).config;

  mebibyte = 1024 * 1024;

  tenPages = 10 * 4096;

  bytesForTenPages = 192;
in
{
  testCompressesBeforeTheSwapFile = {
    expr = ofAWorkstation true;
    expected = {
      beforeTheDisk = true;
      inTheRam = false;
      onADisk = true;
    };
  };

  testCompressesInTheRamWithoutASwapFile = {
    expr = ofAWorkstation false;
    expected = {
      beforeTheDisk = false;
      inTheRam = true;
      onADisk = false;
    };
  };

  testCompressesInTheRamOfEveryServer = {
    expr = removeAttrs (onEachRole compression) [ "workstation" ];
    expected =
      let
        server = {
          beforeTheDisk = false;
          inTheRam = true;
          onADisk = false;
        };
      in
      {
        inherit server;
        cloud = server;
      };
  };

  testKeepsTheTablesOfTheCompressionSmallOnAnyServer = {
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
          most * bytesForTenPages / tenPages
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
          9
          76
          76
        ];
      in
      {
        inherit server;
        cloud = server;
        workstation = [
          9
          76
          4915
        ];
      };
  };

  testEndsTheThrashingOfAServerOnceOnlyTheLastSecondIsLeft = {
    expr = onEachRole (config: config.systemd.tmpfiles.settings.memory or null);
    expected =
      let
        server."/sys/kernel/mm/lru_gen/min_ttl_ms".w = {
          age = "-";
          argument = "1000";
          group = "-";
          mode = "-";
          type = "w";
          user = "-";
        };
      in
      {
        inherit server;
        cloud = server;
        workstation = null;
      };
  };

  testRunsNoSecondKillerThatWatchesNothing = {
    expr = onEachRole (config: config.systemd.oomd.enable);
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: false);
  };

  testCompressesByTheAlgorithmThatItsBenchmarkMeasured = {
    expr = onEachRole (config: config.zramSwap.algorithm);
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: "zstd");
  };
}

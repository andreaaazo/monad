# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ machine, workstation, ... }:
let
  tuning =
    wifi:
    removeAttrs
      (machine { host = workstation { inherit wifi; }; })
      .config.networking.wireless.iwd.settings
      [ "General" ];
in
{
  testKeepsTheWifiAwakeAndSearchingWhenFast = {
    expr = tuning "fast";
    expected = {
      DriverQuirks.PowerSaveDisable = "*";
      Scan.MaximumPeriodicScanInterval = 60;
    };
  };

  testLeavesTheWifiToItsDefaultsWhenSaving = {
    expr = tuning "saving";
    expected = { };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ machine, workstation, ... }:
let
  settings =
    battery:
    (machine { host = workstation { inherit battery; }; })
    .config.services.tlp.settings;
in
{
  testFollowsTheChargerWithABattery = {
    expr = (settings true).TLP_AUTO_SWITCH;
    expected = 1;
  };

  testNeverSwitchesWithoutABattery = {
    expr = (settings false).TLP_AUTO_SWITCH;
    expected = 0;
  };

  testKeepsTheRegistersOfTheProcessorClosed = {
    expr = (machine { }).config.hardware.cpu.x86.msr.enable;
    expected = false;
  };
}

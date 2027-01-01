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
  fastConnectable =
    bluetooth:
    (machine { host = workstation { inherit bluetooth; }; })
    .config.hardware.bluetooth.settings.General.FastConnectable;
in
{
  testKeepsThePairingsOfAWorkstation = {
    expr = onEachRole (
      config: lib.elem "/var/lib/bluetooth" config.monad.persistence.directories
    );
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testRunsOnAWorkstationWhoseReportListsNoAdapter = {
    expr = onEachRole (config: config.hardware.bluetooth.enable);
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testListensOftenWhenFast = {
    expr = fastConnectable "fast";
    expected = true;
  };

  testListensSeldomWhenSaving = {
    expr = fastConnectable "saving";
    expected = false;
  };
}

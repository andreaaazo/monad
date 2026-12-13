# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ machine, workstation, ... }:
let
  fastConnectable =
    bluetooth:
    (machine { host = workstation { inherit bluetooth; }; })
    .config.hardware.bluetooth.settings.General.FastConnectable;
in
{
  testListensOftenWhenFast = {
    expr = fastConnectable "fast";
    expected = true;
  };

  testListensSeldomWhenSaving = {
    expr = fastConnectable "saving";
    expected = false;
  };
}

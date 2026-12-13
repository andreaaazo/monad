# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  machine,
  workstation,
  ...
}:
{
  testInstallsTheChosenCompositor = {
    expr =
      (machine { host = workstation { desktop = "hyprland"; }; })
      .config.programs.hyprland.enable;
    expected = true;
  };

  testRefusesAnUnknownCompositor = {
    expr = evaluate { host = workstation { desktop = "gnome"; }; };
    expectedError.msg = "monad.host.role.workstation.desktop' is not of type";
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  onEachRole,
  workstation,
  ...
}:
{
  testRefusesALayoutThatCannotBeAName = {
    expr = evaluate { host = workstation { keyboard.layout = "ch-de"; }; };
    expectedError.msg = "monad.host.role.workstation.keyboard.layout' is not of type";
  };

  testTypesOnATextConsoleAsAtTheStart = {
    expr = onEachRole (config: {
      keys = lib.getName config.console.keyMap;
      same =
        toString config.environment.etc."vconsole.conf".source
        == toString config.boot.initrd.systemd.contents."/etc/vconsole.conf".source;
    });
    expected =
      let
        asAUsKeyboard = {
          keys = "us";
          same = true;
        };
      in
      {
        cloud = asAUsKeyboard;
        server = asAUsKeyboard;
        workstation = {
          keys = "xkb-console-keymap";
          same = true;
        };
      };
  };
}

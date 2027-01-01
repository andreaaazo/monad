# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  workstation,
  ...
}:
{
  testRefusesALayoutThatCannotBeAName = {
    expr = evaluate { host = workstation { keyboard.layout = "ch-de"; }; };
    expectedError.msg = "monad.host.role.workstation.keyboard.layout' is not of type";
  };

  testTypesThePassphraseOfTheDiskInTheLayoutOfTheHost = {
    expr =
      let
        inherit ((machine { host = workstation { keyboard.layout = "ch"; }; }).config)
          boot
          console
          ;
      in
      lib.match "KEYMAP=.* -layout '([^']*)' .*" (
        lib.replaceStrings
          [ "${console.keyMap}" ]
          [ (console.keyMap.buildCommand or console.keyMap) ]
          boot.initrd.systemd.contents."/etc/vconsole.conf".source.text
      );
    expected = [ "ch" ];
  };
}

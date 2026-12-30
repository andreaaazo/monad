# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ pkgs }:
let
  steps = builtins.toFile "steps.py" ''
    from typing import TYPE_CHECKING

    if TYPE_CHECKING:
        from test_driver.machine import QemuMachine


    def begin(machine: QemuMachine) -> None:
        machine.start()
  '';

  calls =
    call:
    builtins.toFile "calls.py" ''
      from typing import TYPE_CHECKING

      from steps import begin

      if TYPE_CHECKING:
          from test_driver.machine import QemuMachine


      def main(machine: QemuMachine) -> None:
          ${call}
    '';

  modules =
    call:
    pkgs.python3Packages.callPackage ./python.nix { } [
      steps
      (calls call)
    ];

  refused = call: pkgs.testers.testBuildFailure (modules call);
in
pkgs.runCommand "test-python" { } ''
  test -e ${modules "begin(machine)"}/${pkgs.python3.sitePackages}/steps.py
  grep --fixed-strings 'Expected `QemuMachine`, found `Literal[1]`' \
    ${refused "begin(1)"}/testBuildFailure.log
  grep --fixed-strings '`QemuMachine` has no attribute `begin`' \
    ${refused "machine.begin()"}/testBuildFailure.log
  touch "$out"
''

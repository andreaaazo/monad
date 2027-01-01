# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  checkOf =
    timeZone:
    lib.head
      (import ./identity.nix {
        config = {
          environment.etc.zoneinfo.source = "${pkgs.tzdata}/share/zoneinfo";
          monad.host = { inherit timeZone; };
        };
        inherit lib pkgs;
      }).system.checks;
in
pkgs.runCommand "test-time-zone" { } ''
  test -e ${checkOf "Europe/Zurich"}
  ${lib.concatMapStrings
    (timeZone: ''
      grep --fixed-strings 'monad.host.timeZone is ${timeZone}, which is not in the tz database.' \
        ${pkgs.testers.testBuildFailure (checkOf timeZone)}/testBuildFailure.log
    '')
    [
      "America/Argentina"
      "Europe/Zurigo"
    ]
  }
  touch "$out"
''

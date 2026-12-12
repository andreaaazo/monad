# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  inherit (config.monad.host) timeZone;
in
{
  networking.hostName = config.monad.host.name;
  system.stateVersion = config.monad.host.stateVersion;
  time.timeZone = timeZone;

  system.checks = [
    (pkgs.runCommandLocal "time-zone-exists" { } ''
      if [[ ! -f ${config.environment.etc.zoneinfo.source}/${lib.escapeShellArg timeZone} ]]; then
        echo ${lib.escapeShellArg "monad.host.timeZone is ${timeZone}, which is not in the tz database."} >&2
        exit 1
      fi
      touch "$out"
    '')
  ];
}

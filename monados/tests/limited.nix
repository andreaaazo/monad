# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
test:
let
  inherit (test) driver;

  limit = test.config.globalTimeout - 10;
in
(pkgs.writeShellApplication {
  name = "nixos-test-driver";
  passthru = driver.passthru // {
    inherit limit;
  };
  text = ''
    set -o monitor
    ${lib.getExe' pkgs.coreutils "timeout"} --foreground --kill-after=10 --signal=INT --verbose \
      ${toString limit} ${lib.getExe driver} "$@" &
    trap 'kill -KILL -- "-$!" 2>/dev/null || true' EXIT
    wait "$!"
  '';
}).overrideAttrs
  { inherit (driver) name; }

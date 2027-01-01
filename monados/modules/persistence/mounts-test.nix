# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  server,
}:
let
  inherit (server.boot.initrd.systemd) managerEnvironment package;
in
pkgs.runCommand "test-persistence-mounts" { } ''
  for name in ${toString (lib.filter (lib.hasPrefix "SYSTEMD_") (lib.attrNames managerEnvironment))}; do
    if ! grep --quiet --fixed-strings --null-data --line-regexp -- "$name" ${package}/lib/systemd/libsystemd-core-*.so; then
      echo "modules/persistence/etc.nix: systemd ${package.version} does not read $name, so each start waits for its mounts again"
      exit 1
    fi
  done
  touch "$out"
''

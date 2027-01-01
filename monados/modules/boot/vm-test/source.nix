# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
lib.fileset.toSource {
  root = ../../../.;
  fileset = lib.fileset.unions [
    ../../../contracts
    ../../../core
    ../../../flake-modules
    ../../../flake.lock
    ../../../flake.nix
    ../../../modules
    ../../../roles
    ../../../tests/limited.nix
    ../../../tests/without-a-role.nix
  ];
}

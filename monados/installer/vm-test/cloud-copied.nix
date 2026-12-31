# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
lib.fileset.unions [
  ../../contracts
  ../../core
  ../../flake-modules
  ../../flake.lock
  ../../flake.nix
  ../../installer/iso
  ../../installer/memory
  ../../installer/program
  ../../modules
  ../../roles
  ../../template
]

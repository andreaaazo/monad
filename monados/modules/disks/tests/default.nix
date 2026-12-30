# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }@arguments:
let
  described = arguments // import ./hosts.nix arguments;
in
lib.foldl' lib.attrsets.unionOfDisjoint { } (
  map (topic: import topic described) [
    ./bulk.nix
    ./declared.nix
    ./format.nix
    ./layout-file.nix
    ./slower.nix
    ./start.nix
    ./upkeep.nix
    ./virtual.nix
    ./workstation.nix
  ]
)

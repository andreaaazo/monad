# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }@arguments:
let
  described = arguments // import ./hosts.nix arguments;

  topics = lib.subtractLists [ "default.nix" "hosts.nix" ] (
    lib.attrNames (builtins.readDir ./.)
  );
in
lib.foldl' lib.attrsets.unionOfDisjoint { } (
  map (topic: import (./. + "/${topic}") described) topics
)

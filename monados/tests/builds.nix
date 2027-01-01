# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ builds, lib }:
let
  longest = [
    "test-monad-folder"
    "test-seal"
    "test-monad-disks"
    "test-installer"
    "test-monad-guard"
    "cloud"
  ];

  names = lib.attrNames builds;
in
map (name: {
  inherit name;
  inherit (builds.${name}) fault file;
}) (lib.intersectLists names longest ++ lib.subtractLists longest names)

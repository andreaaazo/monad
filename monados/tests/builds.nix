# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ builds, lib }:
let
  longest = [
    "test-monad-disks"
    "test-seal"
    "test-installer"
    "test-monad-guard"
    "test-monad-folder"
    "cloud"
  ];

  names = lib.attrNames builds;

  told =
    name:
    let
      fault = builtins.tryEval builds.${name}.fault;
    in
    "${name}: ${
      if fault.success then fault.value else "it does not say its fault"
    }";
in
map told (lib.intersectLists names longest ++ lib.subtractLists longest names)

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  installed = lib.fileset.fromSource (
    lib.cleanSourceWith {
      src = ../../.;
      filter =
        path: _type:
        !(
          lib.elem (baseNameOf path) [
            "benchmark"
            "tests"
            "tests.nix"
          ]
          || lib.hasSuffix "-test" path
          || lib.hasSuffix "-test.nix" path
        );
    }
  );
in
lib.fileset.unions [
  ../../flake-modules
  ../../flake.lock
  ../../flake.nix
  ../../scripts/copy
  ../../scripts/folder.bash
  ../../scripts/frame.bash
  ../../scripts/pinned.bash
  (lib.fileset.intersection installed (
    lib.fileset.unions [
      ../../contracts
      ../../core
      ../../modules
      ../../roles
    ]
  ))
]

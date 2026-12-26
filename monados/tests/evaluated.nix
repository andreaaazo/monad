# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

flake:
let
  tests = flake.outputs.legacyPackages.x86_64-linux;

  folders = { inherit (tests) test-host test-slice; };

  derivations = builtins.mapAttrs (
    _: test:
    if test.type or null == "derivation" then
      test
    else
      throw "this test is not a derivation"
  );
in
derivations (removeAttrs tests (builtins.attrNames folders))
// builtins.mapAttrs (_: folder: derivations folder.entries) folders

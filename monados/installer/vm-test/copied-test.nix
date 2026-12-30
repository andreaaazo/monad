# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  inherit (lib.path) removePrefix;

  copied = map (removePrefix ../../.) (
    lib.fileset.toList (import ./copied.nix { inherit lib; })
  );

  ofATest =
    path:
    lib.match "(.*/(benchmark|tests|[^/]+-test)/.*|.*[/-]tests?\\.nix)" path
    != null;
in
{
  testTheInstalledCopyHoldsNoTestInNixOrInAMachine = {
    expr = lib.filter ofATest copied;
    expected = [
      "./flake-modules/tests.nix"
      "./flake-modules/vm-tests.nix"
    ];
  };

  testTheInstalledCopyHoldsWhatAHostImports = {
    expr = lib.subtractLists copied [
      "./contracts/host/default.nix"
      "./core/default.nix"
      "./modules/disks/program/go.mod"
      "./roles/default.nix"
    ];
    expected = [ ];
  };
}

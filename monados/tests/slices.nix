# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  inherit (lib.types) anything lazyAttrsOf nullOr;

  inherit
    (lib.evalModules {
      modules = [
        ../modules
        {
          _file = toString ./slices.nix;
          _module.freeformType = lazyAttrsOf (nullOr anything);
          environment.corePackages = [ "of NixOS" ];
        }
      ];
    })
    config
    ;
in
{
  testSetNothingWhenOff = {
    expr = lib.filterAttrs (_: setting: setting != null) (
      removeAttrs config [ "monad" ]
    );
    expected.environment.corePackages = [ "of NixOS" ];
  };
}

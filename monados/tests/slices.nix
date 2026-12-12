# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  inherit
    (lib.evalModules {
      modules = [
        ../modules
        {
          _file = toString ./slices.nix;
          _module.freeformType = with lib.types; lazyAttrsOf (nullOr anything);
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
    expected = { };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  reference,
  server,
  sources,
  ...
}:
let
  inherit (reference) config pkgs;

  inherit (config.home-manager.users.${config.monad.users.name}) home;

  closure = import ./closure.nix { inherit lib pkgs sources; };
in
{
  isoImage.storeContents =
    closure [
      reference
      server
    ]
    ++ map (built: built.inputDerivation) (
      home.checks
      ++ lib.filter lib.isDerivation (
        lib.catAttrs "source" (
          lib.filter (file: file.enable) (lib.attrValues home.file)
        )
      )
    );

  nix.settings = {
    substitute = true;
    substituters = lib.mkForce [ ];
  };
}

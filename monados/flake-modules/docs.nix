# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, inputs, ... }: {
  perSystem =
    { pkgs, ... }:
    let
      machine = inputs.nixpkgs.lib.nixosSystem {
        modules = [
          config.flake.nixosModules.default
          {
            _file = toString ./docs.nix;
            _module.check = false;
          }
        ];
      };
    in
    {
      packages.docs = pkgs.callPackage ../docs { inherit (machine) options; };
    };
}

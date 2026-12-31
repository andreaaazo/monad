# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }: {
  testGivesAnOwnerTheirMachinesAndTheirIsoAlone = {
    expr = lib.mapAttrs (_: lib.attrNames) (
      (import ../template/flake.nix).outputs { monad = inputs.self; }
    );
    expected = {
      nixosConfigurations = [ ];
      packages = [ "x86_64-linux" ];
    };
  };

  testNamesAnIsoForEachHostOfTheFolder = {
    expr = lib.attrNames (inputs.self.lib.machines ../.).packages.x86_64-linux;
    expected = [
      "iso"
      "iso-lando"
      "iso-r2d2"
      "iso-vader"
    ];
  };
}

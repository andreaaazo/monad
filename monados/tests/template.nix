# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }: {
  testGivesAnOwnerTheirMachinesAndWhatWorksOnThemAlone = {
    expr = lib.mapAttrs (_: lib.attrNames) (
      (import ../template/flake.nix).outputs { monad = inputs.self; }
    );
    expected = {
      apps = [ "x86_64-linux" ];
      lib = [
        "copy"
        "inMemory"
        "secrets"
      ];
      nixosConfigurations = [ ];
      packages = [ "x86_64-linux" ];
    };
  };

  testNamesAnIsoForEachHostOfTheFolder = {
    expr = lib.attrNames (inputs.self.lib.machines ../.).packages.x86_64-linux;
    expected = [
      "cloud"
      "iso"
      "iso-lando"
      "iso-r2d2"
      "iso-vader"
    ];
  };
}

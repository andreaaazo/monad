# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }: {
  testGivesAnOwnerTheirMachinesAndWhatWorksOnThemAlone = {
    expr = lib.attrNames (
      (import ../template/flake.nix).outputs { monad = inputs.self; }
    );
    expected = [
      "lib"
      "nixosConfigurations"
      "packages"
    ];
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }: {
  testGivesAnOwnerTheirMachinesAndSecretsAlone = {
    expr = lib.attrNames (
      (import ../template/flake.nix).outputs { monad = inputs.self; }
    );
    expected = [
      "apps"
      "lib"
      "nixosConfigurations"
    ];
  };
}

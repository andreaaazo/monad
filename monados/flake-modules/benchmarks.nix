# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, ... }: {
  perSystem =
    { pkgs, ... }:
    let
      benchmark =
        test:
        (pkgs.testers.runNixOSTest {
          imports = [ test ];
          _module.args = { inherit (config.flake.nixosModules) slices; };
        }).driver;
    in
    {
      packages = {
        benchmark-disks = benchmark ../modules/disks/benchmark/machines.nix;
        benchmark-wifi = benchmark ../modules/network/benchmark/machines.nix;
      };
    };
}

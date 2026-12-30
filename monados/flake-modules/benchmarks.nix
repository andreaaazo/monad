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
          _module.args = {
            inherit (config.flake.nixosModules) slices;
            module = config.flake.nixosModules.default;
          };
          defaults.documentation.enable = false;
          extraPythonPackages = python: [
            (python.callPackage ../tests/python.nix { } [ ../benchmarks/history.py ])
          ];
        }).driver;
    in
    {
      legacyPackages = {
        benchmark-audio = benchmark ../modules/audio/benchmark/machines.nix;
        benchmark-boot = benchmark ../modules/boot/benchmark/machines.nix;
        benchmark-disks = benchmark ../modules/disks/benchmark/machines.nix;
        benchmark-disks-server = benchmark ../modules/disks/benchmark/server.nix;
        benchmark-memory = benchmark ../modules/memory/benchmark/machines.nix;
        benchmark-network = benchmark ../modules/network/benchmark/machines.nix;
        benchmark-server = benchmark ../roles/benchmark/machines.nix;
      };
    };
}

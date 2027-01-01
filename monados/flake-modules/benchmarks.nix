# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  perSystem =
    { pkgs, ... }:
    let
      limited = import ../tests/limited.nix { inherit lib pkgs; };

      benchmark =
        test:
        limited (
          pkgs.testers.runNixOSTest {
            imports = [ test ];
            _module.args = {
              inherit (config.flake.nixosModules) slices;
              module = config.flake.nixosModules.default;
              ruler = (import ../benchmarks/ruler.nix { inherit lib; }).hashes;
            };
            defaults.documentation.enable = false;
            extraPythonPackages = python: [
              (python.callPackage ../tests/python.nix { } [ ../benchmarks/history.py ])
            ];
          }
        );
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

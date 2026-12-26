# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  offline,
  ...
}:
{
  perSystem =
    { pkgs, self', ... }:
    let
      driver =
        arguments: test:
        (pkgs.testers.runNixOSTest {
          imports = [ test ];
          _module.args = arguments;
          defaults.documentation.enable = false;
        }).driver;

      slice = driver { inherit (config.flake.nixosModules) slices; };
    in
    {
      packages = {
        test-host = pkgs.linkFarm "test-host" (
          lib.mapAttrs (
            _: host: driver { inherit host; } ../core/vm-test/machines.nix
          ) config.flake.nixosConfigurations
        );

        test-slice = pkgs.linkFarm "test-slice" {
          boot = slice ../modules/boot/vm-test/machines.nix;
          boot-parts = slice ../modules/boot/vm-test/parts.nix;
          boot-server = slice ../modules/boot/vm-test/server.nix;
          disks = slice ../modules/disks/vm-test/machines.nix;
          disks-grown = slice ../modules/disks/vm-test/grown.nix;
          disks-halves = slice ../modules/disks/vm-test/halves.nix;
          disks-joined = slice ../modules/disks/vm-test/joined.nix;
          disks-partner = slice ../modules/disks/vm-test/partner.nix;
          disks-scrubbed = slice ../modules/disks/vm-test/scrubbed.nix;
          disks-server = slice ../modules/disks/vm-test/server.nix;
          disks-spares = slice ../modules/disks/vm-test/spares.nix;
          home = slice ../modules/home/vm-test/machines.nix;
          installer-workstation = driver (
            offline // { inherit (self'.packages) installer; }
          ) ../installer/vm-test/workstation.nix;
          network = slice ../modules/network/vm-test/machines.nix;
          persistence = slice ../modules/persistence/vm-test/machines.nix;
          power = slice ../modules/power/vm-test/machines.nix;
          secrets = slice ../modules/secrets/vm-test/machines.nix;
          ssh = slice ../modules/ssh/vm-test/machines.nix;
          update-running = slice ../modules/boot/vm-test/running.nix;
          update-shut-out = slice ../modules/boot/vm-test/shut-out.nix;
        };
      };
    };
}

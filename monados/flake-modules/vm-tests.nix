# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  inMemory,
  lib,
  offline,
  ...
}:
{
  perSystem =
    { pkgs, self', ... }:
    let
      limited = import ../tests/limited.nix { inherit lib pkgs; };

      driver =
        arguments: test:
        limited (
          pkgs.testers.runNixOSTest {
            imports = [ test ];
            _module.args = arguments;
            defaults.documentation.enable = false;
          }
        );

      choose = test: ''
        import os
        {
        ${lib.concatStrings (
          lib.mapAttrsToList (name: call: ''
            "${name}": lambda: ${call},
          '') test.passthru.pieces
        )}
        }[os.environ.get("PIECE", "${test.name}")]()
      '';

      slice = driver {
        inherit choose;
        inherit (config.flake.nixosModules) slices;
        inherit (offline) sources;
        module = config.flake.nixosModules.default;
      };

      cloud =
        bios:
        driver {
          inherit bios choose inMemory;
          inherit (offline) sources;
          inherit (self'.packages) cloud;
          reference = offline.cloud;
        } ../installer/vm-test/cloud.nix;

      server =
        bios:
        driver (
          offline
          // {
            inherit bios choose;
            inherit (self'.packages) installer;
            inherit (config.flake.nixosModules) slices;
          }
        ) ../installer/vm-test/server.nix;

      tests = self'.legacyPackages.test-slice.entries;

      pieces =
        test:
        lib.mapAttrs (
          name: _:
          pkgs.runCommand name
            {
              inherit (test) passthru;
              nativeBuildInputs = [ pkgs.makeWrapper ];
            }
            "makeWrapper ${lib.getExe test} $out/bin/nixos-test-driver --set PIECE ${name}"
        ) test.pieces;
    in
    {
      legacyPackages = {
        test-host = pkgs.linkFarm "test-host" (
          lib.mapAttrs (
            _: host: driver { inherit host; } ../core/vm-test/machines.nix
          ) config.flake.nixosConfigurations
        );

        test-slice = pkgs.linkFarm "test-slice" {
          boot = slice ../modules/boot/vm-test/machines.nix;
          inherit (pieces tests.boot-server) boot-each-disk boot-halves;
          boot-parts = slice ../modules/boot/vm-test/parts.nix;
          boot-server = slice ../modules/boot/vm-test/server.nix;
          boot-splash = slice ../modules/boot/vm-test/splash.nix;
          clock = slice ../modules/network/vm-test/clock.nix;
          cloud-bios = cloud true;
          inherit (pieces tests.cloud-bios) cloud-mended;
          cloud-uefi = cloud false;
          desktop = slice ../modules/desktop/vm-test/machines.nix;
          disks = slice ../modules/disks/vm-test/machines.nix;
          inherit (pieces tests.disks) disks-cleared;
          inherit (pieces tests.disks-read) disks-closed;
          inherit (pieces tests.disks-server) disks-corrupted;
          disks-grown = slice ../modules/disks/vm-test/grown.nix;
          disks-halves = slice ../modules/disks/vm-test/halves.nix;
          disks-joined = slice ../modules/disks/vm-test/joined.nix;
          disks-mute = slice ../modules/disks/vm-test/mute.nix;
          disks-partner = slice ../modules/disks/vm-test/partner.nix;
          inherit (pieces tests.disks-partner) disks-promoted;
          disks-read = slice ../modules/disks/vm-test/read.nix;
          disks-scrubbed = slice ../modules/disks/vm-test/scrubbed.nix;
          disks-server = slice ../modules/disks/vm-test/server.nix;
          inherit (pieces tests.disks-spares) disks-places;
          disks-spares = slice ../modules/disks/vm-test/spares.nix;
          disks-stick = slice ../modules/disks/vm-test/stick.nix;
          disks-true-keys = slice ../modules/disks/vm-test/true-keys.nix;
          folder = slice ../modules/folder/vm-test/machines.nix;
          folder-carry = slice ../modules/folder/vm-test/carry.nix;
          folder-let-in = slice ../modules/folder/vm-test/let-in.nix;
          folder-meet = slice ../modules/folder/vm-test/meet.nix;
          folder-put-out = slice ../modules/folder/vm-test/put-out.nix;
          folder-stick = slice ../modules/folder/vm-test/stick.nix;
          folder-stories = slice ../modules/folder/vm-test/stories.nix;
          inherit (pieces tests.folder-stories) folder-stories-more;
          health = slice ../modules/health/vm-test/machines.nix;
          home = slice ../modules/home/vm-test/machines.nix;
          installer-bios = server true;
          inherit (pieces tests.installer-server)
            installer-cut
            installer-cut-start
            installer-repair
            ;
          installer-server = server false;
          installer-workstation = driver (
            offline // { inherit (self'.packages) installer; }
          ) ../installer/vm-test/workstation.nix;
          network = slice ../modules/network/vm-test/machines.nix;
          persistence = slice ../modules/persistence/vm-test/machines.nix;
          power = slice ../modules/power/vm-test/machines.nix;
          secrets = slice ../modules/secrets/vm-test/machines.nix;
          server-wide = slice ../modules/boot/vm-test/wide.nix;
          ssh = slice ../modules/ssh/vm-test/machines.nix;
          update-cloud = slice ../modules/boot/vm-test/cloud.nix;
          inherit (pieces tests.update-cloud) update-cloud-faults;
          inherit (pieces tests.update-remote) update-alone update-cut;
          inherit (pieces tests.update-running) update-hung;
          inherit (pieces tests.update-shut-out) update-restarted;
          update-remote = slice ../modules/boot/vm-test/remote.nix;
          update-running = slice ../modules/boot/vm-test/running.nix;
          update-shut-out = slice ../modules/boot/vm-test/shut-out.nix;
        };
      };
    };
}

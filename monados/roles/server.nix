# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.host.role.server or null;
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          server = lib.mkOption {
            description = ''
              Server at home, whole with these settings alone, whatever its hardware. Its network is a cable: most cards and USB adapters for Wi-Fi, Bluetooth, sound or TV that ask for a firmware do not work. A service is a slice of `modules/`, which this role turns on in `roles/server.nix`; its data go in `monad.disks.data`. The example to copy is `hosts/r2d2/host.nix`, without its `placeholder`.

              What it costs beside a plain NixOS whose disks have the same encryption and copies, by `docs/benchmarks/`; each "up to" is the worst of the runs until December 2026, rounded:

              - The programs are written up to 60% slower: they take half the space.
              - The programs are read up to 40% slower, a large file up to 15%; small reads and writes are up to 20% fewer in a second, small writes, each synced, up to 60%, and a small read alone waits up to twice as long; the processor works up to twice as much for the disks: a damaged block is repaired from its copy, and a disk joins with no new format.
              - A large file is written up to 75% slower: no block is left half written.
              - A name looked up after a silence takes 82 ms, not 35: nobody on the network reads it.
              - A clock an hour off is right after 5 seconds, not 0.3: nobody on the network can move it.

              At rest about 120 MiB more of memory stay in use, for the layers of the disks, the clock and what guards the start: on eight disks, beside a NixOS with SSH alone and no encryption.
            '';
            type = lib.types.submodule {
              options = {
                disks = lib.mkOption { inherit (options.monad.disks.server) type description; };
                repository = lib.mkOption {
                  inherit (options.monad.nix.origin) type description;
                };
                user = import ./user.nix { inherit config lib options; };
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = lib.mkMerge [
      (import ./base.nix {
        inherit config;
        role = cfg;
      })
      {
        boot.server.menu = 2;
        disks.server = cfg.disks;
        firmware = {
          enable = true;
          server.enable = true;
        };
        network.clients = "wired";
        power.server.enable = true;
      }
    ];
  };
}

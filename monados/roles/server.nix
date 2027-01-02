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
              Server at home, whole with `disks` and `monad.host.user` alone, whatever its hardware. Its network is a cable: no card or USB adapter for Wi-Fi or TV works, nor most for Bluetooth or sound that ask for a firmware. A service is a slice of `modules/`, which this role turns on in `roles/server.nix`; its data go in `monad.disks.data`. The example to copy is `hosts/r2d2/host.nix`, without its `placeholder`.

              What it costs, and what each cost pays for. How much is in `docs/benchmarks/`: a page shows one run of its benchmark, not the worst.

              Beside a plain NixOS whose disks have the same encryption and copies (`disks-server.md`):

              - Programs are written slower: they take less space.
              - Programs and large files are read slower, small reads and writes are fewer in a second, a small read alone waits longer, and the processor works more for the disks: a damaged block is repaired from its copy, and a disk joins with no new format.
              - Large files are written slower: no block is left half written.

              Beside a plain NixOS (`network.md`):

              - A name looked up after a silence takes longer: nobody on the network reads it.
              - A clock that is an hour off takes longer to be right, hours when it went wrong while the server ran: no time server alone can move it, and whoever passes for two moves it slowly once the server runs.

              At rest, a server of eight disks keeps more memory in use than a NixOS with SSH alone on one disk, with no encryption and no copy (`server.md`): it holds the layers of the disks, the clock and what guards the start.
            '';
            type = lib.types.submodule {
              options = {
                disks = lib.mkOption { inherit (options.monad.disks.server) type description; };
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = lib.mkMerge [
      (import ./base.nix { inherit config; })
      {
        boot.server.menu = 2;
        disks.server = cfg.disks;
        firmware = {
          enable = true;
          server.enable = true;
        };
        network.clients = "wired";
        power.server.enable = true;
        ssh.keepsMemory = true;
      }
    ];
  };
}

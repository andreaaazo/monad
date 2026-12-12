# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  module,
  nixosSystem,
}:
let
  example = import ./host.nix;

  machine =
    {
      host ? example,
      cpus ? [ { features = [ "aes" ]; } ],
      memoryBytes ? 1073741824,
      hardware ? { },
      settings ? { },
    }:
    nixosSystem {
      modules = [
        module
        {
          _file = toString ./default.nix;
          monad.host = {
            name = "example";
            facter = builtins.toFile "facter.json" (
              builtins.toJSON {
                version = 1;
                system = "x86_64-linux";
                hardware = {
                  cpu = cpus;
                  memory = [
                    {
                      resources = [
                        {
                          type = "phys_mem";
                          range = memoryBytes;
                        }
                      ];
                    }
                  ];
                }
                // hardware;
              }
            );
          };
        }
        {
          _file = toString ./host.nix;
          monad.host = host;
        }
        settings
      ];
    };

  arguments = {
    inherit example lib machine;

    workstation =
      changes: lib.recursiveUpdate example { role.workstation = changes; };

    evaluate = changes: (machine changes).config.system.build.toplevel.type;
  };
in
{
  boot = import ../modules/boot/tests.nix arguments;
  contract = import ../contracts/host/tests.nix arguments;
  disks = import ../modules/disks/tests.nix arguments;
  persistence = import ../modules/persistence/tests.nix arguments;
  roles = import ../roles/tests.nix arguments;
  slices = import ./slices.nix arguments;
  users = import ../modules/users/tests.nix arguments;
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  module,
  nixosSystem,
}:
{
  host ? import ./host.nix,
  person ? import ./person.nix,
  cpus ? [ { features = [ "aes" ]; } ],
  memoryBytes ? 1073741824,
  hardware ? { },
  virtualisation ? null,
  settings ? { },
}:
nixosSystem {
  modules = [
    module
    {
      _file = toString ./machine.nix;
      monad.host = {
        name = "example";
        recipient = null;
        facter = builtins.toFile "facter.json" (
          builtins.toJSON (
            {
              version = 1;
              system = "x86_64-linux";
              hardware = {
                cpu = cpus;
                graphics_card = [
                  {
                    vendor.hex = "1002";
                    device.value = 29631;
                  }
                ];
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
            // lib.optionalAttrs (virtualisation != null) { inherit virtualisation; }
          )
        );
      };
    }
    {
      _file = toString ./host.nix;
      monad.host = host;
    }
    {
      _file = toString ./person.nix;
      monad.people.alice = person;
    }
    settings
  ];
}

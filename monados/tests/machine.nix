# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  module,
  nixosSystem,
}:
let
  usual = lib.importJSON ./facter.json;
in
{
  host ? import ./host.nix,
  person ? import ./person.nix,
  cpus ? usual.hardware.cpu,
  memoryBytes ? null,
  hardware ? { },
  virtualisation ? null,
  settings ? { },
}:
let
  report =
    usual
    // {
      hardware =
        usual.hardware
        // {
          cpu = cpus;
        }
        // lib.optionalAttrs (memoryBytes != null) {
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
    // lib.optionalAttrs (virtualisation != null) { inherit virtualisation; };
in
nixosSystem {
  modules = [
    module
    {
      _file = toString ./machine.nix;
      monad.host = {
        name = "example";
        recipient = null;
        facter =
          if report == usual then
            ./facter.json
          else
            builtins.toFile "facter.json" (builtins.toJSON report);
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

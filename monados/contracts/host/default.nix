# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  report = builtins.readFile config.monad.host.facter;
in
{
  options.monad.host = lib.mkOption {
    description = "Data of the host, from its folder in `hosts/`.";
    type = lib.types.submodule {
      options = {
        name = lib.mkOption {
          type = lib.types.uniq lib.types.str;
          description = "Host name: the name of its folder.";
        };
        stateVersion = lib.mkOption {
          type = lib.types.str;
          description = "NixOS release of the first install. Never change it.";
        };
        timeZone = lib.mkOption {
          type = lib.types.strMatching "UTC|[A-Z][A-Za-z_]+(/[A-Z][A-Za-z_-]+)+";
          description = "Time zone of the host, as named in the tz database.";
          example = "Europe/Zurich";
        };
        facter = lib.mkOption {
          type = lib.types.uniq lib.types.path;
          description = "Path of `facter.json`, the nixos-facter report of the host.";
        };
        role = lib.mkOption {
          type = lib.types.attrTag { };
          description = "Role of the machine, with its settings. Exactly one.";
        };
      };
    };
  };

  config.assertions = [
    {
      assertion = builtins.deepSeq config.monad.host true;
      message = "The data of the host is not valid.";
    }
    {
      assertion = import ./redact.nix { inherit report; } == builtins.fromJSON report;
      message = "monad.host.facter tells this machine from another of the same model, by a serial number, a device name or its SMBIOS: filter it with contracts/host/redact.nix.";
    }
    {
      assertion = lib.versionAtLeast lib.trivial.release config.monad.host.stateVersion;
      message = "monad.host.stateVersion is ${config.monad.host.stateVersion}, newer than the pinned nixpkgs, ${lib.trivial.release}: it is the release of the first install.";
    }
  ];
}

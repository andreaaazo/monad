# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (lib.trivial) release;

  report = builtins.readFile config.monad.host.facter;
  filtered = import ./redact.nix { inherit report; };
in
{
  options.monad.host = lib.mkOption {
    description = "Data of the host, from its folder in `hosts/`.";
    type = lib.types.submodule {
      options = {
        name = lib.mkOption {
          type = lib.types.uniq (
            lib.types.strMatching "[[:alnum:]]([[:alnum:]_-]{0,61}[[:alnum:]])?"
          );
          description = "Host name: the name of its folder.";
        };
        stateVersion = lib.mkOption {
          type =
            lib.types.addCheck (lib.types.strMatching "[0-9]{2}[.](05|11)") (
              lib.versionAtLeast release
            )
            // {
              description = "NixOS release not newer than the pinned nixpkgs, ${release}";
            };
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
        placeholder = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Whether the data of this host are invented, to be evaluated and started in a virtual machine only: the installer refuses it. Remove it once every value is the one of a real machine.";
        };
        recipient = lib.mkOption {
          type = lib.types.uniq (
            lib.types.nullOr lib.types.path // { emptyValue = { }; }
          );
          description = "Path of `key.pub`, the public age key that the installer writes for the machine; `null` for a machine that is never installed.";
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
      assertion =
        filtered.unknown == [ ] && filtered.public == builtins.fromJSON report;
      message = "monad.host.facter tells this machine from another of the same model, by a serial number, a name or its SMBIOS, or holds a field nobody judged: filter it with contracts/host/redact.nix.";
    }
  ];
}

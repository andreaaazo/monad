# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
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
  ];
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.host = lib.mkOption {
    description = "Facts about the machine.";
    type = lib.types.submodule {
      options = {
        name = lib.mkOption {
          type = lib.types.uniq lib.types.str;
          description = "Host name, taken from the folder name.";
        };
        stateVersion = lib.mkOption {
          type = lib.types.str;
          description = "NixOS release of the first install. Never change it afterwards.";
        };
        facter = lib.mkOption {
          type = lib.types.uniq lib.types.path;
          description = "Hardware report of nixos-facter, facter.json in the folder of the host.";
        };
        role = lib.mkOption {
          type = lib.types.attrTag { };
          description = "Role of the machine and its settings. Each role in roles/ adds itself.";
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

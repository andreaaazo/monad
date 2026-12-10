# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.host = lib.mkOption {
    description = "Facts about the machine.";
    type = lib.types.submodule {
      options = {
        name = lib.mkOption {
          type = lib.types.str;
          description = "Host name, taken from the folder name.";
        };
        system = lib.mkOption {
          type = lib.types.str;
          description = "Platform the machine runs on, e.g. x86_64-linux.";
        };
        stateVersion = lib.mkOption {
          type = lib.types.str;
          description = "NixOS release of the first install. Never change it afterwards.";
        };
        role = lib.mkOption {
          type = lib.types.enum [ ];
          description = "Role of the machine.";
        };
      };
    };
  };
}

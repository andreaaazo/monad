# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          server = lib.mkOption {
            description = "Server machine.";
            type = lib.types.submodule { };
          };
        };
      };
    };
  };
}

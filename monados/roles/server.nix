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

  person = config.monad.people.${cfg.user};
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          server = lib.mkOption {
            description = "Server.";
            type = lib.types.submodule {
              options.user = import ./user.nix { inherit config lib options; };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = {
      network = {
        enable = true;
        wifi = "saving";
      };
      persistence.enable = true;
      ssh = {
        enable = true;
        keys = person.sshKeys;
      };
      users = {
        enable = true;
        name = cfg.user;
      };
    };
  };
}

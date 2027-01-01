# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, options, ... }: {
  options.monad.people = lib.mkOption {
    type = lib.types.attrsOf (
      lib.types.submodule {
        options.placeholder = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Whether this person is invented, for the hosts that are placeholders: the installer neither offers them nor installs a host that names them, and `cloud reach` refuses them. Remove it once every value is the one of a real person.";
        };
      }
    );
    description = "Data of each person, from their folder in `people/`, whose name is their login name.";
  };

  config.assertions = [
    {
      assertion = import ./whole.nix {
        inherit lib;
        inherit (options.monad) people;
      };
      message = "The data of the people are not valid.";
    }
  ];
}

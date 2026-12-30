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
  read =
    path: value:
    (if value == { } then builtins.seq else builtins.deepSeq)
      (lib.getAttrFromPath path config.monad.people)
      true;

  readWhole = lib.mapAttrsRecursiveCond (value: value != { }) read;
in
{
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
      assertion = builtins.deepSeq (map readWhole options.monad.people.definitions) true;
      message = "The data of the people are not valid.";
    }
  ];
}

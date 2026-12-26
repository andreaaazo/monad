# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
}:
let
  inherit (options.monad.users) name;
in
lib.mkOption {
  type =
    lib.types.addCheck name.type (person: config.monad.people ? ${person})
    // {
      description = "name of a folder of people/, which holds their person.nix, written as people/luke/person.nix, a ${name.type.description}";
    };
  description = "Person who uses the machine, by the name of their folder in `people/`, which is their login name. Before the first install, change it by renaming the folder too. An installed machine refuses to switch to another name, with which nobody could log in.";
}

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
  inherit (config.monad) host people;

  login = options.monad.users.name.type;
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options = {
        repository = lib.mkOption {
          inherit (options.monad.nix.origin) type description;
        };
        user = lib.mkOption {
          type = lib.types.addCheck login (person: people ? ${person}) // {
            description = "name of a folder of people/, which holds their person.nix, written as people/luke/person.nix, a ${login.description}";
          };
          description = "Person who uses the machine, by the name of their folder in `people/`, which is their login name. Before the first install, change it by renaming the folder too. An installed machine refuses to switch to another name, with which nobody could log in.";
        };
      };
    };
  };

  config.monad = {
    boot.enable = true;
    disks.enable = true;
    memory.enable = true;
    network.enable = true;
    nix = {
      enable = true;
      origin = host.repository;
    };
    persistence.enable = true;
    secrets = {
      enable = true;
      inherit (host) recipient;
    };
    users = {
      enable = true;
      name = host.user;
    };
  };
}

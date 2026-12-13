# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.home;

  inherit (config.monad) users;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = users.enable;
        message = "monad.home sets up the home of the person who uses the machine: enable monad.users.";
      }
    ];

    home-manager = {
      useGlobalPkgs = true;
      useUserPackages = true;
      users = lib.mkIf users.enable {
        ${users.name}.home = { inherit (config.system) stateVersion; };
      };
    };

    monad.persistence.users = lib.mkIf users.enable {
      ${users.name}.directories = [ ".local/state/home-manager" ];
    };
  };
}

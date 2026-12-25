# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.users;

  file = "${config.monad.persistence.root}/passwords/${cfg.name}";
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.users reads the password hash under monad.persistence.root: enable monad.persistence.";
      }
    ];

    system.preSwitchChecks.users = import ./password.nix {
      inherit (cfg) name;
      inherit file lib;
    };

    users = {
      mutableUsers = false;
      users = {
        root.hashedPassword = "!";
        ${cfg.name} = {
          isNormalUser = true;
          uid = 1000;
          extraGroups = [ "wheel" ];
          hashedPasswordFile = file;
        };
      };
    };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.users;
in
{
  config = lib.mkIf cfg.enable {
    users = {
      mutableUsers = false;
      users = {
        root.hashedPassword = "!";
        ${cfg.name} = {
          isNormalUser = true;
          uid = 1000;
          extraGroups = [ "wheel" ];
          hashedPasswordFile = "${config.monad.persistence.root}/passwords/${cfg.name}";
        };
      };
    };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;

  inherit (config.monad) users;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = users.enable;
        message = "monad.nix gives the repository to the person who uses the machine: enable monad.users.";
      }
    ];

    systemd.tmpfiles.settings.repository = lib.mkIf users.enable {
      ${cfg.repository}.d = {
        user = users.name;
        inherit (config.users.users.${users.name}) group;
        mode = "0700";
      };
    };
  };
}

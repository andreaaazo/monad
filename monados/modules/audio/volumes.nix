# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.audio;

  inherit (config.monad) users;
in
{
  config = lib.mkIf cfg.enable {
    monad.persistence.users = lib.mkIf users.enable {
      ${users.name}.directories = [ ".local/state/wireplumber" ];
    };
  };
}

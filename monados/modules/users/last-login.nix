# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.users.enable {
    security.pam.services.login.lastlog.enable = lib.mkForce false;
  };
}

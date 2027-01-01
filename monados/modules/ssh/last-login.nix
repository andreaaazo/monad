# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.ssh.enable {
    security.pam.services.login.lastlog.enable = lib.mkForce false;
  };
}

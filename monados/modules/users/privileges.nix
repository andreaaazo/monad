# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.users;
in
{
  config = lib.mkIf cfg.enable {
    security = {
      pam.services.login.allowNullPassword = lib.mkForce false;
      sudo-rs = {
        enable = true;
        execWheelOnly = true;
      };
      wrappers = {
        mount.enable = false;
        newgrp.enable = false;
        sg.enable = false;
        su.enable = false;
        umount.enable = false;
      };
    };
  };
}

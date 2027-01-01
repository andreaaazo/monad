# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
{
  config = lib.mkIf config.monad.boot.enable {
    systemd.tmpfiles.settings.monad-switch."/run/nixos/switch-to-configuration.lock".f.mode =
      "0600";
  };
}

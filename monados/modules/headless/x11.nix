# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.headless.enable {
    security.pam.services = lib.genAttrs [ "su" "su-l" ] (_: {
      forwardXAuth = lib.mkForce false;
    });
  };
}

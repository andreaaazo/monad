# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  networking.resolvconf.enable = false;
  services.userborn.enable = true;
  time.timeZone = "UTC";
  users = {
    mutableUsers = false;
    users.root.hashedPassword = lib.mkForce null;
  };
}

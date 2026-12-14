# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  fonts.fontconfig.enable = false;
  security.sudo.enable = false;
  services.getty.autologinUser = "root";
  users.users.root.initialHashedPassword = "";
}

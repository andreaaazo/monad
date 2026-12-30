# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  uefi,
}:
pkgs.writeShellApplication {
  name = "efibootmgr";
  inheritPath = false;
  text = ''
    if [[ -d ${uefi} ]]; then
      exec ${lib.getExe pkgs.efibootmgr} "$@"
    fi
  '';
}

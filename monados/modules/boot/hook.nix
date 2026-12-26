# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  booted ? "/run/booted-system",
  lib,
  mirror,
  pkgs,
}:
pkgs.writeShellApplication {
  name = "monad-boot-hook";
  inheritPath = false;
  text = ''
    if [[ ''${NIXOS_INSTALL_BOOTLOADER:-} == 1 ]]; then
      exec ${lib.getExe mirror} "$1"
    fi
    if [[ ! -x ${booted}/sw/bin/monad-boot ]]; then
      echo "monad-boot-hook: error: nothing was written: the version that started has no monad-boot, which says what the disks may take. To write $1 with no check, type nh os boot --install-bootloader." >&2
      exit 65
    fi
    exec ${booted}/sw/bin/monad-boot confirm "$1"
  '';
}

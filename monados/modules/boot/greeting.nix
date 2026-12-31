# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  monad-boot ? "/run/current-system/sw/bin/monad-boot",
  writeShellApplication,
}:
writeShellApplication {
  name = "monad-boot-greeting";
  inheritPath = false;
  text = ''
    code=0
    ${monad-boot} stays || code=$?
    ((code == 0 || code == 65))
  '';
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  nixpkgs.overlays = [
    (_: prev: {
      syslinux = prev.runCommand "syslinux" { } ''
        mkdir --parents "$out/share"
        cp --recursive ${prev.syslinux}/share/syslinux "$out/share"
      '';
    })
  ];
}

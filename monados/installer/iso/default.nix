# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  imports = [
    ./grub.nix
    ./hardware.nix
    ./image.nix
    ./network.nix
    ./nix.nix
    ./offline.nix
    ./program.nix
    ./recovery.nix
    ./session.nix
    ./squashfs.nix
    ./syslinux.nix
  ];
}

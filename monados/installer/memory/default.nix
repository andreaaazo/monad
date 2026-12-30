# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  imports = [
    ../iso/network.nix
    ../iso/nix.nix
    ../iso/squashfs.nix
    ./hardware.nix
    ./image.nix
    ./login.nix
    ./ramdisk.nix
  ];
}

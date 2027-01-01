# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  nixpkgs.overlays = [
    (_: prev: {
      grub2 = prev.emptyDirectory;
      grub2_efi = prev.grub2.override { efiSupport = true; };
    })
  ];
}

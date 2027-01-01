# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ pkgs, ... }: {
  environment.systemPackages = [
    pkgs.btrfs-progs
    pkgs.cryptsetup
    pkgs.kbd
    pkgs.less
    pkgs.nano
  ];
  system.tools.nixos-install.enable = true;
}

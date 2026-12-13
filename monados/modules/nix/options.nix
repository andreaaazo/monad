# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.nix.enable = lib.mkEnableOption "the upkeep of Nix: a weekly cleanup, which keeps the versions in the menu of GRUB and the recent ones, and the flake commands";
}

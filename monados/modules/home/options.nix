# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.home.enable = lib.mkEnableOption "the settings and the programs of the person who uses the machine, through home-manager";
}

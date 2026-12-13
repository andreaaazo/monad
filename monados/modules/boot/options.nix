# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.boot.enable = lib.mkEnableOption "the start of the machine: GRUB, which finds Windows on another disk at every boot, then Plymouth, which asks for the passphrase of the disk";
}

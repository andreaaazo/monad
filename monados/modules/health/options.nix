# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.health.enable = lib.mkEnableOption "the state of a machine that nobody watches, told to who enters by SSH or on its screen: each failed service and what it is for, a clock that too few time servers have confirmed since the start or for nine hours, each file system with less than a tenth of its room left, and the command that says more; on a machine with no `monad.disks.server`, whose own status says it, also each btrfs that went read-only or whose disk gave errors, and what mends it. With no fault it says so in one line";
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.journal.enable = lib.mkEnableOption "a journal that survives a restart, of 1 GiB and 90 days at most, and no other record of who entered or was refused: `last` and `lastb` find none";
}

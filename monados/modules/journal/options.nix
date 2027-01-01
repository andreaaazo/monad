# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.journal.enable = lib.mkEnableOption "a journal that survives a restart, of 1 GiB and 90 days at most, and no other record of who entered or was refused. A server of an older version keeps the two that it has until you type `sudo rm /var/log/btmp /var/log/wtmp`: nothing makes them again";
}

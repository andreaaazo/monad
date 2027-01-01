# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.awake.enable = lib.mkEnableOption "a machine that never sleeps, whoever asks: a lid, a key or a program. So the commands that a module adds to `powerManagement` never run";
}

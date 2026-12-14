# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.firmware.enable = lib.mkEnableOption "the firmware of PCs only, without the one of ARM chips, AI cards for servers and network switches";
}

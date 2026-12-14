# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.memory.enable = lib.mkEnableOption "the compression of the memory left idle when the RAM fills up, before it goes to the swap file, or in the RAM on a machine without one";
}

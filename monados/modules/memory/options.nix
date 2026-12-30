# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.memory = {
    enable = lib.mkEnableOption "the compression of the memory left idle when the RAM fills up, before it goes to the swap file, or in the RAM on a machine without one";
    compressed = lib.mkOption {
      type = lib.types.nullOr lib.types.ints.positive;
      default = null;
      description = "How many GiB of idle memory the RAM holds compressed at most, on a machine without a swap file; `null` for as many as the RAM. The table that finds them again takes 4 MiB of RAM for each of these GiB from the start, used or not.";
    };
  };
}

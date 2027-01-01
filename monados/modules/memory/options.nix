# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.memory = {
    enable = lib.mkEnableOption "the compression of the memory left idle when the RAM fills up, before it goes to the swap file, or in the RAM on a machine without one; without `systemd-oomd`, which NixOS runs and gives nothing to watch, so the kernel alone ends a program when the memory is over";
    compressed = lib.mkOption {
      type = lib.types.nullOr lib.types.ints.positive;
      default = null;
      description = "How many GiB of idle memory the RAM holds compressed at most, on a machine without a swap file; `null` for as many as the RAM. What finds them again takes 4.8 MiB of RAM for each of these GiB from the start, used or not. Data that shrink to a third get about 0.6 GiB of room for each.";
    };
    kept = lib.mkOption {
      type = lib.types.nullOr lib.types.ints.positive;
      default = null;
      description = "For how many milliseconds what was used stays in the RAM, whatever asks for room; `null` for no such time. When it no longer fits, the kernel ends at once the program that holds the most memory, and what it had not saved is lost. Without it the kernel first throws away the files in use and reads them again from the disk, over and over, and nobody gets in meanwhile. With 1000, on one hard disk and beside a program that takes memory without end, nobody got in for 31 and 40 seconds, in place of 68 and 103.";
    };
  };
}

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
    endsThrashing = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Whether the kernel ends the program that holds the most memory once all that it could throw away was used in the last second, and not only once nothing is left to throw away. What that program had not saved is lost. Without it a program that takes memory without end makes the kernel read the files in use again and again from the disk, and on one hard disk nobody got in for 68 and 103 seconds, where with it they waited for 31 and 40.";
    };
  };
}

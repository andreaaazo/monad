# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.graphics = {
    enable = lib.mkEnableOption "the drivers of the graphics cards listed in the facter report. Every card gets the free ones of Mesa. NVIDIA gets its own driver from the GTX 16 and RTX 20 on, when every NVIDIA card of the machine supports it";
    battery = lib.mkOption {
      type = lib.types.bool;
      description = "Whether the machine has a battery. With one, the driver of NVIDIA moves power between the processor and the card, to the one that needs it.";
    };
  };
}

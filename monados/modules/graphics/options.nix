# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.graphics = {
    enable = lib.mkEnableOption "the drivers of the graphics cards listed in the facter report. Every card gets the free ones of Mesa. NVIDIA gets its own driver from the GTX 16 and RTX 20 on, when every NVIDIA card of the machine supports it. The driver of AMD cards keeps ABM, which dims the backlight of a built-in panel at the cost of its colours, off";
    battery = lib.mkOption {
      type = lib.types.bool;
      description = "Whether the machine has a battery. With one, the driver of NVIDIA moves power between the processor and the card, to the one that needs it, cuts the power of an idle GTX 16, MX450, MX550 or T series card beside an Intel or AMD one, and lets an RTX 2050, MX570, RTX 30 or newer card turn off while the machine is suspended to idle.";
    };
  };
}

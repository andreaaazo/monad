# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.power = {
    enable = lib.mkEnableOption "the power profiles of the processor and of the firmware: `performance` on mains, `power-saver` on battery";
    battery = lib.mkOption {
      type = lib.types.bool;
      description = "Whether the machine has a battery. With one the profile follows the charger, without one it is always `performance`.";
    };
  };
}

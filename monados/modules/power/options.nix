# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.power = {
    enable = lib.mkEnableOption "the power profiles of the processor, of the firmware and of the Intel (`xe`) and AMD (`amdgpu`) graphics cards: `performance` on mains, `power-saver` on battery";
    battery = lib.mkOption {
      type = lib.types.bool;
      description = "Whether the machine has a battery. With one the profile follows the charger, without one it is always `performance`.";
    };
  };
}

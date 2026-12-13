# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.bluetooth = {
    enable = lib.mkEnableOption "Bluetooth, with pairings that survive a reboot";
    mode = lib.mkOption {
      type = lib.types.enum [
        "fast"
        "saving"
      ];
      description = "What the Bluetooth adapter favours: `fast` listens every 0.16 seconds for a paired device that comes back, `saving` every 1.28. A change is applied at the next boot.";
    };
  };
}

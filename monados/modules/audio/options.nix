# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.audio = {
    enable = lib.mkEnableOption "the sound: cards, microphones and Bluetooth headphones, with volumes that survive a reboot";
    mode = lib.mkOption {
      type = lib.types.enum [
        "fast"
        "saving"
      ];
      description = "What the sound card favours: `fast` keeps it awake after the first sound, so the next one starts at once, `saving` lets it sleep after 5 seconds of silence. Microphones and Bluetooth headphones always sleep.";
    };
  };
}

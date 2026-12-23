# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.keyboard = {
    enable = lib.mkEnableOption "the layout of the keyboard, the same at the passphrase of the disk and at the login";
    layout = lib.mkOption {
      type = lib.types.strMatching "[a-z]{2,}";
      description = "Layout printed on the keyboard of the machine, as named by XKB: `us`, or `ch` for the Swiss German one. It is a layout, not a keyboard: two machines can have the same one. With `monad.home.keyboardDetection`, a keyboard that `monad.home.keyboards` lists has its own in the desktop.";
      example = "ch";
    };
  };
}

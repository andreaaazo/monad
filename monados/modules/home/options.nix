# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, options, ... }: {
  options.monad.home = {
    enable = lib.mkEnableOption "the settings and the programs of the person who uses the machine, through home-manager, with those of Hyprland only while `monad.desktop` runs it";
    git = {
      author = lib.mkOption {
        type = lib.types.strMatching "[^[:cntrl:][:space:]<>]+( [^[:cntrl:][:space:]<>]+)*";
        description = "Name of the person in their commits.";
        example = "Alice Rossi";
      };
      email = lib.mkOption {
        type = lib.types.strMatching "[^[:cntrl:][:space:]<>@]+@[^[:cntrl:][:space:]<>@]+";
        description = "Email of the person in their commits. It is public, in this repository and in each commit: GitHub gives one that hides the real one, `<id>+<user>@users.noreply.github.com`.";
        example = "1234567+alice@users.noreply.github.com";
      };
    };
    keyboardDetection = lib.mkOption {
      type = lib.types.bool;
      description = "Whether the desktop recognizes each keyboard that connects, by USB or Bluetooth, and gives it the layout that `monad.home.keyboards` lists for its name. Without it every keyboard has the layout of the machine.";
    };
    keyboards = lib.mkOption {
      type = lib.types.attrsOf options.monad.keyboard.layout.type // {
        emptyValue = { };
      };
      description = "Layout printed on each keyboard of the person, by the name the desktop gives it, which `hyprctl devices` lists while it is connected. Used on the machines with `monad.home.keyboardDetection`. A keyboard not listed has the layout of the machine. One that connects in two ways, as by cable and by Bluetooth, can have two names: list both. Of two with the same name, the one connected second is listed with `-1` at the end, and has the layout of the machine unless that name is listed too. Before the desktop, every keyboard has the layout of the machine.";
      example = {
        "keychron-k3-keyboard" = "ch";
      };
    };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.firmware = {
    enable = lib.mkEnableOption "the firmware of PCs only, without the one of ARM chips, AI cards for servers and network switches, without NVIDIA's 535.113.01, which nouveau reads only when its 570.144 is missing, and without what NixOS adds for a laptop camera on an IPU6, part of which is unfree";
    server.enable = lib.mkEnableOption "the firmware that a server can use, without the rest, on a real machine: most cards and USB adapters for Wi-Fi, Bluetooth, sound or TV that ask for a firmware do not work. It needs `monad.firmware.enable`";
  };
}

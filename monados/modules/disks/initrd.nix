# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (import ./report.nix { inherit config lib; }) aes;
in
{
  config = lib.mkIf (config.monad.disks.enable && !aes) {
    boot.initrd.availableKernelModules = [
      "crypto-adiantum"
      "crypto-nhpoly1305"
      "crypto-xchacha12"
    ];
  };
}

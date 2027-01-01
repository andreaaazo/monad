# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.firmware.enable {
    nixpkgs.overlays = [
      (_: prev: {
        linux-firmware =
          prev.runCommandLocal "${prev.linux-firmware.name}-pc"
            { inherit (prev.linux-firmware) meta version; }
            ''
              cp --recursive --no-preserve=mode -- ${prev.linux-firmware} "$out"
              rm --recursive -- "$out"/lib/firmware/{mellanox,mrvl/prestera,qcom}
              find "$out" -xtype l -delete
            '';
        microcode-amd = prev.microcode-amd.override {
          inherit (prev) linux-firmware;
        };
      })
    ];
  };
}

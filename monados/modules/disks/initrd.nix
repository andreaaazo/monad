# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.disks.enable {
    boot.initrd.availableKernelModules = [
      "crypto-adiantum"
      "crypto-nhpoly1305"
      "crypto-xchacha12"
    ];
  };
}

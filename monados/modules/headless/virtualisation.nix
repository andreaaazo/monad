# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.headless.enable {
    boot.blacklistedKernelModules = [
      "kvm-amd"
      "kvm-intel"
      "vhost_net"
      "vhost_vsock"
    ];
    security.wrappers = {
      newgidmap.enable = false;
      newuidmap.enable = false;
    };
  };
}

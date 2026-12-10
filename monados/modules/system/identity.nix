# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, ... }: {
  networking.hostName = config.monad.host.name;
  nixpkgs.hostPlatform = config.monad.host.system;
  system.stateVersion = config.monad.host.stateVersion;
}

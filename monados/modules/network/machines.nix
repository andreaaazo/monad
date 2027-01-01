# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.network.enable {
    systemd.suppressedSystemUnits = [
      "dbus-org.freedesktop.machine1.service"
      "systemd-machined.service"
      "systemd-machined.socket"
    ];
  };
}

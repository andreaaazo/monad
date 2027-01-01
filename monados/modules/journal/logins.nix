# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.journal.enable {
    systemd.tmpfiles.settings.monad-journal =
      lib.genAttrs [ "/var/log/btmp" "/var/log/wtmp" ]
        (_: {
          "L?" = { };
          r = { };
        });
  };
}

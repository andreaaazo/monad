# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ machine, ... }: {
  testRefusesEveryKindOfSleep = {
    expr =
      let
        inherit ((machine { settings.monad.awake.enable = true; }).config)
          services
          systemd
          ;
      in
      {
        inherit (services.logind.settings.Login) HandleLidSwitch;
        inherit (systemd.sleep.settings) Sleep;
      };
    expected = {
      HandleLidSwitch = "ignore";
      Sleep = {
        AllowHibernation = false;
        AllowSuspend = false;
      };
    };
  };
}

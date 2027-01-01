# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  onEachRole,
  ...
}:
{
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

  testRunsNothingAroundASleepThatNeverComes = {
    expr = onEachRole (
      config:
      lib.intersectLists [ "post-boot" "sleep-actions" ] (
        lib.attrNames config.systemd.services
      )
    );
    expected = {
      cloud = [ ];
      server = [ ];
      workstation = [
        "post-boot"
        "sleep-actions"
      ];
    };
  };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  withoutThePerson,
  workstation,
  ...
}:
let
  rules =
    audio:
    (machine { host = workstation { inherit audio; }; })
    .config.services.pipewire.wireplumber.extraConfig;
in
{
  testKeepsOnlyTheOutputsAwakeWhenFast = {
    expr = rules "fast";
    expected.standby."monitor.alsa.rules" = [
      {
        matches = [ { "node.name" = "~alsa_output.*"; } ];
        actions.update-props."session.suspend-timeout-seconds" = 0;
      }
    ];
  };

  testLetsTheCardSleepWhenSaving = {
    expr = rules "saving";
    expected = { };
  };

  testKeepsAlsaOffWithADesktop = {
    expr = (machine { }).config.services.pipewire.alsa.enable;
    expected = false;
  };

  testKeepsTheVolumesOfThePerson = {
    expr =
      (machine { settings.monad.home.enable = lib.mkForce false; })
      .config.monad.persistence.users;
    expected.alice.directories = [ ".local/state/wireplumber" ];
  };

  testPlaysWithoutThePerson = {
    expr =
      let
        inherit
          (machine {
            host = workstation { audio = "fast"; };
            settings = lib.recursiveUpdate withoutThePerson {
              monad.desktop.enable = lib.mkForce false;
            };
          })
          config
          ;
      in
      {
        keepsTheCardAwake = config.services.pipewire.wireplumber.extraConfig ? standby;
        priority = config.security.rtkit.enable;
        starts = config.systemd.user.services.pipewire.wantedBy;
        system = config.system.build.toplevel.type;
      };
    expected = {
      keepsTheCardAwake = true;
      priority = true;
      starts = [ "default.target" ];
      system = "derivation";
    };
  };
}

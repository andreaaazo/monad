# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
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

  testNeedsTheUsers = {
    expr = evaluate { settings.monad.users.enable = lib.mkForce false; };
    expectedError.msg = "monad.audio keeps the volumes in the home";
  };
}

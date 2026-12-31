# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  keyed,
  lib,
  machine,
  onEachRole,
  serverHost,
  ...
}:
let
  services = lib.genAttrs [
    "login"
    "sshd"
  ];
in
{
  testTellsTheStateOfEachServerToWhoEnters = {
    expr = onEachRole (
      config:
      services (
        service:
        let
          session = config.security.pam.services.${service}.rules.session or { };
          rule = session.monad-health;
        in
        lib.optionalAttrs (session ? monad-health) {
          inherit (rule) control;
          after = rule.order - session.motd.order;
          words = map baseNameOf ([ rule.modulePath ] ++ rule.args);
        }
      )
    );
    expected = rec {
      cloud = server;
      server = services (_: {
        control = "optional";
        after = 30;
        words = [
          "pam_exec.so"
          "quiet"
          "quiet_log"
          "stdout"
          "type=open_session"
          "monad-health-greeting"
          "btrfs,vfat"
        ];
      });
      workstation = services (_: { });
    };
  };

  testReadsOnlyTheRoomOfADisk = {
    expr =
      let
        inherit
          (machine {
            host = serverHost { };
            person = keyed;
            settings.fileSystems = {
              "/bound" = {
                device = "/persist";
                fsType = "none";
                options = [ "bind" ];
              };
              "/scratch" = {
                device = "tmpfs";
                fsType = "tmpfs";
              };
            };
          })
          config
          ;
      in
      lib.last config.security.pam.services.sshd.rules.session.monad-health.args;
    expected = "btrfs,vfat";
  };

  testNeedsAClockThatFollowsTheTime = {
    expr = evaluate {
      host = serverHost { };
      person = keyed;
      settings.services.chrony.enable = lib.mkForce false;
    };
    expectedError.msg = "monad.health sends who reads that the clock is wrong to chronyc: enable monad.network";
  };
}

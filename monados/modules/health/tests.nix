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

  told =
    disks:
    services (_: [
      {
        control = "[success=1 default=ignore]";
        after = 30;
        words = [
          "pam_exec.so"
          "quiet"
          "stdout"
          "type=open_session"
          "timeout"
          "--kill-after=1"
          "8"
          "monad-health-greeting"
          "btrfs,vfat"
        ]
        ++ disks;
      }
      {
        control = "optional";
        after = 31;
        words = [
          "pam_echo.so"
          "services, clock, space: not known, for their greeting failed. To look, run systemctl --failed; timedatectl; df --human-readable"
        ];
      }
    ]);
in
{
  testTellsTheStateOfEachServerToWhoEnters = {
    expr = onEachRole (
      config:
      services (
        service:
        let
          session = config.security.pam.services.${service}.rules.session or { };
        in
        map
          (rule: {
            inherit (rule) control;
            after = rule.order - session.motd.order;
            words = map (word: if word == "/" then word else baseNameOf word) (
              [ rule.modulePath ] ++ rule.args
            );
          })
          (
            lib.attrValues (
              lib.filterAttrs (name: _: lib.hasPrefix "monad-health" name) session
            )
          )
      )
    );
    expected = {
      cloud = told [ "/" ];
      server = told [ ];
      workstation = services (_: [ ]);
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

  testAsksOnlyForTheNetworkWhenNoClockFollowsTheTime = {
    expr = map (failed: failed.message) (
      lib.filter (each: !each.assertion && lib.hasPrefix "monad.health" each.message)
        (machine {
          host = serverHost { };
          person = keyed;
          settings.monad.network.enable = lib.mkForce false;
        }).config.assertions
    );
    expected = [
      "monad.health sends who reads that the clock is wrong to chronyc: enable monad.network."
    ];
  };

  testNeedsAClockThatTellsTheKernel = {
    expr = evaluate {
      host = serverHost { };
      person = keyed;
      settings.services.chrony.extraConfig = lib.mkForce ''
        minsources 2
        #rtcsync
        ! rtcsync
        rtcsync # why
        hwtimestamp rtcsync
      '';
    };
    expectedError.msg = "chronyd tells it only with rtcsync: add that line to services.chrony.extraConfig, and set services.chrony.enableRTCTrimming = false";
  };

  testTakesTheLineOfTheKernelAsChronydReadsIt = {
    expr = evaluate {
      host = serverHost { };
      person = keyed;
      settings.services.chrony.extraConfig = lib.mkForce "minsources 2\n\t RtcSync \r\nnocerttimecheck 1\n";
    };
    expected = "derivation";
  };
}

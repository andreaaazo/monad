# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  evaluate,
  hdd,
  keyed,
  layoutOf,
  lib,
  machine,
  nvme,
  partnered,
  script,
  server,
  serverHost,
  serverWith,
  stick,
  ...
}:
{
  testShowsTheDisksOfAServerToWhoEnters =
    let
      session =
        built: service: built.config.security.pam.services.${service}.rules.session;
      services = lib.genAttrs [
        "login"
        "sshd"
      ];
      greeting =
        (alone.pkgs.callPackage ../greeting.nix { monad-disks = null; }).text;
    in
    {
      expr = {
        server = services (
          service:
          let
            inherit (session alone service) monad-disks monad-disks-silent motd;
          in
          map
            (rule: {
              inherit (rule) control;
              after = rule.order - motd.order;
              words = map baseNameOf ([ rule.modulePath ] ++ rule.args);
            })
            [
              monad-disks
              monad-disks-silent
            ]
        );
        workstation = session (machine { }) "login" ? monad-disks;
        asks = lib.hasInfix "hear /etc/monad-disks/start-program left-to-type " greeting;
        inherits = lib.hasInfix ":$PATH" greeting;
      };
      expected = {
        server = services (_: [
          {
            control = "[success=1 default=ignore]";
            after = 20;
            words = [
              "pam_exec.so"
              "quiet"
              "stdout"
              "type=open_session"
              "timeout"
              "--kill-after=1"
              "8"
              "monad-disks-greeting"
            ];
          }
          {
            control = "optional";
            after = 21;
            words = [
              "pam_echo.so"
              "disks: not known, for their greeting failed. To look, run monad-disks status"
            ];
          }
        ]);
        workstation = false;
        asks = true;
        inherits = false;
      };
    };

  testScrubsEachBtrfsOfAServerAndKeepsTheResult = {
    expr =
      map
        (
          built:
          let
            inherit (built) config;
            scrub = config.systemd.services."btrfs-scrub@";
          in
          {
            inherit (config.services.btrfs.autoScrub) enable fileSystems limit;
            inherit (scrub) restartIfChanged;
            waits = { inherit (scrub) after wants; };
            begins = map script scrub.serviceConfig.ExecStartPre;
            inherit (scrub.serviceConfig) StateDirectory;
            after = script scrub.serviceConfig.ExecStopPost;
            reads = script scrub.serviceConfig.ExecStart;
            timer = config.systemd.timers."btrfs-scrub@".timerConfig;
            cancel = lib.hasSuffix "-monad-scrub-cancel/bin/monad-scrub-cancel %f" scrub.serviceConfig.ExecStop;
            kept = lib.intersectLists [
              "/var/lib/btrfs"
              "/var/lib/monad-disks"
            ] config.monad.persistence.directories;
            inherit ((layoutOf built).sets.fast.scrub) result;
          }
        )
        [
          alone
          (server { })
          partnered
        ];
    expected =
      map
        (large: {
          waits = {
            after = [
              "monad-disks-asked@%N.service"
              "monad-disks-read.service"
            ];
            wants = [ "monad-disks-asked@%N.service" ];
          };
          begins = [
            [ "touch /var/lib/systemd/timers/stamp-%N.timer" ]
            [ "sync /var/lib/systemd/timers/stamp-%N.timer" ]
          ];
          enable = true;
          fileSystems = [
            "/"
            "/persist/fast"
          ]
          ++ large;
          restartIfChanged = false;
          StateDirectory = [
            "btrfs"
            "monad-disks"
          ];
          after = [ "monad-disks record-scrub %f \${EXIT_STATUS}" ];
          cancel = true;
          kept = [
            "/var/lib/btrfs"
            "/var/lib/monad-disks"
          ];
          result = "/var/lib/monad-disks/fast.json";
          limit = "200M";
          reads = [ ''"btrfs" "scrub" "start" "-B" "--limit" "200M" %f'' ];
          timer = {
            AccuracySec = "1d";
            OnCalendar = "monthly";
            Persistent = true;
          };
        })
        [
          [ ]
          [ ]
          [ "/persist/large" ]
        ];
  };

  testChecksEachMirrorOfAServerEachMonth = {
    expr =
      map
        (
          built:
          lib.filter (lib.hasPrefix "monad-disks-") built.config.systemd.targets.timers.wants
        )
        [
          alone
          (server { })
          (server { fastStack = "md"; })
          partnered
        ];
    expected = [
      [ ]
      [ "monad-disks-md-check@md_system.timer" ]
      [
        "monad-disks-md-check@md_system.timer"
        "monad-disks-md-check@md_fast.timer"
      ]
      [
        "monad-disks-md-check@md_system.timer"
        "monad-disks-md-check@md_fast.timer"
      ]
    ];
  };

  testRunsTheMonthlyReadsOfAServerOneAtATime =
    let
      reads = "system-monad\\x2ddisks\\x2dreads";

      template = timer: "${lib.head (lib.splitString "@" timer)}@";
    in
    {
      expr =
        map
          (
            built:
            let
              inherit (built.config.systemd) services slices targets;
            in
            {
              atOnce = slices.${reads}.sliceConfig.ConcurrencySoftMax;
              slices = lib.genAttrs (lib.filter (lib.hasInfix "@") targets.timers.wants) (
                timer: services.${template timer}.serviceConfig.Slice or null
              );
              limits = lib.unique (
                map (timer: services.${template timer}.startLimitIntervalSec) (
                  lib.filter (lib.hasInfix "@") targets.timers.wants
                )
              );
            }
          )
          [
            alone
            (server { })
            partnered
          ];
      expected =
        map
          (timers: {
            atOnce = 1;
            limits = [ 0 ];
            slices = lib.genAttrs timers (_: "${reads}.slice");
          })
          [
            [
              "btrfs-scrub@-.timer"
              "btrfs-scrub@persist-fast.timer"
            ]
            [
              "btrfs-scrub@-.timer"
              "btrfs-scrub@persist-fast.timer"
              "monad-disks-md-check@md_system.timer"
            ]
            [
              "btrfs-scrub@-.timer"
              "btrfs-scrub@persist-fast.timer"
              "btrfs-scrub@persist-large.timer"
              "monad-disks-md-check@md_fast.timer"
              "monad-disks-md-check@md_system.timer"
            ]
          ];
    };

  testAsksAgainAtTheNextStartForAReadThatNeverBegan = {
    expr =
      let
        read =
          script
            (server { }).config.systemd.units."monad-disks-md-check@.service".text;
      in
      lib.subtractLists read (
        script (server { }).config.systemd.units."monad-disks-asked@.service".text
      );
    expected = [
      "Description=Have %i asked for again at the next start, unless it begins before"
      "CapabilityBoundingSet="
      "ExecStart=touch --date=@1 /var/lib/systemd/timers/stamp-%i.timer"
      "InaccessiblePaths=-/sys/kernel/tracing"
    ];
  };

  testTriesTheKeyStickEachMonthWithNoMoreThanItNeeds = {
    expr = lib.unique (
      map
        (
          built:
          map
            (
              kind:
              lib.filter (line: !lib.hasPrefix "Environment=" line) (
                script built.config.systemd.units."monad-disks-try-stick.${kind}".text
              )
            )
            [
              "service"
              "timer"
            ]
        )
        [
          alone
          (server { })
          partnered
        ]
    );
    expected = [
      (map script [
        ''
          [Unit]
          Description=Try whether the key stick opens the system
          [Service]
          X-RestartIfChanged=false
          CapabilityBoundingSet=
          DeviceAllow=/dev/md_system r
          DeviceAllow=/dev/disk/by-partuuid/${stick} r
          DevicePolicy=closed
          ExecStart=monad-disks try-stick
          InaccessiblePaths=-/sys/kernel/debug
          InaccessiblePaths=-/sys/kernel/tracing
          KillMode=mixed
          LockPersonality=true
          MemoryDenyWriteExecute=true
          NoNewPrivileges=true
          PrivateNetwork=true
          PrivateTmp=true
          ProtectClock=true
          ProtectControlGroups=true
          ProtectHome=true
          ProtectHostname=true
          ProtectKernelLogs=true
          ProtectKernelModules=true
          ProtectSystem=strict
          RestrictAddressFamilies=AF_ALG
          RestrictNamespaces=true
          RestrictRealtime=true
          RestrictSUIDSGID=true
          StateDirectory=monad-disks
          SystemCallArchitectures=native
          SystemCallFilter=@system-service
          Type=oneshot
        ''
        ''
          [Unit]
          Description=Try each month whether the key stick opens the system
          [Timer]
          AccuracySec=1d
          OnCalendar=monthly
          Persistent=true
          [Install]
          WantedBy=timers.target
        ''
      ])
    ];
  };

  testChecksAMirrorWithNoMoreThanItNeeds = {
    expr =
      map
        (
          kind:
          lib.filter (line: !lib.hasPrefix "Environment=" line) (
            script (server { }).config.systemd.units."monad-disks-md-check@.${kind}".text
          )
        )
        [
          "service"
          "timer"
        ];
    expected = map script [
      ''
        [Unit]
        After=monad-disks-asked@%N.service
        Description=Read both copies of each block of %i
        StartLimitIntervalSec=0
        Wants=monad-disks-asked@%N.service
        [Service]
        X-RestartIfChanged=false
        BindPaths=/dev/mapper/control
        CapabilityBoundingSet=CAP_SYS_ADMIN
        DeviceAllow=/dev/mapper/control rw
        ExecStart=monad-disks check-array %i
        ExecStartPre=touch /var/lib/systemd/timers/stamp-%N.timer
        ExecStartPre=sync /var/lib/systemd/timers/stamp-%N.timer
        ExecStopPost=monad-disks end-check %i
        InaccessiblePaths=-/sys/kernel/debug
        KillMode=mixed
        LockPersonality=true
        MemoryDenyWriteExecute=true
        NoNewPrivileges=true
        PrivateDevices=true
        PrivateNetwork=true
        PrivateTmp=true
        ProtectClock=true
        ProtectControlGroups=true
        ProtectHome=true
        ProtectHostname=true
        ProtectKernelLogs=true
        ProtectKernelModules=true
        ProtectSystem=strict
        ReadOnlyPaths=-/sys/kernel/tracing
        ReadWritePaths=-/sys/kernel/tracing/instances
        ReadWritePaths=/var/lib/systemd/timers
        RestrictAddressFamilies=none
        RestrictNamespaces=true
        RestrictRealtime=true
        RestrictSUIDSGID=true
        Slice=system-monad\x2ddisks\x2dreads.slice
        StateDirectory=monad-disks
        SystemCallArchitectures=native
        SystemCallFilter=@system-service
        Type=oneshot
      ''
      ''
        [Unit]
        Description=Read both copies of each block of %i each month
        [Timer]
        AccuracySec=1d
        OnCalendar=monthly
        Persistent=true
      ''
    ];
  };

  testAddsDisksAgainOnlyToMirrors = {
    expr =
      map (built: built.config.systemd.services.monad-disks-return.before or null)
        [
          alone
          (server { })
          (server { fastStack = "md"; })
          partnered
        ];
    expected = [
      null
      [ "systemd-user-sessions.service" ]
      [
        "systemd-user-sessions.service"
        "systemd-cryptsetup@fast.service"
      ]
      [
        "systemd-user-sessions.service"
        "systemd-cryptsetup@fast.service"
      ]
    ];
  };

  testAddsTheDisksAgainAtEachStart = {
    expr = lib.filter (line: !lib.hasPrefix "Environment=" line) (
      script partnered.config.systemd.units."monad-disks-return.service".text
    );
    expected = script ''
      [Unit]
      Before=systemd-user-sessions.service systemd-cryptsetup@fast.service
      Description=Add again the disks that the start left out of their arrays
      [Service]
      X-RestartIfChanged=false
      CapabilityBoundingSet=CAP_SYS_ADMIN
      DeviceAllow=block-device-mapper rw
      DeviceAllow=block-md rw
      DevicePolicy=closed
      ExecStart=monad-disks return-disks
      InaccessiblePaths=-/sys/kernel/debug
      InaccessiblePaths=-/sys/kernel/tracing
      KillMode=process
      LockPersonality=true
      MemoryDenyWriteExecute=true
      NoNewPrivileges=true
      PrivateNetwork=true
      PrivateTmp=true
      ProtectClock=true
      ProtectControlGroups=true
      ProtectHome=true
      ProtectHostname=true
      ProtectKernelLogs=true
      ProtectKernelModules=true
      ProtectSystem=strict
      ReadWritePaths=-/run/mdadm
      ReadWritePaths=-/run/monad-disks-behind
      ReadWritePaths=-/run/monad-disks-ran
      RemainAfterExit=true
      RestrictAddressFamilies=AF_UNIX
      RestrictNamespaces=true
      RestrictRealtime=true
      RestrictSUIDSGID=true
      RuntimeDirectory=monad-disks-return
      RuntimeDirectoryPreserve=true
      StateDirectory=monad-disks
      SystemCallArchitectures=native
      SystemCallFilter=@system-service
      TimeoutStartSec=50
      TimeoutStopSec=10
      Type=oneshot
      [Install]
      WantedBy=multi-user.target
    '';
  };

  testReadsWhatTheDisksInUseHoldWithNoMoreThanToAddOne =
    let
      unit = name: script partnered.config.systemd.units."${name}.service".text;

      added = unit "monad-disks-return";

      read = unit "monad-disks-read";
    in
    {
      expr = {
        more = lib.subtractLists added read;
        less = lib.subtractLists read added;
        alone = alone.config.systemd.services ? monad-disks-read;
        onBtrfs = (layoutOf (server { })).sets.system.read.unit;
        runsOnBtrfs =
          (server { })
          .config.systemd.services.monad-disks-read.serviceConfig.RuntimeDirectory;
        opensOnBtrfs =
          lib.filter (line: lib.hasInfix "loop" line || lib.hasInfix "mount" line)
            (
              lib.splitString "\n"
                (server { }).config.systemd.units."monad-disks-read.service".text
            );
      };
      expected = {
        more = [
          "After=monad-disks-return.service modprobe@loop.service"
          "Description=Read what the disks in use hold before an old disk comes back"
          "Wants=modprobe@loop.service"
          "DeviceAllow=/dev/loop-control rw"
          "DeviceAllow=/dev/mapper/control rw"
          "DeviceAllow=block-loop rw"
          "ExecStart=monad-disks read-disks"
          "RuntimeDirectory=monad-disks-read"
          "SystemCallFilter=@mount"
        ];
        less = [
          "Before=systemd-user-sessions.service systemd-cryptsetup@fast.service"
          "Description=Add again the disks that the start left out of their arrays"
          "ExecStart=monad-disks return-disks"
          "RemainAfterExit=true"
          "RuntimeDirectory=monad-disks-return"
          "RuntimeDirectoryPreserve=true"
          "TimeoutStartSec=50"
          "[Install]"
          "WantedBy=multi-user.target"
        ];
        alone = false;
        onBtrfs = "monad-disks-read.service";
        runsOnBtrfs = "monad-disks-read";
        opensOnBtrfs = [ ];
      };
    };

  testGoesOnWithACutReplaceOnceNothingElseWantsItsDisks = {
    expr =
      map
        (
          built:
          lib.filter (line: !lib.hasPrefix "Environment=" line) (
            script built.config.systemd.units."monad-disks-replace.service".text
          )
        )
        [
          partnered
          (server { })
        ];
    expected =
      map
        (
          { after, partitions }:
          script ''
            [Unit]
            After=monad-disks-return.service monad-disks-read.service ${after}
            ConditionPathExists=/var/lib/monad-disks/replace.json
            Description=Go on with the replace of a disk that was cut
            [Service]
            X-RestartIfChanged=false
            CapabilityBoundingSet=CAP_SYS_ADMIN
            DeviceAllow=block-device-mapper rw
            DeviceAllow=block-md rw
            DeviceAllow=/dev/mapper/control rw
            ${lib.concatMapStringsSep "\n" (
              held: "DeviceAllow=/dev/disk/by-id/${held} rw"
            ) partitions}
            DevicePolicy=closed
            ExecStart=monad-disks resume-replace
            InaccessiblePaths=-/sys/kernel/debug
            InaccessiblePaths=-/sys/kernel/tracing
            KillMode=process
            LockPersonality=true
            MemoryDenyWriteExecute=true
            NoNewPrivileges=true
            PrivateNetwork=false
            PrivateTmp=true
            ProtectClock=true
            ProtectControlGroups=true
            ProtectHome=true
            ProtectHostname=true
            ProtectKernelLogs=true
            ProtectKernelModules=true
            ProtectSystem=strict
            ReadWritePaths=-/run/mdadm
            ReadWritePaths=-/run/monad-disks-behind
            ReadWritePaths=-/run/monad-disks-ran
            ReadWritePaths=-/run/cryptsetup
            RestrictAddressFamilies=AF_NETLINK AF_UNIX
            RestrictNamespaces=true
            RestrictRealtime=true
            RestrictSUIDSGID=true
            RuntimeDirectory=monad-disks
            RuntimeDirectoryMode=0700
            RuntimeDirectoryPreserve=true
            StateDirectory=monad-disks
            SystemCallArchitectures=native
            SystemCallFilter=@system-service
            SystemCallFilter=@mount
            TimeoutStopSec=10
            Type=exec
            [Install]
            WantedBy=monad-disks-return.service
          ''
        )
        [
          {
            after = "persist-fast.mount persist-large.mount unlock-large-1.service unlock-large-2.service";
            partitions = [
              "nvme-a-part3"
              "nvme-a-part2"
              "ata-b-part4"
              "ata-b-part2"
              "ata-b-part3"
              "ata-c-part2"
              "ata-c-part3"
              "ata-d-part2"
            ];
          }
          {
            after = "persist-fast.mount unlock-fast-0.service unlock-fast-1.service";
            partitions = [
              "nvme-a-part2"
              "nvme-a-part3"
              "nvme-b-part2"
              "nvme-b-part3"
            ];
          }
        ];
  };

  testGoesOnWithNoReplaceOnOneDisk = {
    expr = alone.config.systemd.services ? monad-disks-replace;
    expected = false;
  };

  testRefusesASwapFileOnlyOnAMirror = {
    expr =
      map
        (
          { alone, device }:
          (builtins.tryEval (evaluate {
            host = serverWith {
              disks = [ (nvme "a") ] ++ lib.optional (!alone) (nvme "b");
              fastStack = "md";
            };
            person = keyed;
            settings.swapDevices = [ { inherit device; } ];
          })).success
        )
        [
          {
            alone = false;
            device = "/dev/disk/by-id/nvme-a-part9";
          }
          {
            alone = true;
            device = "/var/swap";
          }
        ];
    expected = [
      true
      true
    ];
  };

  testRefusesASwapFileOnAMirror = {
    expr = evaluate {
      host = serverHost { };
      settings.swapDevices = [ { device = "/var/swap"; } ];
    };
    expectedError.msg = "has two disks or more, and swaps to a file";
  };

  testRefusesASwapFileBesideAPartner = {
    expr = evaluate {
      host = serverWith {
        disks = [
          (nvme "a")
          (hdd "none" "b")
        ];
        fastStack = "md";
        partner = {
          device = "/dev/disk/by-id/ata-b";
          size = 2600;
        };
      };
      settings.swapDevices = [ { device = "/var/swap"; } ];
    };
    expectedError.msg = "has two disks or more, and swaps to a file";
  };

  testAsksBeforeEachUpdateWhetherADiskEnters = {
    expr =
      let
        check = (server { }).config.system.preSwitchChecks.monad-disks;
      in
      {
        asks = script check;
        elsewhere = (machine { }).config.system.preSwitchChecks ? monad-disks;
        ofTheNewVersion = lib.hasPrefix "${builtins.storeDir}/" check;
      };
    expected = {
      asks = [ "monad-disks lets-update" ];
      elsewhere = false;
      ofTheNewVersion = true;
    };
  };
}

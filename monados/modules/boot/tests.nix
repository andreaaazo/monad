# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  onEachRole,
  packages,
  ...
}:
let
  inherit ((machine { }).config) boot environment monad;

  server = changes: {
    settings = lib.recursiveUpdate {
      monad.boot.server = {
        disksProgram = null;
        menu = 30;
        partitions = [ "/boot" ];
      };
    } changes;
  };
in
{
  testWritesTheSplashWithTheFontItsSmallPluginReads = {
    expr =
      let
        inherit (boot.initrd.systemd) contents;
      in
      {
        leavesPangoOut = lib.hasInfix "label-pango.so" boot.plymouth.package.buildCommand;
        reads = map (kind: contents."/usr/share/fonts/Plymouth${kind}.ttf".source) [
          ""
          "-monospace"
        ];
        unread = map (name: contents.${name}.enable) [
          "/etc/fonts/fonts.conf"
          "/etc/plymouth/fonts"
        ];
      };
    expected = {
      leavesPangoOut = true;
      reads = [
        boot.plymouth.font
        boot.plymouth.font
      ];
      unread = [
        false
        false
      ];
    };
  };

  testStartsAServerWithNothingOfNixOSsMenu = {
    expr =
      let
        inherit ((machine (server { })).config) boot environment;
        inherit (boot) loader plymouth;
      in
      {
        confirms = lib.elem "monad-boot" (map lib.getName environment.systemPackages);
        hook = lib.last (lib.splitString "/" (toString loader.external.installHook));
        external = loader.external.enable;
        firmware = loader.efi.canTouchEfiVariables;
        grub = loader.grub.enable;
        plymouth = plymouth.enable;
        inherit (loader) timeout;
      };
    expected = {
      confirms = true;
      hook = "monad-boot-hook";
      external = true;
      firmware = true;
      grub = false;
      plymouth = false;
      timeout = 30;
    };
  };

  testStartsAServerWithNoTpmAndNoBus = {
    expr = onEachRole (
      { boot, systemd, ... }:
      let
        inherit (boot) initrd;
        named =
          word: names:
          lib.naturalSort (lib.unique (lib.filter (lib.hasInfix word) names));
        before =
          initrd.availableKernelModules
          ++ initrd.systemd.additionalUpstreamUnits
          ++ lib.attrNames initrd.systemd.contents
          ++ lib.attrNames initrd.systemd.units
          ++ lib.attrNames initrd.systemd.users;
      in
      {
        bus = named "bus" before;
        measures = named "pcr" (before ++ systemd.additionalUpstreamSystemUnits);
        tpm = named "tpm" before;
        tpmLater = named "tpm" systemd.additionalUpstreamSystemUnits;
      }
    );
    expected =
      let
        none = {
          bus = [ ];
          measures = [ ];
          tpm = [ ];
          tpmLater = [ ];
        };
      in
      {
        cloud = none;
        server = none;
        workstation = {
          bus = [
            "/etc/dbus-1"
            "dbus.service"
            "dbus.socket"
            "messagebus"
          ];
          measures = [
            "systemd-pcrextend.socket"
            "systemd-pcrextend@.service"
            "systemd-pcrlogin@.service"
          ];
          tpm = [
            "systemd-tpm2-setup-early.service"
            "tpm2.target"
            "tpm-crb"
            "tpm-tis"
          ];
          tpmLater = [
            "systemd-tpm2-setup-early.service"
            "systemd-tpm2-setup.service"
            "tpm2.target"
          ];
        };
      };
  };

  testStartsNoKernelAroundTheGuardOfAServer = {
    expr = onEachRole (config: {
      command = lib.elem "kexec-tools" (
        map lib.getName config.environment.systemPackages
      );
      loads = config.systemd.services ? prepare-kexec;
    });
    expected =
      let
        none = {
          command = false;
          loads = false;
        };
      in
      {
        cloud = none;
        server = none;
        workstation = {
          command = true;
          loads = true;
        };
      };
  };

  testTellsWhoEntersWhatIsLeftToType = {
    expr =
      let
        inherit ((machine (server { })).config) security system;
        rule =
          service:
          let
            inherit (security.pam.services.${service}.rules.session)
              monad-boot
              monad-boot-silent
              motd
              ;
          in
          map
            (rule: {
              inherit (rule) control enable;
              after = rule.order - motd.order;
              words = map baseNameOf (
                [ rule.modulePath ] ++ lib.filter (word: !lib.hasPrefix "file=" word) rule.args
              );
            })
            [
              monad-boot
              monad-boot-silent
            ];
        told = [
          {
            after = 10;
            control = "[success=1 default=ignore]";
            enable = true;
            words = [
              "pam_exec.so"
              "quiet"
              "stdout"
              "type=open_session"
              "timeout"
              "--kill-after=1"
              "3"
              "monad-boot-greeting"
            ];
          }
          {
            after = 11;
            control = "optional";
            enable = true;
            words = [ "pam_echo.so" ];
          }
        ];
      in
      {
        login = rule "login" == told;
        sshd = rule "sshd" == told;
        asks =
          lib.hasInfix "/run/current-system/sw/bin/monad-boot stays"
            ((machine (server { })).pkgs.callPackage ./greeting.nix { }).text;
        test = lib.trim system.activationScripts.monad-boot;
      };
    expected = {
      login = true;
      sshd = true;
      asks = true;
      test = ''
        if [[ ''${NIXOS_ACTION-} == test && ! /run/current-system -ef $systemConfig ]]; then
          "$systemConfig/sw/bin/monad-boot" status "$systemConfig" || true
        fi'';
    };
  };

  testAsksTheVersionThatStartedWhichOneTheDisksTake = {
    expr =
      let
        set = machine (server { });
        hook = import ./hook.nix {
          inherit lib;
          inherit (set) pkgs;
          mirror = set.pkgs.hello;
        };
        confirm = lib.findFirst (
          one: lib.getName one == "monad-boot"
        ) null set.config.environment.systemPackages;
      in
      {
        asks = lib.last (lib.splitString "\nfi\n" (lib.trim hook.text));
        starts = lib.elemAt (lib.splitString "\nfi\n" hook.text) 1;
        writes =
          lib.match
            ".*PATH=\"[^:]*-monad-boot-mirror/bin:[^:]*-systemd-[0-9][^:]*/bin\".*"
            (lib.replaceStrings [ "\n" ] [ " " ] confirm.text) != null;
      };
    expected = {
      asks = ''exec "$started/sw/bin/monad-boot" confirm "$1"'';
      starts = lib.trim ''
        started=/run/booted-system
        if [[ -e /run/monad-boot/returned ]]; then
          started=$(</run/monad-boot/returned)
      '';
      writes = true;
    };
  };

  testNotesWhatFailsBeforeEachSwitch = {
    expr =
      let
        inherit ((machine (server { })).config) environment system;
        off = (machine { }).config;
      in
      {
        asks = system.preSwitchChecks.monad-boot;
        goesOn = environment.sessionVariables.NH_CONTINUE_ON_ACTIVATION_FAILURE;
        elsewhere =
          off.system.preSwitchChecks ? monad-boot
          || off.environment.sessionVariables ? NH_CONTINUE_ON_ACTIVATION_FAILURE;
      };
    expected = {
      asks = ''
        if [[ -x /run/booted-system/sw/bin/monad-boot ]]; then
          /run/booted-system/sw/bin/monad-boot before ||
            echo "monad-boot: which units fail before this version is not known: look at them now, by systemctl --failed, and again once it runs" >&2
        fi
      '';
      goesOn = "1";
      elsewhere = false;
    };
  };

  testClearsThePartitionOfAPcBeforeTheKernelsAreCopied = {
    expr =
      let
        clears =
          changes:
          let
            inherit ((machine changes).config.system) preSwitchChecks;
          in
          preSwitchChecks.monad-boot-clear or "";
      in
      {
        off = clears { settings.monad.boot.enable = lib.mkForce false; };
        server = clears (server { });
        workstation = map (
          line: if lib.hasPrefix "  /nix/store/" line then baseNameOf line else line
        ) (lib.splitString "\n" (clears { }));
      };
    expected = {
      off = "";
      server = "";
      workstation = [
        "if [[ $2 == switch || $2 == boot ]]; then"
        "monad-boot-seal clear"
        "fi"
        ""
      ];
    };
  };

  testBringsEachDiskInLineWhenItsPartitionIsMounted = {
    expr =
      let
        disks = [
          "/boot/esp-0"
          "/boot/esp-1"
        ];
        inherit
          ((machine (server {
            fileSystems = lib.genAttrs disks (partition: {
              device = "/dev/disk/by-id/${baseNameOf partition}-part1";
              fsType = "vfat";
            });
            monad.boot.server = {
              choice = "/run/choice";
              partitions = disks;
            };
          })).config
          )
          systemd
          users
          ;
        inherit ((machine (server { })).config.monad.boot) startNotes;
        inherit (systemd) services;
        unit = services.monad-boot-align-1;
      in
      {
        units = lib.filter (lib.hasPrefix "monad-boot-align-") (lib.attrNames services);
        greeting = users.motdFile;
        notes = startNotes;
        inherit (unit)
          after
          requires
          restartIfChanged
          wantedBy
          ;
        serviceConfig = unit.serviceConfig // {
          ExecStart = lib.last (lib.splitString "/bin/" unit.serviceConfig.ExecStart);
        };
      };
    expected = {
      units = [
        "monad-boot-align-0"
        "monad-boot-align-1"
      ];
      greeting = null;
      notes = "/run/monad-boot-start/notes";
      after = [
        "boot-esp\\x2d0.mount"
        "boot-esp\\x2d1.mount"
      ];
      requires = [ "boot-esp\\x2d1.mount" ];
      restartIfChanged = false;
      wantedBy = [ "boot-esp\\x2d1.mount" ];
      serviceConfig = {
        CapabilityBoundingSet = [ "CAP_LINUX_IMMUTABLE" ];
        DeviceAllow = [
          "block-* r"
          "/dev/disk/by-id/esp-1 rw"
        ];
        DevicePolicy = "closed";
        ExecStart = "monad-boot-mirror --align /boot/esp-1";
        InaccessiblePaths = [
          "/persist/keys/sbctl/gnupg/private-keys-v1.d"
          "/persist/keys/sbctl/keys/KEK/KEK.key"
          "/persist/keys/sbctl/keys/PK/PK.key"
          "/persist/keys/sbctl/keys/db/db.key"
        ];
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        NoNewPrivileges = true;
        PrivateNetwork = true;
        PrivateTmp = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectSystem = "strict";
        ReadWritePaths = [
          "/persist/keys/sbctl/gnupg"
          "/nix/var/nix/gcroots"
          "/boot/esp-1"
        ];
        RestrictAddressFamilies = [ "AF_UNIX" ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        RuntimeDirectory = "monad-boot-start";
        RuntimeDirectoryPreserve = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
        Type = "exec";
      };
    };
  };

  testRestartsAServerOnlyUntilItsDisksAreOpen = {
    expr =
      let
        inherit
          ((machine (server {
            fileSystems."/nix".device = lib.mkForce "/dev/mapper/opened";
          })).config
          )
          boot
          systemd
          ;
        inherit (boot.initrd.systemd) services;
      in
      {
        parameters = lib.filter (
          word: lib.match ".*(panic|crash).*" word != null
        ) boot.kernelParams;
        opens = lib.hasInfix ''SYMLINK=="mapper/opened", IMPORT{cmdline}!="monad.base", SYSCTL{kernel/panic}="0"'' boot.initrd.services.udev.rules;
        restarts = services.panic-on-fail.unitConfig.ConditionPathExists;
        stops = services.monad-boot-stopped.unitConfig.ConditionPathExists;
        console = systemd.enableEmergencyMode;
        consoleBeforeTheSystem = boot.initrd.systemd.emergencyAccess;
        level = services.monad-boot-stopped.serviceConfig.SyslogLevel;
        screen = services.monad-boot-stopped.serviceConfig.StandardOutput;
        says = services.monad-boot-stopped.wantedBy;
      };
    expected = {
      parameters = [
        "boot.panic_on_fail"
        "panic=10"
      ];
      opens = true;
      restarts = "!/dev/mapper/opened";
      stops = "/dev/mapper/opened";
      console = false;
      consoleBeforeTheSystem = false;
      level = "emerg";
      screen = "kmsg";
      says = [ "emergency.target" ];
    };
  };

  testRestartsARunningServerAfterAPanicWithALimit = {
    expr =
      let
        inherit ((machine (server { })).config) monad systemd;
        unit = systemd.services.monad-boot-restarts;
      in
      {
        kept = lib.elem "/var/lib/monad-boot" monad.persistence.directories;
        onlyOnAServer = !((machine { }).config.systemd.services ? monad-boot-restarts);
        inherit (unit)
          before
          conflicts
          restartIfChanged
          wantedBy
          ;
        early = !unit.unitConfig.DefaultDependencies;
        serviceConfig = unit.serviceConfig // {
          ExecStart = lib.last (lib.splitString "/bin/" unit.serviceConfig.ExecStart);
        };
      };
    expected = {
      kept = true;
      onlyOnAServer = true;
      before = [
        "shutdown.target"
        "sysinit.target"
        "systemd-modules-load.service"
        "systemd-udev-trigger.service"
      ];
      conflicts = [ "shutdown.target" ];
      restartIfChanged = false;
      early = true;
      wantedBy = [ "sysinit.target" ];
      serviceConfig = {
        CapabilityBoundingSet = "";
        DevicePolicy = "closed";
        ExecStart = "monad-boot restarts";
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        NoNewPrivileges = true;
        PrivateNetwork = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectSystem = "strict";
        RemainAfterExit = true;
        RestrictAddressFamilies = "none";
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        StateDirectory = "monad-boot";
        StateDirectoryMode = "0700";
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
        Type = "exec";
      };
    };
  };

  testGivesEachVersionOfAServerItsGuard = {
    expr =
      let
        inherit ((machine (server { })).config.boot) bootspec kernelParams;
      in
      {
        archive =
          lib.hasSuffix "-monad-guard/initrd"
            bootspec.extensions."org.monados.boot.v1".guard;
        inherit (bootspec.extensions."org.monados.boot.v1") disks;
        words = lib.filter (lib.hasPrefix "monad.") kernelParams;
      };
    expected = {
      archive = true;
      disks = [
        {
          device = "/dev/disk/by-id/nvme-example-part1";
          partition = "/boot";
        }
      ];
      words = [
        "monad.minutes=10"
        "monad.back=restart"
      ];
    };
  };

  testKeepsTheFilesThatAnotherVersionReadsOrWrote = {
    expr =
      let
        inherit ((machine (server { })).config.environment) systemPackages;
        confirm = lib.findFirst (
          package: lib.getName package == "monad-boot"
        ) null systemPackages;
        typed =
          names: file:
          lib.listToAttrs (
            map (found: lib.nameValuePair (lib.head found) (lib.last found)) (
              lib.filter lib.isList (
                builtins.split "[[:space:]](${names})[[:space:]]+= ([a-zA-Z]+ [+] )?\"([^\"]*)\"" (
                  lib.readFile file
                )
              )
            )
          );
        linesOf =
          word: text:
          map lib.trim (lib.filter (lib.hasInfix word) (lib.splitString "\n" text));
      in
      {
        guard = typed "writeFile" ./program/cmd/monad-guard/guard.go;
        running = typed "back|folder|given|held|kept|waits" ./program/internal/running/running.go;
        mirror =
          lib.concatMap (name: linesOf "${name}=" confirm.mirror.text) [
            "MONAD_LOCK"
            "MONAD_STATE"
          ]
          ++ linesOf ">\"\${MONAD_STATE}/" (lib.readFile ./mirror.sh);
      };
    expected = {
      guard.writeFile = "/run/monad-boot-start/lock";
      running = {
        back = "/returned";
        folder = "run/monad-boot";
        given = "/without";
        held = "/guard";
        kept = "/kept";
        waits = "/waits";
      };
      mirror = [
        "MONAD_LOCK=/run/monad-boot-start/lock"
        "MONAD_STATE=/run/monad-boot"
        "printf '%s\\n' \"\${version}\" >>\"\${MONAD_STATE}/kept\""
        "printf '%s\\n' \"\${trial}\" >\"\${MONAD_STATE}/waits\""
      ];
    };
  };

  testRefusesAServerThatDoesNotSayWhoKnowsItsDisks = {
    expr =
      (machine {
        settings.monad.boot.server = {
          menu = 30;
          partitions = [ "/boot" ];
        };
      }).config.monad.boot.server.disksProgram;
    expectedError.msg = "monad.boot.server.disksProgram' was accessed but has no value defined";
  };

  testAsksTheDisksOnlyOfTheProgramThatItIsGiven = {
    expr =
      map
        (
          disksProgram:
          let
            inherit
              ((machine (server {
                monad.boot.server = { inherit disksProgram; };
              })).config
              )
              environment
              monad
              ;
            confirm = lib.findFirst (
              one: lib.getName one == "monad-boot"
            ) null environment.systemPackages;
          in
          {
            asks = lib.filter (lib.hasPrefix "MONAD_DISKS=") (
              lib.splitString "\n" confirm.text
            );
            itself = monad.boot.program == lib.getExe confirm;
          }
        )
        [
          null
          "/the/disks"
        ];
    expected = [
      {
        asks = [ "MONAD_DISKS=''" ];
        itself = true;
      }
      {
        asks = [ "MONAD_DISKS=/the/disks" ];
        itself = true;
      }
    ];
  };

  testLetsOnlyRootHoldASwitch = {
    expr =
      lib.mapAttrs
        (
          _: changes:
          (machine changes).config.systemd.tmpfiles.settings.monad-switch or { }
        )
        {
          off = {
            settings.monad.boot.enable = lib.mkForce false;
          };
          server = server { };
          workstation = { };
        };
    expected =
      let
        held."/run/nixos/switch-to-configuration.lock".f = {
          age = "-";
          argument = "";
          group = "-";
          mode = "0600";
          type = "f";
          user = "-";
        };
      in
      {
        off = { };
        server = held;
        workstation = held;
      };
  };

  testRefusesMinutesTheGuardDoesNotRead = {
    expr = lib.genAttrs [ "0" "1" "65535" "65536" ] (
      minutes:
      let
        set = machine (server {
          monad.boot.server.minutes = lib.toInt minutes;
        });
      in
      (builtins.tryEval set.config.monad.boot.server.minutes).success
    );
    expected = {
      "0" = false;
      "1" = true;
      "65535" = true;
      "65536" = false;
    };
  };

  testLeavesTheStartOfAServerAloneWhileOff = {
    expr =
      let
        off =
          (machine (server {
            monad.boot.enable = lib.mkForce false;
          })).config;
      in
      {
        confirms = lib.elem "monad-boot" (
          map lib.getName off.environment.systemPackages
        );
        external = off.boot.loader.external.enable;
        guarded = off.boot.bootspec.extensions ? "org.monados.boot.v1";
        timeout = off.boot.loader.timeout == 30;
        versions = off.monad.boot.versions == 2;
      };
    expected = {
      confirms = false;
      external = false;
      guarded = false;
      timeout = false;
      versions = false;
    };
  };

  testGivesNothingOfAServerToAnyOtherMachine = {
    expr =
      lib.mapAttrs
        (
          _: changes:
          let
            inherit ((machine changes).config) security system systemd;
            ours = lib.filter (lib.hasPrefix "monad-boot");
          in
          {
            aligns = lib.filter (lib.hasPrefix "monad-boot-align") (
              lib.attrNames systemd.services
            );
            greets = lib.concatMap (service: ours (lib.attrNames service.rules.session)) (
              lib.attrValues security.pam.services
            );
            tells = ours (lib.attrNames system.activationScripts);
          }
        )
        {
          off = server { monad.boot.enable = lib.mkForce false; };
          workstation = { };
        };
    expected =
      let
        none = {
          aligns = [ ];
          greets = [ ];
          tells = [ ];
        };
      in
      {
        off = none;
        workstation = none;
      };
  };

  testWritesTheWordsThatAnotherVersionReadsAtItsStart = {
    expr =
      let
        menu = lib.readFile ./grub/server.cfg;
        given =
          name:
          map lib.head (
            lib.filter lib.isList (lib.split "set ${name}=\"([^\"]+)\"" menu)
          );
      in
      {
        disks = given "disks";
        word = given "word";
      };
    expected = {
      disks = [ "$disks,$disk" ];
      word = [
        "monad.disks=$usual monad.disk=$2"
        "monad.disks=$disks"
      ];
    };
  };

  testRefusesAServerWhoseStartPartitionIsNotMounted = {
    expr = evaluate (server {
      monad.boot.server.partitions = [
        "/boot"
        "/boot/esp-1"
      ];
    });
    expectedError.msg = "monad.boot writes the start in /boot/esp-1, where no file system is mounted";
  };

  testRefusesAServerWhoseStartPartitionIsNotTheFirst = {
    expr = evaluate (server {
      fileSystems."/boot".device = lib.mkForce "/dev/disk/by-id/nvme-example-part2";
    });
    expectedError.msg = "the device of /boot does not end in -part1";
  };

  testRefusesAServerWithNoStartPartition = {
    expr = evaluate (server {
      monad.boot.server.partitions = [ ];
    });
    expectedError.msg = "monad.boot.server.partitions' is not of type";
  };

  testRefusesAServerWithoutPersistence = {
    expr = evaluate (server {
      monad.persistence.enable = lib.mkForce false;
    });
    expectedError.msg = "monad.boot keeps its keys under monad.persistence.root: enable monad.persistence";
  };

  testRefusesABootPartitionThatIsNotMounted = {
    expr = evaluate {
      settings.boot.loader.efi.efiSysMountPoint = lib.mkForce "/efi";
    };
    expectedError.msg = "monad.boot installs GRUB in /efi, where no file system is mounted";
  };

  testRefusesSecretsInTheInitrd = {
    expr = evaluate { settings.boot.initrd.secrets."/etc/secret" = null; };
    expectedError.msg = "monad.boot refuses boot.initrd.secrets";
  };

  testTakesTheFontOfTheMenuFromTheGrubItInstalls = {
    expr =
      let
        inherit (machine { }) config pkgs;
      in
      config.boot.loader.grub.font
      == "${(import ./grub.nix { inherit lib pkgs; }).font}";
    expected = true;
  };

  testInstallsNoGrubOfItsOwn = {
    expr = { inherit (boot.loader.grub) device efiSupport; };
    expected = {
      device = "nodev";
      efiSupport = false;
    };
  };

  testReadiesTheDisksBeforeNixOSWritesTheMenu = {
    expr = map (line: lib.last (lib.splitString "/bin/" line)) (
      lib.filter (lib.hasInfix "/bin/") (
        lib.splitString "\n" boot.loader.grub.extraPrepareConfig
      )
    );
    expected = [
      "sync --file-system -- /nix/store"
      "rm --force -- @bootPath@/grub/grub.cfg.sig"
    ];
  };

  testSealsTheVersionNixOSMakesTheDefault = {
    expr = lib.hasSuffix "/bin/monad-boot-seal --bootspec \"$1/boot.json\"" boot.loader.grub.extraInstallCommands;
    expected = true;
  };

  testGivesTheCoreParserOnlyCommandsItRuns = {
    expr =
      map
        (
          file:
          lib.filter (line: lib.match "(configfile|exit|set )[^;#]*" line == null) (
            lib.splitString "\n" (lib.trim (builtins.readFile file))
          )
        )
        [
          ./bios.cfg
          ./grub/early.cfg
        ];
    expected = [
      [ ]
      [ ]
    ];
  };

  testLeavesRootOnTheDiskGRUBStartedFrom = {
    expr = lib.filter (lib.hasInfix "--set=root") (
      lib.splitString "\n" (builtins.readFile ./grub/early.cfg)
    );
    expected = [ ];
  };

  testShowsWindowsOnlyWithoutLockdown = {
    expr =
      let
        before =
          needle:
          lib.stringLength (
            lib.head (lib.splitString needle boot.loader.grub.extraEntries)
          );
      in
      before ''if [ "x$lockdown" != "xy" ]; then'' < before "bootmgfw.efi";
    expected = true;
  };

  testRefusesAMachineWithoutPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.boot keeps its keys under monad.persistence.root: enable monad.persistence";
  };

  testRefusesAnESPWhereNixOSDoesNotWriteGRUB = {
    expr = evaluate {
      settings = {
        boot.loader.efi.efiSysMountPoint = lib.mkForce "/efi";
        fileSystems."/efi" = {
          device = "/dev/disk/by-label/ESP";
          fsType = "vfat";
        };
      };
    };
    expectedError.msg = "monad.boot signs GRUB's files in /efi, where NixOS does not write them";
  };

  testKeepsThreeVersionsInTheMenu = {
    expr = {
      inherit (boot.loader.grub) configurationLimit;
      inherit (monad.boot) versions;
    };
    expected = {
      configurationLimit = 3;
      versions = 3;
    };
  };

  testRefusesAnotherNumberOfVersions = {
    expr =
      (machine { settings.monad.boot.versions = 9; }).config.monad.boot.versions;
    expectedError.msg = "monad.boot.versions' is read-only";
  };

  testRefusesToMoveTheKeys = {
    expr =
      (machine { settings.monad.boot.keys = "/elsewhere"; }).config.monad.boot.keys;
    expectedError.msg = "monad.boot.keys' is read-only";
  };

  testGivesSbctlTheKeysOfTheMachine = {
    expr = builtins.fromJSON environment.etc."sbctl/sbctl.conf".text;
    expected = {
      bundles_db = "/persist/keys/sbctl/bundles.json";
      files_db = "/persist/keys/sbctl/files.json";
      guid = "/persist/keys/sbctl/GUID";
      keydir = "/persist/keys/sbctl/keys";
    };
  };

  testLeavesSbctlToTheInstaller = {
    expr = lib.any (
      package: lib.getName package == "sbctl"
    ) environment.systemPackages;
    expected = false;
  };

  testBuildsTheGuardWithGoAloneAndWithoutItsTests = {
    expr = {
      asks = import ../../tests/recipe.nix { inherit lib; } packages.monad-guard;
      inherit (packages.monad-guard) doCheck;
    };
    expected = {
      asks = [
        "bash"
        "default-builder.sh"
        "go"
        "program"
        "source-stdenv.sh"
        "stdenv-linux-no-cc"
      ];
      doCheck = false;
    };
  };
}

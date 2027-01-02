# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  onEachRole,
  ...
}:
let
  directory =
    path: evaluate { settings.monad.persistence.directories = [ path ]; };

  home = path: {
    settings.monad.persistence.users.alice = {
      directories = lib.mkForce [ path ];
      private = lib.mkForce [ ];
    };
  };

  limitsOfMounts = lib.filterAttrs (
    name: _: lib.hasPrefix "SYSTEMD_DEFAULT_MOUNT_RATE_LIMIT_" name
  );
in
{
  testRefusesADirectoryInEtc = {
    expr = directory "/etc/iwd";
    expectedError.msg = "monad.persistence cannot bind /etc/iwd";
  };

  testRefusesTheNixStore = {
    expr = directory "/nix";
    expectedError.msg = "monad.persistence cannot bind /nix";
  };

  testRefusesAPathUnderItsRoot = {
    expr = directory "/persist/models";
    expectedError.msg = "monad.persistence cannot bind /persist/models";
  };

  testAcceptsAPathThatOnlyStartsLikeEtc = {
    expr = directory "/etcetera";
    expected = "derivation";
  };

  testRefusesARootThatIsNotMounted = {
    expr = evaluate { settings.monad.disks.enable = lib.mkForce false; };
    expectedError.msg = "monad.persistence keeps the state in /persist, where no file system is mounted";
  };

  testRefusesThePersistenceOfHomeManager = {
    expr = evaluate {
      settings.home-manager.users.alice.home.persistence."/persist".directories = [
        ".config/zen"
      ];
    };
    expectedError.msg = "monad.persistence refuses home.persistence";
  };

  testRefusesResolvconf = {
    expr = evaluate { settings.networking.resolvconf.enable = lib.mkForce true; };
    expectedError.msg = "where resolvconf writes resolv.conf";
  };

  testRefusesNoTimeZone = {
    expr = evaluate { settings.time.timeZone = lib.mkForce null; };
    expectedError.msg = "where timedated writes localtime";
  };

  testRefusesMutableUsers = {
    expr = evaluate { settings.users.mutableUsers = lib.mkForce true; };
    expectedError.msg = "create their lock files";
  };

  testLetsNobodyWriteInTheEtcOfAnyRole = {
    expr = onEachRole (config: config.system.etc.overlay);
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: {
      enable = true;
      mutable = false;
    });
  };

  testHoldsMountsBackInTheRunningSystemAlone = {
    expr = onEachRole (
      config:
      map (systemd: limitsOfMounts systemd.managerEnvironment) [
        config.boot.initrd.systemd
        config.systemd
      ]
    );
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: [
      { SYSTEMD_DEFAULT_MOUNT_RATE_LIMIT_INTERVAL_SEC = "0"; }
      { SYSTEMD_DEFAULT_MOUNT_RATE_LIMIT_INTERVAL_SEC = "1"; }
    ]);
  };

  testKeepsOnlyTheNameOfACrashedProgram = {
    expr = onEachRole (config: {
      inherit (config.systemd.coredump) enable;
      inherit (config.systemd.coredump.settings) Coredump;
      pattern = config.boot.kernel.sysctl."kernel.core_pattern" or null;
      units = lib.genAttrs [ "systemd-coredump@" "systemd-coredumpd" ] (
        unit: config.systemd.services.${unit}.serviceConfig or null
      );
    });
    expected =
      let
        name = {
          Coredump = {
            ProcessSizeMax = 0;
            Storage = "none";
          };
          enable = true;
          pattern = null;
          units = {
            "systemd-coredump@".TemporaryFileSystem = "/run/systemd/journal:ro";
            systemd-coredumpd.TemporaryFileSystem = "/run/systemd/journal:ro";
          };
        };
      in
      {
        cloud = name;
        server = name;
        workstation = name;
      };
  };

  testRefusesADirectoryOutsideTheHome = {
    expr = evaluate (home "../bob");
    expectedError.msg = "monad.persistence.users.alice.directories.* is not of type";
  };

  testRefusesAPrivateDirectoryOutsideTheHome = {
    expr = evaluate {
      settings.monad.persistence.users.alice.private = [ "../bob" ];
    };
    expectedError.msg = "monad.persistence.users.alice.private.* is not of type";
  };

  testRefusesAKeptDirectoryInsideAnother = {
    expr = evaluate {
      settings.monad.persistence.users.alice = {
        directories = lib.mkForce [ ".local/state" ];
        private = lib.mkForce [ ".local/./state/keys" ];
      };
    };
    expectedError.msg = "monad.persistence cannot bind /home/alice/.local/state/keys: list each folder of a home in monad.persistence.users, none inside another";
  };

  testRefusesAKeptDirectoryInsideAPrivateOne = {
    expr = evaluate {
      settings.monad.persistence.users.alice = {
        directories = lib.mkForce [ ".local/state/keys" ];
        private = lib.mkForce [ ".local/state" ];
      };
    };
    expectedError.msg = "monad.persistence cannot bind /home/alice/.local/state/keys: list";
  };

  testRefusesADirectoryOfTheSystemInAHomeThatKeepsNothing = {
    expr = evaluate {
      settings = {
        monad.persistence.directories = [ "/home/bob/trial" ];
        users.users.bob.isNormalUser = true;
      };
    };
    expectedError.msg = "monad.persistence cannot bind /home/bob/trial: list";
  };

  testRefusesADirectoryOfTheSystemInAHome = {
    expr = directory "/home/alice/trial";
    expectedError.msg = "monad.persistence cannot bind /home/alice/trial: list";
  };

  testRefusesAHomeAsADirectoryOfTheSystem = {
    expr = directory "/home/alice";
    expectedError.msg = "monad.persistence cannot bind /home/alice: list";
  };

  testRefusesADirectoryOfTheSystemAboveAHome = {
    expr = directory "/home";
    expectedError.msg = "monad.persistence cannot bind /home: list";
  };

  testRefusesAPathWithAnEmptyPart = {
    expr = directory "/home//alice/trial";
    expectedError.msg = "monad.persistence.directories.*is not of type .absolute path in its shortest form";
  };

  testRefusesAPathThatGoesBack = {
    expr = directory "/home/bob/../alice/trial";
    expectedError.msg = "monad.persistence.directories.*is not of type .absolute path in its shortest form";
  };

  testAcceptsDirectoriesSideBySideWhoseNamesStartAlike = {
    expr = evaluate {
      settings.monad.persistence = {
        directories = [ "/home/alice-trial" ];
        users.alice = {
          directories = lib.mkForce [
            ".local/state"
            ".local/state-trial"
          ];
          private = lib.mkForce [ ".local/share" ];
        };
      };
    };
    expected = "derivation";
  };

  testGivesThePersonNoParentOfAKeptDirectory = {
    expr = onEachRole (
      config:
      lib.concatMap (
        lines:
        lib.concatLists (
          lib.mapAttrsToList (
            path: types:
            lib.optionals (lib.hasPrefix "/persist/home" path) (
              lib.mapAttrsToList (
                type: line: "${type} ${path} ${line.mode} ${line.user}"
              ) types
            )
          ) lines
        )
      ) (lib.attrValues config.systemd.tmpfiles.settings)
    );
    expected = {
      cloud = [ ];
      server = [ ];
      workstation = [
        "d /persist/home/alice 0700 root"
        "d /persist/home/alice/.local 0700 root"
        "d /persist/home/alice/.local/state 0700 root"
        "d /persist/home/alice/.local/state/home-manager - alice"
        "d /persist/home/alice/.local/state/wireplumber - alice"
        "d /persist/home/alice/.ssh 0700 alice"
      ];
    };
  };

  testKeepsAPrivateDirectoryThatTheUserAloneOpens = {
    expr =
      let
        inherit
          (machine {
            settings.monad.persistence.users = {
              alice = {
                directories = lib.mkForce [ "Documents" ];
                private = lib.mkForce [ ".local/share/keyrings" ];
              };
              root.private = [ ".gnupg" ];
            };
          })
          config
          ;
      in
      {
        bind = config.systemd.services.bind-kept-folders.script;
        impermanence = config.environment.persistence."/persist".users;
        lines = lib.mapAttrs (
          _: line: "${line.d.mode} ${line.d.user} ${line.d.group}"
        ) config.systemd.tmpfiles.settings.persistence-users;
      };
    expected = {
      bind = ''
        folders=(/home/alice/Documents /home/alice/.local/share/keyrings /root/.gnupg)
        failed=0
        for folder in "''${folders[@]}"; do
          kept=/persist$folder
          if ! {
            [[ $(realpath -- "$kept") == "$kept" ]] &&
              cd -- "$folder" &&
              [[ $(readlink /proc/self/cwd) == "$folder" ]] &&
              { [[ $kept -ef . ]] || mount --bind --no-canonicalize -- "$kept" .; } &&
              [[ $kept -ef $folder ]]
          }; then
            printf '%s\n' \
              "$folder is not kept: it is missing, or is not where it should be." \
              "Copy what you need from it, then restart the PC, which puts it back." \
              "If it says so again, look at $kept as root." >&2
            failed=1
          fi
        done
        exit "$failed"
      '';
      impermanence = { };
      lines = {
        "/home/alice/.local" = "- alice users";
        "/home/alice/.local/share" = "- alice users";
        "/home/alice/.local/share/keyrings" = "- alice users";
        "/home/alice/Documents" = "- alice users";
        "/persist/home/alice" = "0700 root root";
        "/persist/home/alice/.local" = "0700 root root";
        "/persist/home/alice/.local/share" = "0700 root root";
        "/persist/home/alice/.local/share/keyrings" = "0700 alice users";
        "/persist/home/alice/Documents" = "- alice users";
        "/persist/root" = "0700 root root";
        "/persist/root/.gnupg" = "0700 root root";
        "/root/.gnupg" = "- root root";
      };
    };
  };

  testBindsTheHomeOfAWorkstationAloneWhereEveryProgramSeesIt = {
    expr = onEachRole (
      config:
      lib.mapAttrs
        (_: service: {
          inherit (service) after before wantedBy;
          settings = removeAttrs service.serviceConfig [ "ExecStart" ];
        })
        (lib.filterAttrs (name: _: name == "bind-kept-folders") config.systemd.services)
    );
    expected = {
      cloud = { };
      server = { };
      workstation.bind-kept-folders = {
        after = [
          "systemd-tmpfiles-setup.service"
          "systemd-tmpfiles-resetup.service"
        ];
        before = [
          "sysinit.target"
          "sysinit-reactivation.target"
          "shutdown.target"
        ];
        settings = {
          CapabilityBoundingSet = [
            "CAP_DAC_READ_SEARCH"
            "CAP_SYS_ADMIN"
          ];
          RemainAfterExit = true;
          Type = "oneshot";
        };
        wantedBy = [
          "sysinit.target"
          "sysinit-reactivation.target"
        ];
      };
    };
  };

  testMakesTheFoldersBeforeImpermanenceNamesTheirOwner =
    let
      inherit
        (machine {
          settings = {
            monad.persistence = {
              directories = lib.mkForce [
                "/var/lib/a trial"
                "/kept"
              ];
            };
          };
        })
        config
        ;
      scripts = config.system.activationScripts;
    in
    {
      expr = {
        inherit (scripts.createPersistentStorageDirs) deps;
        step = scripts.monad-persistence;
      };
      expected = {
        deps = [
          "users"
          "groups"
          "monad-persistence"
        ];
        step = "env --chdir=/persist mkdir --parents './var/lib/a trial' ./kept";
      };
    };
}

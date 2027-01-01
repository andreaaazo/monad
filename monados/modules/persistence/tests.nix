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

  inherit (machine (home ".local/share/nvim")) config;
in
{
  testRefusesAFileInEtc = {
    expr = evaluate { settings.monad.persistence.files = [ "/etc/adjtime" ]; };
    expectedError.msg = "monad.persistence cannot bind /etc/adjtime";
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

  testKeepsNothingOfACrashedProgram = {
    expr = onEachRole (config: {
      inherit (config.systemd.coredump) enable;
      inherit (config.systemd.coredump.settings) Coredump;
      pattern = config.boot.kernel.sysctl."kernel.core_pattern" or null;
    });
    expected =
      let
        nothing = {
          Coredump.Storage = "none";
          enable = true;
          pattern = null;
        };
      in
      {
        cloud = nothing;
        server = nothing;
        workstation = nothing;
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

  testGivesTheUserBothSidesOfEveryParentOfADirectory = {
    expr = lib.mapAttrs (
      _: line: line.d.user
    ) config.systemd.tmpfiles.settings.persistence-users;
    expected = {
      "/home/alice/.local" = "alice";
      "/home/alice/.local/share" = "alice";
      "/home/alice/.local/share/nvim" = "alice";
      "/persist/home/alice" = "alice";
      "/persist/home/alice/.local" = "alice";
      "/persist/home/alice/.local/share" = "alice";
      "/persist/home/alice/.local/share/nvim" = "alice";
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
        bound = lib.mapAttrs (
          _: user: map (directory: directory.dirPath) user.directories
        ) config.environment.persistence."/persist".users;
        lines = lib.mapAttrs (
          _: line: "${line.d.mode} ${line.d.user} ${line.d.group}"
        ) config.systemd.tmpfiles.settings.persistence-users;
        steps = lib.filter (lib.hasPrefix "  env") (
          lib.splitString "\n" config.system.activationScripts.monad-persistence
        );
      };
    expected = {
      bound = {
        alice = [
          "/home/alice/Documents"
          "/home/alice/.local/share/keyrings"
        ];
        root = [ "/root/.gnupg" ];
      };
      lines = {
        "/home/alice/.local" = "- alice users";
        "/home/alice/.local/share" = "- alice users";
        "/home/alice/.local/share/keyrings" = "0700 alice users";
        "/home/alice/Documents" = "- alice users";
        "/persist/home/alice" = "- alice users";
        "/persist/home/alice/.local" = "- alice users";
        "/persist/home/alice/.local/share" = "- alice users";
        "/persist/home/alice/.local/share/keyrings" = "0700 alice users";
        "/persist/home/alice/Documents" = "- alice users";
        "/persist/root" = "- root root";
        "/persist/root/.gnupg" = "0700 root root";
        "/root/.gnupg" = "0700 root root";
      };
      steps = [
        "  env --chdir=/persist mkdir --parents --mode=0700 ./home/alice"
        "  env --chdir=/persist mkdir --parents ./home/alice/Documents ./home/alice/.local/share/keyrings"
        "  env --chdir=/persist mkdir --parents --mode=0700 ./root"
        "  env --chdir=/persist mkdir --parents ./root/.gnupg"
      ];
    };
  };

  testMakesTheFoldersBeforeImpermanenceNamesTheirOwner =
    let
      inherit
        (machine {
          settings = {
            monad.persistence = {
              directories = lib.mkForce [ "/var/lib/a trial" ];
              files = [
                "/kept"
                "/srv/seed/kept"
              ];
              users = {
                alice = {
                  directories = lib.mkForce [ ".local/share/nvim" ];
                  private = lib.mkForce [ ".keys" ];
                };
                root.directories = [ ];
              };
            };
            users.users.alice.home = lib.mkForce "/srv/alice";
          };
        })
        config
        ;
      scripts = config.system.activationScripts;
    in
    {
      expr = {
        inherit (scripts.createPersistentStorageDirs) deps;
        steps = lib.filter (step: step != "") (
          lib.splitString "\n" scripts.monad-persistence
        );
      };
      expected = {
        deps = [
          "users"
          "groups"
          "monad-persistence"
        ];
        steps = [
          "env --chdir=/persist mkdir --parents './var/lib/a trial' ./ ./srv/seed"
          "if ! getent passwd alice >/dev/null; then"
          "  env --chdir=/persist mkdir --parents --mode=0700 ./srv/alice"
          "  env --chdir=/persist mkdir --parents ./srv/alice/.local/share/nvim ./srv/alice/.keys"
          "fi"
        ];
      };
    };
}

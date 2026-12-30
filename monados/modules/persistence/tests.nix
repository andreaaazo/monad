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
    settings.monad.persistence.users.alice.directories = lib.mkForce [ path ];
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
                alice.directories = lib.mkForce [ ".local/share/nvim" ];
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
          "  env --chdir=/persist mkdir --parents ./srv/alice/.local/share/nvim"
          "fi"
        ];
      };
    };
}

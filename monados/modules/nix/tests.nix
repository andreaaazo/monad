# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  lib,
  machine,
  onEachRole,
  withoutThePerson,
  ...
}:
{
  testKeepsEveryVersionInTheMenu = {
    expr =
      lib.hasInfix "--keep 5 "
        (machine { settings.boot.loader.grub.configurationLimit = lib.mkForce 5; })
        .config.programs.nh.clean.extraArgs;
    expected = true;
  };

  testKeepsTheTwoVersionsOfAServer = {
    expr =
      lib.hasInfix "--keep 2 "
        (machine {
          settings.monad.boot.server = {
            menu = 2;
            partitions = [ "/boot" ];
          };
        }).config.programs.nh.clean.extraArgs;
    expected = true;
  };

  testTakesTheMenuOfAServer = {
    expr = evaluate {
      settings = {
        fileSystems."/boot".device = lib.mkForce "/dev/disk/by-id/nvme-example-part1";
        monad.boot.server = {
          menu = 2;
          partitions = [ "/boot" ];
        };
      };
    };
    expected = "derivation";
  };

  testRefusesAnotherBootLoader = {
    expr = evaluate {
      settings.boot.loader = {
        grub.enable = lib.mkForce false;
        external = {
          enable = true;
          installHook = "/another";
        };
      };
    };
    expectedError.msg = "monad.nix keeps as many versions as the menu of GRUB shows: use GRUB";
  };

  testLeavesOnlyNhToUpdateAServer = {
    expr = onEachRole (config: {
      compares = lib.any (
        program: lib.getName program == "dix"
      ) config.environment.systemPackages;
      nh = config.programs.nh.enable;
      tools = lib.attrNames (
        lib.filterAttrs (_: tool: tool.enable) config.system.tools
      );
    });
    expected =
      let
        small = [
          "nixos-enter"
          "nixos-install"
          "nixos-version"
        ];
        server = {
          compares = true;
          nh = true;
          tools = small;
        };
      in
      {
        inherit server;
        cloud = server;
        workstation = {
          compares = false;
          nh = true;
          tools = lib.naturalSort (
            small
            ++ [
              "nixos-build-vms"
              "nixos-option"
              "nixos-rebuild"
            ]
          );
        };
      };
  };

  testNamesTheSourcesOfNixpkgsOnAServer = {
    expr = onEachRole (config: {
      leadsTo = lib.mapAttrs (_: entry: entry.to) config.nix.registry;
      searches = config.nix.nixPath;
    });
    expected =
      let
        lock = lib.importJSON ../../flake.lock;

        inherit (lock.nodes.${lock.nodes.root.inputs.nixpkgs}) locked;

        searches = [ "nixpkgs=flake:nixpkgs" ];

        server = {
          inherit searches;
          leadsTo.nixpkgs = {
            inherit (locked) narHash;
            type = "tarball";
            url = "https://github.com/${locked.owner}/${locked.repo}/archive/${locked.rev}.tar.gz";
          };
        };
      in
      {
        inherit server;
        cloud = server;
        workstation = {
          inherit searches;
          leadsTo.nixpkgs = {
            path = (machine { }).config.nixpkgs.flake.source;
            type = "path";
          };
        };
      };
  };

  testKeepsTheSourcesApartFromTheTools = {
    expr =
      map
        (
          nix:
          (machine { settings.monad = { inherit nix; }; })
          .config.nix.registry.nixpkgs.to.type
        )
        [
          { tools = false; }
          { sources = false; }
        ];
    expected = [
      "path"
      "tarball"
    ];
  };

  testLeavesTheRegistryOfNixosWithoutTheSlice = {
    expr =
      (machine {
        settings.monad.nix = {
          enable = lib.mkForce false;
          sources = false;
        };
      }).config.nix.registry.nixpkgs.to.type;
    expected = "path";
  };

  testTakesOnlyAWholeCommitAndItsHash = {
    expr =
      let
        inherit ((machine { }).options.monad.nix) nixpkgs;

        accepts = option: lib.filter option.type.check;

        letters = number: lib.strings.replicate number "a";
      in
      {
        narHash = accepts nixpkgs.narHash [
          ""
          "sha256-${letters 42}="
          "sha256-${letters 43}="
          "sha256-${letters 44}="
          "sha512-${letters 43}="
        ];
        rev = accepts nixpkgs.rev [
          ""
          "nixos-unstable"
          (letters 39)
          (letters 40)
          (letters 41)
          (lib.toUpper (letters 40))
        ];
      };
    expected = {
      narHash = [ "sha256-${lib.strings.replicate 43 "a"}=" ];
      rev = [ (lib.strings.replicate 40 "a") ];
    };
  };

  testLeavesTheCommandsOfNixosWithoutTheSlice = {
    expr =
      (machine {
        settings.monad.nix = {
          enable = lib.mkForce false;
          tools = false;
        };
      }).config.system.tools.nixos-rebuild.enable;
    expected = true;
  };

  testUpdatesFromTheFolderWhereItIsWhole = {
    expr = onEachRole (config: config.programs.nh.flake);
    expected = {
      cloud = null;
      server = null;
      workstation = "path:/persist/monad";
    };
  };

  testGivesTheRepositoryToThePerson = {
    expr = {
      inherit
        ((machine { settings.monad.home.enable = lib.mkForce false; })
          .config.systemd.tmpfiles.settings.repository."/persist/monad".d
        )
        group
        mode
        user
        ;
    };
    expected = {
      group = "users";
      mode = "0700";
      user = "alice";
    };
  };

  testNamesTheRepositoryThatTheHostGetsWrong = {
    expr = evaluate {
      host = example // {
        repository = "monad";
      };
    };
    expectedError.msg = "monad.host.repository' is not of type";
  };

  testTakesOnlyAnOwnerAndAName = {
    expr = lib.filter (machine { }).options.monad.nix.origin.type.check [
      ""
      "/monad"
      "Alice-1/mon_ad-2"
      "al_ice/monad"
      "alice/"
      "alice/monad"
      "alice/monad.git"
      "alice/monad/main"
      "alice/monad?dir=monados"
      "https://github.com/alice/monad"
    ];
    expected = [
      "Alice-1/mon_ad-2"
      "alice/monad"
    ];
  };

  testLeavesTheRepositoryToRootWithoutThePerson = {
    expr =
      let
        inherit (machine { settings = withoutThePerson; }) config;
      in
      {
        cleans = config.programs.nh.clean.enable;
        mayUseNix = config.nix.settings.allowed-users;
        repository = config.systemd.tmpfiles.settings.repository or { };
        system = config.system.build.toplevel.type;
        updatesFrom = config.programs.nh.flake;
      };
    expected = {
      cleans = true;
      mayUseNix = [ "@wheel" ];
      repository = { };
      system = "derivation";
      updatesFrom = "path:/persist/monad";
    };
  };
}

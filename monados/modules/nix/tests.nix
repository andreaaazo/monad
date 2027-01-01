# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  onEachRole,
  withoutThePerson,
  ...
}:
let
  carried =
    nix:
    lib.mapAttrs
      (_: file: {
        inherit (file) mode;
        text = if file.text == null then builtins.readFile file.source else file.text;
      })
      (
        lib.filterAttrs (name: _: lib.hasPrefix "monad/" name)
          (machine { settings.monad = { inherit nix; }; }).config.environment.etc
      );

  part = {
    files."hosts/web/facter.json" = ../../hosts/lando/facter.json;
    hosts.web = builtins.toFile "host.nix" "{ user = \"bob\"; } # not of eve";
    people.bob = ../../tests/person.nix;
  };
in
{
  testKeepsEveryVersionInTheMenu = {
    expr =
      lib.hasInfix "--keep 5 "
        (machine { settings.boot.loader.grub.configurationLimit = lib.mkForce 5; })
        .config.programs.nh.clean.extraArgs;
    expected = true;
  };

  testThrowsAwayEachWeekWhatIsOlderThanTwo = {
    expr = onEachRole (config: {
      inherit (config.nix) buildLogRetention;
      inherit (config.programs.nh) clean;
    });
    expected =
      let
        keeping = arguments: {
          buildLogRetention = "14d";
          clean = {
            dates = "weekly";
            enable = true;
            extraArgs = arguments;
          };
        };
      in
      {
        cloud = keeping "--keep 2 --keep-since 14d";
        server = keeping "--keep 2 --keep-since 14d";
        workstation = keeping "--keep 3 --keep-since 14d";
      };
  };

  testGivesFlakesToTheAdministratorsWithNoListOfNames = {
    expr = onEachRole (
      config:
      lib.getAttrs [
        "allowed-users"
        "experimental-features"
        "flake-registry"
      ] config.nix.settings
    );
    expected =
      let
        settings = {
          allowed-users = [ "@wheel" ];
          experimental-features = [
            "flakes"
            "nix-command"
          ];
          flake-registry = "";
        };
      in
      {
        cloud = settings;
        server = settings;
        workstation = settings;
      };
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

  testThrowsAwayTheLeftoversOfACutBeforeNixAnswers = {
    expr = onEachRole (
      config:
      let
        inherit (config.systemd.services) nix-daemon;

        unit = config.systemd.services.nix-leftovers or null;
      in
      if unit == null then
        null
      else
        {
          inherit (unit)
            after
            before
            conflicts
            description
            preStop
            requiredBy
            restartIfChanged
            script
            wantedBy
            ;
          inherit (unit.environment) NIX_REMOTE;
          inherit (unit.unitConfig) ConditionPathExists DefaultDependencies;
          serviceConfig = removeAttrs unit.serviceConfig [
            "ExecStart"
            "ExecStop"
          ];
          needed = nix-daemon.requires ++ nix-daemon.requisite ++ nix-daemon.bindsTo;
          ofTheServer = lib.elem config.nix.package unit.path;
        }
    );
    expected =
      let
        server = {
          ConditionPathExists = "!/run/nix-leftovers";
          DefaultDependencies = false;
          NIX_REMOTE = "local";
          after = [
            "sysinit.target"
            "persist-fast.mount"
          ];
          before = [
            "nix-daemon.service"
            "shutdown.target"
          ];
          conflicts = [ "shutdown.target" ];
          description = "Clean the store after a power cut: until it ends well, no cleanup runs and the disk fills";
          needed = [ ];
          ofTheServer = true;
          preStop = ''
            recorded=$(stat --format='%s %.Y %.Z' /nix/var/nix/db/db.sqlite /nix/var/nix/db/db.sqlite-wal)
            sync --file-system /nix/store
            echo "$recorded" >/nix/var/nix/flushed
          '';
          requiredBy = [ ];
          restartIfChanged = false;
          script = ''
            set -o pipefail
            flushed=$(cat /nix/var/nix/flushed || true)
            rm --force /nix/var/nix/flushed
            sync /nix/var/nix
            if [[ -n $flushed && $flushed == "$(stat --format='%s %.Y %.Z' /nix/var/nix/db/db.sqlite /nix/var/nix/db/db.sqlite-wal)" ]]; then
              exit 0
            fi
            stop() {
              printf '%s\n' "nothing is deleted: $1" "''${@:2}" >&2
              exit 1
            }
            nix-store --dump-db >/dev/null \
              || stop "the database of Nix does not read" "What mends it:" https://github.com/andreaaazo/monad/blob/stable/monados/README.md#a-version-that-is-not-whole
            nix-store --verify || true
            for place in /persist/fast; do
              mountpoint --quiet "$place" || {
                rmdir /run/nix-leftovers
                stop "$place is not mounted, and may keep a path"
              }
            done
            kept=$(find /nix/var/nix/profiles /nix/var/nix/gcroots -name auto -prune -o -name per-user -prune -o -type l -lname '/nix/store/*' -print) \
              || stop "what keeps a version cannot be read"
            lost=()
            declare -A seen=()
            for link in $kept /run/booted-system /run/current-system; do
              version=$(readlink "$link")
              [[ -z ''${seen[$version]-} ]] || continue
              seen[$version]=$link
              nix-store --query --requisites "$version" | xargs ls --directory >/dev/null \
                || lost+=("$link")
            done
            ((''${#lost[@]} == 0)) \
              || stop "not whole on the disk, or unknown to Nix" "''${lost[@]}" "What mends it:" https://github.com/andreaaazo/monad/blob/stable/monados/README.md#a-version-that-is-not-whole
            nix-store --gc --quiet --option keep-derivations false
            nix-store --verify
          '';
          serviceConfig = {
            RemainAfterExit = true;
            RuntimeDirectory = "nix-leftovers";
            RuntimeDirectoryPreserve = true;
            TimeoutStartSec = "10min";
            Type = "oneshot";
          };
          wantedBy = [ "multi-user.target" ];
        };
      in
      {
        inherit server;
        cloud = server;
        workstation = null;
      };
  };

  testFindsInTheReadmeWhatMendsAVersionThatIsNotWhole = {
    expr =
      let
        steps = lib.last (
          lib.splitString "\n### A Version That Is Not Whole\n" (
            builtins.readFile ../../README.md
          )
        );
      in
      lib.filter (command: !lib.hasInfix "`${command}`" steps) [
        "sudo mv /nix/var/nix/db /nix/var/nix/db-broken"
        "sudo nix-store --verify --check-contents --repair"
        "sudo rm -r /nix/var/nix/db-broken"
        "sudo systemctl reboot"
        "sudo nix-env --profile /nix/var/nix/profiles/system --delete-generations <n>"
      ];
    expected = [ ];
  };

  testCleansEachWeekOnlyOnceTheLeftoversOfACutAreGone = {
    expr = onEachRole (config: {
      inherit (config.systemd.services.nh-clean) after requires requisite;
    });
    expected =
      let
        server = {
          after = [
            "multi-user.target"
            "nix-leftovers.service"
          ];
          requires = [ ];
          requisite = [ "nix-leftovers.service" ];
        };
      in
      {
        inherit server;
        cloud = server;
        workstation = {
          after = [ "multi-user.target" ];
          requires = [ ];
          requisite = [ ];
        };
      };
  };

  testCleansOnAServerTheVersionsOfTheSystemAlone = {
    expr = onEachRole (
      config:
      lib.removePrefix "exec ${lib.getExe config.programs.nh.package} " config.systemd.services.nh-clean.script
    );
    expected =
      let
        server = "clean profile --keep 2 --keep-since 14d /nix/var/nix/profiles/system";
      in
      {
        inherit server;
        cloud = server;
        workstation = "clean all --keep 3 --keep-since 14d";
      };
  };

  testLeavesTheLeftoversWithoutTheSlice = {
    expr =
      (machine {
        settings.monad.nix = {
          enable = lib.mkForce false;
          leftovers = false;
        };
      }).config.systemd.services
        ? nix-leftovers;
    expected = false;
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

  testCarriesItsFilesAndTheFieldsOfAPersonThatItReads = {
    expr =
      map
        (
          fields:
          carried {
            part = part // {
              fields = lib.mkForce fields;
            };
          }
        )
        [
          null
          [
            "keyboards"
            "sshKeys"
          ]
        ];
    expected =
      let
        files =
          person:
          lib.mapAttrs
            (_: text: {
              mode = "0444";
              inherit text;
            })
            {
              "monad/hosts/web/facter.json" = builtins.readFile ../../hosts/lando/facter.json;
              "monad/hosts/web/host.nix" = "{\n  user = \"bob\";\n}\n";
              "monad/people/bob/person.nix" = person;
            };
      in
      [
        (files ''
          {
            git = {
              author = "Alice Rossi";
              email = "alice@example.org";
            };
            keyboards = { };
            sshKeys = { };
          }
        '')
        (files "{\n  keyboards = { };\n  sshKeys = { };\n}\n")
      ];
  };

  testCarriesWhatItMayReadOfAFile = {
    expr = carried { part.contents."devices/0.json" = "{ }"; };
    expected."monad/devices/0.json" = {
      mode = "0444";
      text = "{ }";
    };
  };

  testCarriesNothingWithoutTheSlice = {
    expr = carried {
      enable = lib.mkForce false;
      inherit part;
    };
    expected = { };
  };

  testRefusesAFolderWithoutItsLock = {
    expr = carried { part.files."flake.lock" = ./absent/flake.lock; };
    expectedError.msg = "the folder of this machine has no flake.lock, .*: nix flake lock path:[.]";
  };

  testRefusesAFieldThatThePersonLacks = {
    expr = carried {
      part = part // {
        fields = lib.mkForce [ "shoes" ];
      };
    };
    expectedError.msg = "attribute 'shoes' missing";
  };

  testNeedsEveryRoleToSayWhichFieldsItReads = {
    expr =
      (lib.evalModules { modules = [ ./options.nix ]; }).config.monad.nix.part.fields;
    expectedError.msg = "monad.nix.part.fields' was accessed but has no value defined";
  };
}

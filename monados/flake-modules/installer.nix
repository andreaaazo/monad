# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  inMemory,
  inputs,
  isoOf,
  lib,
  offline,
  ...
}:
let
  inherit (inputs.nixpkgs.lib) nixosSystem;

  system = lib.head config.systems;

  machine =
    host:
    nixosSystem {
      modules = [
        config.flake.nixosModules.default
        host
      ];
    };

  revision = inputs.self.rev or null;

  stamped =
    machine:
    machine.extendModules {
      modules = [
        {
          _file = toString ./installer.nix;
          system.configurationRevision = revision;
        }
      ];
    };

  carried = {
    inherit revision;
    inherit (config.flake.packages.${system}) installer;
    inherit (offline) sources;
    reference = stamped offline.reference;
    repository =
      inputs.nixpkgs.legacyPackages.${system}.callPackage
        ../installer/iso/repository.nix
        { source = inputs.self.sourceInfo.outPath; };
    server = stamped offline.server;
  };
in
{
  _module.args = {
    inMemory =
      person: people:
      nixosSystem {
        modules = [
          config.flake.nixosModules.slices
          ../contracts/person
          ../installer/memory
          ../roles/people.nix
          {
            _file = toString ./installer.nix;
            _module.args = { inherit person; };
            nixpkgs.hostPlatform = system;
          }
        ]
        ++ lib.attrValues people;
      };

    isoOf =
      { choices, data }:
      nixosSystem {
        modules = [
          ../installer/iso
          {
            _file = toString ./installer.nix;
            _module.args = carried // {
              inherit choices data;
            };
            nixpkgs.hostPlatform = system;
          }
        ];
      };

    offline = {
      cloud = machine ../installer/vm-test/cloud-host.nix;
      reference = machine ../installer/iso/reference.nix;
      server = machine ../installer/iso/server.nix;
      sources = map (input: input.outPath) (
        lib.attrValues (removeAttrs inputs [ "self" ])
      );
    };
  };

  perSystem =
    { config, pkgs, ... }:
    let
      data = import ../installer/vm-test/folder.nix { inherit pkgs; } { };

      iso = isoOf {
        inherit data;
        choices = { };
      };

      withMachine = isoOf {
        inherit data;
        choices = import ../installer/iso/choices.nix {
          inherit lib;
          hosts.other = offline.reference.config.monad.host;
        };
      };

      fromIso =
        test:
        import ../tests/limited.nix { inherit lib pkgs; } (
          pkgs.testers.runNixOSTest {
            imports = [ test ];
            _module.args = {
              inherit revision;
              inherit (config.packages) iso;
            };
          }
        );
    in
    {
      legacyPackages.test-iso = pkgs.linkFarm "test-iso" {
        least = fromIso ../installer/vm-test/least.nix;
        workstation = fromIso ../installer/vm-test/machines.nix;
      };

      builds = {
        cloud = {
          fault = "it does not build";
          file = ../installer/program/cloud.nix;
          arguments = {
            inherit (config.packages) cloud-server installer;
            inherit (offline.reference) options;
            nixpkgs = inputs.nixpkgs.outPath;
          };
        };

        test-cloud-server = {
          fault = "a run on a cloud server does not wait for one that still writes there, or waits for none; or its disk does not take first what its memory holds, or takes from a cache what nobody signed";
          file = ../installer/program/cloud-server-test.nix;
          arguments = { inherit (config.packages) cloud-server; };
        };

        test-installer = {
          fault = "it does not build, or its tests failed";
          build = config.packages.installer.overrideAttrs {
            checkFlags = [ "-shuffle=on" ];
            doCheck = true;
            src = ../installer/program;
          };
        };

        test-installer-answers = {
          fault = "the test of the ISO does not answer what its installer asks, or the ISO is past its limit";
          file = ../installer/vm-test/answers-test.nix;
          arguments = {
            inherit (config.packages) installer;
            image = iso.config.environment.etc."installer.json".source;
            machineImage = withMachine.config.environment.etc."installer.json".source;
          };
        };

        test-installer-letters = {
          fault = "the passphrase of a cloud server has a letter that moves with the layout of the keyboard";
          file = ../installer/program/letters-test.nix;
        };

        test-installer-memory = {
          fault = "the system that installs a cloud server does not build, is too large for one of 2 GB, or needs the libraries of Nix; or the installation adds to its memory more than it did";
          file = ../installer/memory/size-test.nix;
          arguments = {
            inherit inMemory;
            given = [
              config.packages.cloud-server
              offline.cloud.config.system.build.diskoScript
            ];
          };
        };

        test-installer-repository = {
          fault = "the ISO carries a repository of any size, or refuses one within its limit";
          file = ../installer/iso/repository-test.nix;
        };
      };

      packages = {
        cloud-server = pkgs.callPackage ../installer/program/cloud-server.nix {
          inherit (config.packages) installer;
        };

        installer = pkgs.callPackage ../installer/program {
          age = pkgs.callPackage ../modules/folder/age.nix { };
          gnupg = pkgs.callPackage ../modules/boot/gnupg.nix { };
        };

        iso = iso.config.system.build.image;
      };
    };
}

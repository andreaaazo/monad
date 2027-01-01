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
    inherit (config.flake.packages.x86_64-linux) installer;
    inherit (offline) sources;
    reference = stamped offline.reference;
    repository =
      inputs.nixpkgs.legacyPackages.x86_64-linux.callPackage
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
            nixpkgs.hostPlatform = "x86_64-linux";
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
            nixpkgs.hostPlatform = "x86_64-linux";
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

      withServer = iso.extendModules {
        modules = [ ../installer/vm-test/with-server.nix ];
      };
    in
    {
      packages = {
        cloud = pkgs.callPackage ../installer/program/cloud.nix {
          inherit (config.packages) cloud-server installer;
          inherit (offline.reference) options;
          nixpkgs = inputs.nixpkgs.outPath;
        };

        cloud-server = pkgs.callPackage ../installer/program/cloud-server.nix {
          inherit (config.packages) installer;
        };

        installer = pkgs.callPackage ../installer/program { };

        iso = iso.config.system.build.image;

        test-cloud-server =
          pkgs.callPackage ../installer/program/cloud-server-test.nix
            { inherit (config.packages) cloud-server; };

        test-installer = config.packages.installer.overrideAttrs {
          checkFlags = [ "-shuffle=on" ];
          doCheck = true;
          src = ../installer/program;
        };

        test-installer-answers = import ../installer/vm-test/answers-test.nix {
          inherit lib pkgs;
          inherit (config.packages) installer;
          image = iso.config.environment.etc."installer.json".source;
          machineImage = withMachine.config.environment.etc."installer.json".source;
          serverImage = withServer.config.environment.etc."installer.json".source;
        };

        test-installer-letters =
          pkgs.callPackage ../installer/program/letters-test.nix
            { };

        test-installer-memory = import ../installer/memory/size-test.nix {
          inherit inMemory pkgs;
        };

        test-installer-repository =
          pkgs.callPackage ../installer/iso/repository-test.nix
            { };

        test-iso = import ../tests/limited.nix { inherit lib pkgs; } (
          pkgs.testers.runNixOSTest {
            imports = [ ../installer/vm-test/machines.nix ];
            _module.args = {
              inherit revision;
              inherit (config.packages) iso;
            };
          }
        );
      };
    };
}

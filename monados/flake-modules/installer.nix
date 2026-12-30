# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  inMemory,
  inputs,
  lib,
  offline,
  people,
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

  revision = lib.removeSuffix "-dirty" (
    inputs.self.rev or inputs.self.dirtyRev or ""
  );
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

    offline = {
      reference = machine ../installer/iso/reference.nix;
      server = machine ../installer/iso/server.nix;
      sources = map (input: input.outPath) (
        lib.attrValues (removeAttrs inputs [ "self" ])
      );
    };
  };

  flake.lib.inMemory = lib.mapAttrs (
    person: _: (inMemory person people).config.system.build.memory
  ) people;

  perSystem =
    {
      config,
      pkgs,
      system,
      ...
    }:
    let
      iso = nixosSystem {
        modules = [
          ../installer/iso
          {
            _file = toString ./installer.nix;
            _module.args = {
              inherit revision;
              inherit (config.packages) installer;
              inherit (offline) reference server sources;
              repository = pkgs.callPackage ../installer/iso/repository.nix {
                source = inputs.self.sourceInfo.outPath;
              };
            };
            nixpkgs.hostPlatform = system;
          }
        ];
      };

      withServer = iso.extendModules {
        modules = [ ../installer/vm-test/with-server.nix ];
      };
    in
    {
      packages = {
        cloud = pkgs.writeShellApplication {
          name = "cloud";
          runtimeInputs = [
            pkgs.cpio
            pkgs.openssh
          ];
          text =
            let
              program =
                (config.packages.installer.override { command = "cloud"; }).overrideAttrs
                  {
                    doCheck = true;
                    subPackages = [ "cmd/cloud" ];
                  };
            in
            ''exec ${lib.getExe program} "$@"'';
        };

        installer = pkgs.callPackage ../installer/program { };

        iso = iso.config.system.build.image;

        test-installer = config.packages.installer.overrideAttrs { doCheck = true; };

        test-installer-answers = import ../installer/vm-test/answers-test.nix {
          inherit lib pkgs;
          inherit (config.packages) installer;
          image = iso.config.environment.etc."installer.json".source;
          serverImage = withServer.config.environment.etc."installer.json".source;
        };

        test-installer-memory = import ../installer/memory/size-test.nix {
          inherit inMemory pkgs;
        };

        test-installer-repository =
          pkgs.callPackage ../installer/iso/repository-test.nix
            { };

        test-iso =
          (pkgs.testers.runNixOSTest {
            imports = [ ../installer/vm-test/machines.nix ];
            _module.args = {
              inherit revision;
              inherit (config.packages) iso;
            };
          }).driver;
      };
    };
}

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  inputs,
  lib,
  offline,
  ...
}:
let
  inherit (inputs.nixpkgs.lib) nixosSystem;

  reference = nixosSystem {
    modules = [
      config.flake.nixosModules.default
      ../installer/iso/reference.nix
    ];
  };

  revision = lib.removeSuffix "-dirty" (
    inputs.self.rev or inputs.self.dirtyRev or ""
  );
in
{
  _module.args.offline = {
    inherit reference;
    sources = map (input: input.outPath) (
      lib.attrValues (removeAttrs inputs [ "self" ])
    );
  };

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
              inherit (offline) reference sources;
              repository = inputs.self.sourceInfo.outPath;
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
        installer = pkgs.callPackage ../installer/program { };

        iso = iso.config.system.build.image;

        test-installer-answers = import ../installer/vm-test/answers-test.nix {
          inherit lib pkgs;
          inherit (config.packages) installer;
          image = iso.config.environment.etc."installer.json".source;
          serverImage = withServer.config.environment.etc."installer.json".source;
        };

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

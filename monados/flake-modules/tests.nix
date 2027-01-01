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
{
  flake.lib = {
    evaluated = import ../tests/evaluated.nix {
      inherit lib;
      tests = config.flake.legacyPackages.x86_64-linux;
    };

    tests = import ../tests {
      inherit
        inMemory
        inputs
        isoOf
        lib
        offline
        ;
      inherit (inputs.nixpkgs.lib) nixosSystem;
      module = config.flake.nixosModules.default;
      packages =
        config.flake.packages.x86_64-linux // config.flake.legacyPackages.x86_64-linux;
    };
  };

  perSystem = { pkgs, self', ... }: {
    packages = {
      monad-disks = pkgs.callPackage ../modules/disks/program { };
      monad-folder = pkgs.callPackage ../modules/folder/program { };
      monad-guard = pkgs.callPackage ../modules/boot/program { };
      test-disk-readable = import ../modules/disks/readable-test.nix {
        inherit lib pkgs;
        inherit (config.flake.nixosConfigurations.lando.config.system.build)
          formatScript
          ;
      };
      test-disks-arrays = import ../modules/disks/arrays-test.nix {
        inherit lib pkgs;
      };
      test-disks-cards = import ../modules/disks/cards-test.nix { inherit lib pkgs; };
      test-disks-greeting = import ../modules/disks/greeting-test.nix {
        inherit lib pkgs;
      };
      test-firmware-drivers = import ../modules/firmware/drivers-test.nix {
        inherit lib pkgs;
        inherit (inputs.nixpkgs.lib) nixosSystem;
        inherit (config.flake.nixosModules) slices;
      };
      test-folder-scripts = import ../modules/folder/scripts-test.nix {
        inherit lib pkgs;
        server = config.flake.nixosConfigurations.r2d2.config;
        workstation = config.flake.nixosConfigurations.vader.config;
      };
      test-folder-stick = import ../modules/folder/stick-test.nix {
        inherit lib pkgs;
      };
      test-folder-terminal = import ../modules/folder/terminal-test.nix {
        inherit lib pkgs;
      };
      test-health-greeting = import ../modules/health/greeting-test.nix {
        inherit lib pkgs;
      };
      test-installer-shapes = import ../installer/program/shapes-test.nix {
        inherit lib pkgs;
        inherit (inputs.nixpkgs.lib) nixosSystem;
        inherit (config.flake.nixosModules) slices;
      };
      test-installer-steps = import ../installer/steps-test.nix { inherit lib pkgs; };
      test-limited = import ../tests/limited-test.nix { inherit lib pkgs; };
      test-login-greetings = import ../tests/greetings-test.nix {
        inherit lib pkgs;
        inherit (config.flake.nixosConfigurations.r2d2.config.security) pam;
      };
      test-monad-disks = self'.packages.monad-disks.overrideAttrs {
        checkFlags = [ "-shuffle=on" ];
        doCheck = true;
      };
      test-monad-folder = self'.packages.monad-folder.overrideAttrs {
        checkFlags = [
          "-parallel=12"
          "-shuffle=on"
        ];
        doCheck = true;
        preCheck = ''
          export LD_PRELOAD=${pkgs.nss_wrapper}/lib/libnss_wrapper.so
          export NSS_WRAPPER_GROUP=/etc/group
          export NSS_WRAPPER_PASSWD=$TMPDIR/passwd
          echo "nixbld:x:$(id --user):$(id --group)::$TMPDIR:$SHELL" >"$NSS_WRAPPER_PASSWD"
          export TMPDIR=/dev/shm
        '';
        subPackages = [ ];
      };
      test-monad-guard = self'.packages.monad-guard.overrideAttrs {
        checkFlags = [ "-shuffle=on" ];
        doCheck = true;
      };
      test-python = import ../tests/python-test.nix { inherit pkgs; };
      test-scrub-cancel = import ../modules/disks/cancel-test.nix {
        inherit lib pkgs;
      };
      test-seal = import ../modules/boot/seal-test.nix { inherit lib pkgs; };
      test-secrets-key = import ../modules/secrets/check-test.nix {
        inherit lib pkgs;
      };
      test-sizes = import ../tests/sizes-test.nix { inherit lib pkgs; };
      test-ssh-key = import ../modules/ssh/key-test.nix { inherit lib pkgs; };
      test-users-password = import ../modules/users/password-test.nix {
        inherit lib pkgs;
      };
    };
  };
}

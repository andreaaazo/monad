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
      inherit (config.flake.lib) builds;
      inherit (inputs.nixpkgs.lib) nixosSystem;
      module = config.flake.nixosModules.default;
      packages =
        config.flake.packages.x86_64-linux // config.flake.legacyPackages.x86_64-linux;
    };
  };

  perSystem = { pkgs, self', ... }: {
    builds = {
      test-disk-readable = {
        fault = "a disk that does not read passes for a blank one";
        build = import ../modules/disks/readable-test.nix {
          inherit lib pkgs;
          inherit (config.flake.nixosConfigurations.lando.config.system.build)
            formatScript
            ;
        };
      };

      test-disks-arrays = {
        fault = "a start waits for a mute disk, or gives mdadm one with no place, which may come back with old blocks";
        build = import ../modules/disks/arrays-test.nix { inherit lib pkgs; };
      };

      test-disks-cards = {
        fault = "a server does not start from the disks of a card of this kernel";
        build = import ../modules/disks/cards-test.nix { inherit lib pkgs; };
      };

      test-disks-greeting = {
        fault = "who enters a server reads that its disks are well when they are not, or waits for a state that hangs";
        build = import ../modules/disks/greeting-test.nix { inherit lib pkgs; };
      };

      test-firmware-drivers = {
        fault = "a driver of a cable, a disk or a screen asks for a firmware that a server leaves out";
        build = import ../modules/firmware/drivers-test.nix {
          inherit lib pkgs;
          inherit (inputs.nixpkgs.lib) nixosSystem;
          inherit (config.flake.nixosModules) slices;
        };
      };

      test-folder-scripts = {
        fault = "the key that opens the folder is read by others or changes, or a server gives its files by an address that no other machine reaches";
        build = import ../modules/folder/scripts-test.nix {
          inherit lib pkgs;
          server = config.flake.nixosConfigurations.r2d2.config;
          workstation = config.flake.nixosConfigurations.vader.config;
        };
      };

      test-folder-stick = {
        fault = "a terminal says that the copy is whole when it is not, or not when to take the stick out";
        build = import ../modules/folder/stick-test.nix { inherit lib pkgs; };
      };

      test-folder-terminal = {
        fault = "a new terminal does not say what waits in the folder, or starts a program for it";
        build = import ../modules/folder/terminal-test.nix { inherit lib pkgs; };
      };

      test-health-greeting = {
        fault = "who enters a server does not read which service failed, that its clock is wrong or that a disk is nearly full, or waits for one that hangs";
        build = import ../modules/health/greeting-test.nix { inherit lib pkgs; };
      };

      test-installer-shapes = {
        fault = "a layout that the installer works out is refused, or its disks are cut otherwise";
        build = import ../installer/program/shapes-test.nix {
          inherit lib pkgs;
          inherit (inputs.nixpkgs.lib) nixosSystem;
          inherit (config.flake.nixosModules) slices;
        };
      };

      test-installer-steps = {
        fault = "the steps of a server do not read how its processor rests and works";
        build = import ../installer/steps-test.nix { inherit lib pkgs; };
      };

      test-limited = {
        fault = "a test in a virtual machine that stands still goes on past its limit, hides its last step, or leaves a machine on";
        build = import ../tests/limited-test.nix { inherit lib pkgs; };
      };

      test-login-greetings = {
        fault = "who enters a server reads nothing when a greeting dies, or waits for one that does not end";
        build = import ../tests/greetings-test.nix {
          inherit lib pkgs;
          inherit (config.flake.nixosConfigurations.r2d2.config.security) pam;
        };
      };

      test-monad-disks = {
        fault = "it does not build, or its tests failed";
        build = self'.packages.monad-disks.overrideAttrs {
          checkFlags = [ "-shuffle=on" ];
          doCheck = true;
        };
      };

      test-monad-folder = {
        fault = "it does not build, or its tests failed";
        build = self'.packages.monad-folder.overrideAttrs {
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
      };

      test-monad-guard = {
        fault = "it does not build, or its tests failed";
        build = self'.packages.monad-guard.overrideAttrs {
          checkFlags = [ "-shuffle=on" ];
          doCheck = true;
        };
      };

      test-python = {
        fault = "a test in a virtual machine is built with a step that calls what does not exist";
        build = import ../tests/python-test.nix { inherit pkgs; };
      };

      test-scrub-cancel = {
        fault = "the end of a scrub fails, or hides why it was not cancelled";
        build = import ../modules/disks/cancel-test.nix { inherit lib pkgs; };
      };

      test-seal = {
        fault = "a cut of the signing of the boot leaves no signed set that starts";
        build = import ../modules/boot/seal-test.nix { inherit lib pkgs; };
      };

      test-secrets-key = {
        fault = "the check of the key of the secrets takes one key for another";
        build = import ../modules/secrets/check-test.nix { inherit lib pkgs; };
      };

      test-sizes = {
        fault = "the weight of a host is not that of what it ships";
        build = import ../tests/sizes-test.nix { inherit lib pkgs; };
      };

      test-ssh-key = {
        fault = "a switch is let through with no key of the machine, or refused with one";
        build = import ../modules/ssh/key-test.nix { inherit lib pkgs; };
      };

      test-users-password = {
        fault = "a switch is let through with no password, or refused with one";
        build = import ../modules/users/password-test.nix { inherit lib pkgs; };
      };
    };

    packages = {
      monad-disks = pkgs.callPackage ../modules/disks/program { };

      monad-folder = pkgs.callPackage ../modules/folder/program { };

      monad-guard = pkgs.callPackage ../modules/boot/program { };
    };
  };
}

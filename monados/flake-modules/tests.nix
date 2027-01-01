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

  machine = import ../tests/machine.nix {
    inherit lib nixosSystem;
    module = config.flake.nixosModules.default;
  };

  cloud = (machine { host = import ../tests/cloud.nix; }).config;

  server = (machine { host = import ../tests/server.nix; }).config;

  system = lib.head config.systems;
in
{
  flake.lib = {
    evaluated = import ../tests/evaluated.nix {
      inherit lib;
      tests = config.flake.legacyPackages.${system};
    };

    tests = import ../tests {
      inherit
        inMemory
        inputs
        isoOf
        lib
        machine
        nixosSystem
        offline
        ;
      inherit (config.flake.lib) builds;
      packages =
        config.flake.packages.${system} // config.flake.legacyPackages.${system};
    };
  };

  perSystem = { pkgs, self', ... }: {
    builds = {
      test-boot-greeting = {
        fault = "who enters a server reads that the greeting failed when monad-boot answered it, or not when it failed";
        file = ../modules/boot/greeting-test.nix;
      };

      test-disk-readable = {
        fault = "a disk that does not read passes for a blank one";
        file = ../modules/disks/readable-test.nix;
        arguments = { inherit (cloud.system.build) formatScript; };
      };

      test-disks-arrays = {
        fault = "a start waits for a mute disk, or gives mdadm one with no place, which may come back with old blocks";
        file = ../modules/disks/arrays-test.nix;
      };

      test-disks-cards = {
        fault = "a server does not start from the disks of a card of this kernel";
        file = ../modules/disks/cards-test.nix;
      };

      test-disks-greeting = {
        fault = "who enters a server reads that its disks are well when they are not, or waits for a state that hangs";
        file = ../modules/disks/greeting-test.nix;
      };

      test-disks-passphrase = {
        fault = "the steps that change the passphrase of the disks leave one that the old opens, or that the new does not";
        file = ../modules/disks/passphrase-test.nix;
        arguments = {
          server = config.flake.nixosConfigurations.r2d2;
          workstation = config.flake.nixosConfigurations.vader;
        };
      };

      test-firmware-drivers = {
        fault = "a driver of a cable, a disk or a screen asks for a firmware that a server leaves out";
        file = ../modules/firmware/drivers-test.nix;
        arguments = {
          inherit nixosSystem;
          inherit (config.flake.nixosModules) slices;
        };
      };

      test-folder-scripts = {
        fault = "the key that opens the folder is read by others or changes, or a server gives its files by an address that no other machine reaches";
        file = ../modules/folder/scripts-test.nix;
        arguments = {
          inherit server;
          workstation = (machine { }).config;
        };
      };

      test-folder-stick = {
        fault = "a terminal says that the copy is whole when it is not, or not when to take the stick out";
        file = ../modules/folder/stick-test.nix;
      };

      test-folder-terminal = {
        fault = "a new terminal does not say what waits in the folder, or starts a program for it";
        file = ../modules/folder/terminal-test.nix;
      };

      test-headless-drivers = {
        fault = "a server loses a driver that it can use, or one that another needs";
        file = ../modules/headless/drivers-test.nix;
        arguments = {
          inherit (inputs.nixpkgs.lib) nixosSystem;
          inherit (config.flake.nixosModules) slices;
        };
      };

      test-headless-names = {
        fault = "udev on a server knows less of a part than elsewhere, beyond the name of its maker and model";
        file = ../modules/headless/names-test.nix;
        arguments = {
          inherit (inputs.nixpkgs.lib) nixosSystem;
          inherit (config.flake.nixosModules) slices;
        };
      };

      test-health-greeting = {
        fault = "who enters a server does not read which service failed, that its clock is wrong, that a disk is nearly full, closed or rotten, or waits for one that hangs";
        file = ../modules/health/greeting-test.nix;
      };

      test-installer-shapes = {
        fault = "a layout that the installer works out is refused, or its disks are cut otherwise";
        file = ../installer/program/shapes-test.nix;
        arguments = {
          inherit nixosSystem;
          inherit (config.flake.nixosModules) slices;
        };
      };

      test-installer-steps = {
        fault = "the steps of a server do not read how its processor rests and works";
        file = ../installer/steps-test.nix;
      };

      test-limited = {
        fault = "a test in a virtual machine that stands still goes on past its limit, hides its last step, or leaves a machine on";
        file = ../tests/limited-test.nix;
      };

      test-login-greetings = {
        fault = "who enters a server reads nothing when a greeting dies, or waits for one that does not end";
        file = ../tests/greetings-test.nix;
        arguments = { inherit (server.security) pam; };
      };

      test-monad-disks = {
        fault = "it does not build, or its tests failed";
        build = self'.packages.monad-disks.overrideAttrs {
          checkFlags = [ "-shuffle=on" ];
          doCheck = true;
          preCheck = "export LAYOUTS=${
            pkgs.linkFarm "layouts" (
              lib.mapAttrs'
                (
                  name: server:
                  lib.nameValuePair "${name}/etc/monad-disks/layout.json" (
                    pkgs.writeText "${name}.json" (
                      builtins.unsafeDiscardStringContext
                        server.config.environment.etc."monad-disks/layout.json".text
                    )
                  )
                )
                {
                  btrfs = config.flake.nixosConfigurations.r2d2;
                  md = offline.server;
                }
            )
          }";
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

      test-persistence-mounts = {
        fault = "systemd no longer reads the name by which a start does not wait for its mounts";
        file = ../modules/persistence/mounts-test.nix;
        arguments = { inherit server; };
      };

      test-programs = {
        fault = "a program of ours, or a step of the README of the installer, names a program that its wrapper, the ISO, a server or the system in memory lacks";
        file = ../tests/programs-test.nix;
        arguments = {
          inherit inMemory;
          inherit (self'.packages) cloud-server monad-disks monad-folder;
          inherit cloud server;
          iso =
            (isoOf {
              choices = { };
              data = "/data";
            }).config;
        };
      };

      test-python = {
        fault = "a test in a virtual machine is built with a step that calls what does not exist";
        file = ../tests/python-test.nix;
      };

      test-scrub-cancel = {
        fault = "the end of a scrub fails, or hides why it was not cancelled";
        file = ../modules/disks/cancel-test.nix;
      };

      test-seal = {
        fault = "a cut of the signing of the boot leaves no signed set that starts";
        file = ../modules/boot/seal-test.nix;
      };

      test-secrets-key = {
        fault = "the check of the key of the secrets takes one key for another";
        file = ../modules/secrets/check-test.nix;
      };

      test-sizes = {
        fault = "the weight of a host is not that of what it ships";
        file = ../tests/sizes-test.nix;
      };

      test-ssh-key = {
        fault = "a switch is let through with no key of the machine, or refused with one";
        file = ../modules/ssh/key-test.nix;
      };

      test-time-zone = {
        fault = "a host in a time zone that does not exist is built, or one in a time zone that does is refused";
        file = ../core/identity-test.nix;
      };

      test-users-password = {
        fault = "a switch is let through with no password, or refused with one";
        file = ../modules/users/password-test.nix;
      };
    };

    packages = {
      monad-disks = pkgs.callPackage ../modules/disks/program { };

      monad-folder = pkgs.callPackage ../modules/folder/program { };

      monad-guard = pkgs.callPackage ../modules/boot/program { };
    };
  };
}

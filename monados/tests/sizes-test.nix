# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  roles = [
    "cloud"
    "server"
    "workstation"
  ];

  sizes = import ./sizes.nix {
    inherit lib pkgs;
    kept = lib.genAttrs roles (role: {
      mebibytes = lib.stringLength role;
    });
  };

  file =
    name: size:
    pkgs.runCommandLocal name { } "truncate --size=${toString size} $out";

  tool = file "a-tool-1.2" 1000;

  system = pkgs.writeText "system-of-a-host-27.05" "${tool}";

  folder =
    name: size:
    pkgs.runCommandLocal "a-${name}" { }
      "mkdir $out && truncate --size=${toString size} $out/${name}";

  started = role: initrd: {
    config = {
      boot = {
        bootspec.extensions = lib.optionalAttrs (role != "workstation") {
          "org.monados.boot.v1".guard = file "a-guard" 4;
        };
        kernelPackages.kernel = folder "kernel" 1000;
        loader.grub = {
          configurationLimit = 3;
          enable = role == "workstation";
        };
      };
      disko.devices.disk.only.content.partitions = {
        start = {
          size = "9M";
          type = "EF00";
        };
        system = {
          size = "100%";
          type = "8309";
        };
      };
      monad = {
        boot.versions = 2;
        host.role.${role} = { };
      };
      system = {
        boot.loader = {
          initrdFile = "initrd";
          kernelFile = "kernel";
        };
        build = {
          initialRamdisk = folder "initrd" initrd;
          toplevel = system;
        };
      };
    };
    extendModules = _: started role (initrd + 200);
  };

  weighed = map (role: sizes.host (started role 30)) roles;

  expected = pkgs.writeText "sizes.json" (
    lib.concatMapStrings
      (
        start:
        builtins.toJSON {
          inherit (start) name;
          contents = [
            [
              "a-tool-1.2"
              1112
            ]
            [
              "system-of-a-host-27.05"
              168
            ]
          ];
          kept.mebibytes = lib.stringLength start.name;
          start = removeAttrs start [ "name" ];
        }
      )
      [
        {
          name = "cloud";
          bytes = 1034;
          room = 9;
          versions = 4;
        }
        {
          name = "server";
          bytes = 1234;
          room = 9;
          versions = 4;
        }
        {
          name = "workstation";
          bytes = 1230;
          room = 9;
          versions = 7;
        }
      ]
  );
in
pkgs.runCommand "test-sizes" { nativeBuildInputs = [ pkgs.jq ]; } ''
  diff <(jq --sort-keys . ${expected}) <(jq --sort-keys . ${toString weighed})
  touch "$out"
''

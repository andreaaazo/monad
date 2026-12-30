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

  weighed = map (
    role:
    sizes.host {
      config = {
        monad.host.role.${role} = { };
        system.build.toplevel = system;
      };
    }
  ) roles;

  expected = pkgs.writeText "sizes.json" (
    lib.concatMapStrings (
      role:
      builtins.toJSON {
        name = role;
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
        kept.mebibytes = lib.stringLength role;
      }
    ) roles
  );
in
pkgs.runCommand "test-sizes" { nativeBuildInputs = [ pkgs.jq ]; } ''
  diff <(jq --sort-keys . ${expected}) <(jq --sort-keys . ${toString weighed})
  touch "$out"
''

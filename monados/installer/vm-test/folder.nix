# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ pkgs }:
files:
let
  template = ../../template;

  lock = builtins.toFile "flake.lock" (
    builtins.toJSON {
      nodes.root = { };
      root = "root";
      version = 7;
    }
  );
in
pkgs.runCommand "data" { } ''
  cp --dereference --recursive ${
    pkgs.linkFarm "files" (
      {
        ".gitignore" = "${template}/.gitignore";
        "flake.lock" = lock;
        "flake.nix" = "${template}/flake.nix";
      }
      // files
    )
  } "$out"
''

# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  greeting = pkgs.callPackage ./greeting.nix { monad-boot = "./monad-boot"; };
in
pkgs.runCommand "test-boot-greeting" { } ''
  says() {
    local -r code=$1 wanted=$2
    local ended=0 said
    printf '#!%s\n%s\n' "$SHELL" "echo \"\$*\"; exit $code" >monad-boot
    chmod +x monad-boot
    said=$(${lib.getExe greeting}) || ended=1
    if [[ $said != stays || $ended != "$wanted" ]]; then
      echo "a monad-boot that ends $code leaves the greeting at $ended, saying: $said" >&2
      exit 1
    fi
  }
  says 0 0
  says 65 0
  says 64 1
  says 70 1
  touch "$out"
''

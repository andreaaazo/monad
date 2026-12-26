# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  cancel = pkgs.callPackage ./cancel.nix {
    btrfs-progs = pkgs.writeShellScriptBin "btrfs" ''
      echo "$*" > asked
      echo "ERROR: what btrfs says" >&2
      exit "$ANSWER"
    '';
  };
in
pkgs.runCommand "test-scrub-cancel" { } ''
  gives() {
    local -r answer=$1 expected=$2 says=$3
    local found=0
    rm --force asked
    ANSWER=$answer ${lib.getExe cancel} /persist/large > printed 2> said || found=$?
    if [[ $found != "$expected" || $(<asked) != "scrub cancel /persist/large" || $(<said) != "$says" || -s printed ]]; then
      echo "when btrfs exits $answer it exits $found, asked: $(<asked), said: $(<said)" >&2
      exit 1
    fi
  }

  gives 0 0 "ERROR: what btrfs says"
  gives 1 1 "ERROR: what btrfs says"
  gives 2 0 ""
  gives 137 137 "ERROR: what btrfs says"
  touch "$out"
''

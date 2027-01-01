# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  workstation,
}:
let
  opens = lib.head (
    lib.splitString " " (
      lib.removePrefix "-" workstation.systemd.services.monad-folder-opens.serviceConfig.ExecStart
    )
  );

in
pkgs.runCommand "test-folder-scripts" { nativeBuildInputs = [ pkgs.age ]; } ''
  fail() {
    printf 'monad-folder: %s\n' "$1" >&2
    exit 1
  }

  export RUNTIME_DIRECTORY=$PWD/run
  mkdir "$RUNTIME_DIRECTORY"
  umask 022
  ${opens} "$PWD/persist/keys/folder_age"
  [[ $(stat --format=%a persist/keys persist/keys/folder_age run/key | paste --serial --delimiters=' ') == '700 600 644' ]] \
    || fail 'others read the key that opens, or cannot read its public half'
  [[ $(<run/key) == age1pq1* && $(<run/key) == "$(age-keygen -y persist/keys/folder_age)" ]] \
    || fail 'the public half is of another key'
  cp persist/keys/folder_age first
  ${opens} "$PWD/persist/keys/folder_age"
  cmp first persist/keys/folder_age || fail 'the key does not stay'

  touch "$out"
''

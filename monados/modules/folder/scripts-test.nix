# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  server,
  workstation,
}:
let
  opens = lib.head (
    lib.splitString " " (
      lib.removePrefix "-" workstation.systemd.services.monad-folder-opens.serviceConfig.ExecStart
    )
  );

  files = lib.getExe (
    lib.findSingle (package: lib.getName package == "monad-files")
      (throw "a server has no monad-files")
      (throw "a server has more than one monad-files")
      server.environment.systemPackages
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

  refuses() {
    ! said=$(${files} 2>&1) || fail "it gives the files $1"
    [[ $said == "monad-files: error: "*"$2"* ]] || fail "$1 it says $said"
  }
  unset SSH_CONNECTION
  refuses 'on the server itself' 'type it from the PC'
  export SSH_CONNECTION='192.0.2.1 50000 FE80::1%eth0 22'
  refuses 'at an address of one cable' 'enter by another address'
  touch "$out"
''

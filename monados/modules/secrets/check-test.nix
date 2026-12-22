# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  check = import ./check.nix {
    declared = lib.trim (builtins.readFile ./vm-test/key.pub);
    keyFile = "/persist/keys/age.txt";
    inherit lib pkgs;
  };
in
pkgs.runCommand "test-secrets-key"
  {
    nativeBuildInputs = [
      pkgs.age
      pkgs.coreutils
      pkgs.gnugrep
    ];
  }
  ''
    set -o errexit -o nounset -o pipefail
    keys=$TMPDIR/keys
    said=$TMPDIR/said
    mkdir "$keys"
    cp ${./vm-test/key.txt} "$keys/declared"
    age-keygen -pq --output "$keys/another" 2>/dev/null
    echo damaged >"$keys/damaged"
    install --mode=0000 ${./vm-test/key.txt} "$keys/unreadable"

    fail() {
      printf 'monad-secrets-key: %s; it said:\n%s\n' "$1" "$(<"$said")" >&2
      exit 1
    }
    expect() {
      local -r key=$1 status=$2
      local found=0
      shift 2
      ${lib.getExe check} "$@" --key "$keys/$key" 2>"$said" || found=$?
      [[ $found == "$status" ]] || fail "the $key key, with [$*], exits $found, not $status"
    }
    says() {
      grep --quiet --extended-regexp -- "$1" "$said" || fail "nothing said matches: $1"
    }

    expect declared 0
    [[ ! -s $said ]] || fail 'the declared key is not silent'
    expect declared 0 --switch
    [[ ! -s $said ]] || fail 'the declared key is not silent before a switch'

    expect another 1
    says '^<4>monad-secrets-key: warning: the key of this machine is not the one this release declares'
    expect another 0 --switch
    says '^monad-secrets-key: warning: the key of this machine is not the one this release declares'
    enroll=$(grep --only-matching --extended-regexp "/nix/store/[^ ]+ -y '[^']+'" "$said") \
      || fail 'the message holds no command that prints the key'
    says 'on the PC of the owner, run task secrets:sync -- COPY, with a copy of the key of the owner'
    [[ $(bash -c "$enroll") == "$(age-keygen -y "$keys/another")" ]] \
      || fail 'the command does not print the key to enroll'

    expect_lost() {
      expect "$1" 255
      says '^<3>monad-secrets-key: error: the key of this machine, .*, is missing or damaged'
      says "$2"
      expect "$1" 255 --switch
      says '^monad-secrets-key: error: the key of this machine, .*, is missing or damaged'
      says 'No reinstall is needed'
    }
    expect_lost damaged 'unknown identity type'
    expect_lost missing 'no such file'
    expect_lost unreadable 'permission denied'

    expect_remedy() {
      local remedy
      expect "$1" 255 --switch
      remedy=$(grep --only-matching --extended-regexp "mkdir .* && chmod 0400 '[^']+'" "$said") \
        || fail 'the message holds no command that makes a key'
      bash -c "$remedy" 2>/dev/null || fail "the command makes no key for the $1 one"
      [[ $(stat --format=%a "$keys/$1") == 400 ]] || fail 'the command leaves the key open'
      expect "$1" 0 --switch
      expect "$1" 1
    }
    mv "$keys/damaged" "$keys/damaged.old"
    expect_remedy damaged
    expect_remedy no-folder/age.txt
    [[ $(stat --format=%a "$keys/no-folder") == 700 ]] || fail 'the command leaves the folder open'

    found=0
    ${lib.getExe check} 2>"$said" || found=$?
    [[ $found == 255 ]] || fail "with no --key, it exits $found, not 255"
    says 'the key of this machine, /persist/keys/age.txt, is missing or damaged'
    ${lib.getExe check} --help >"$said"
    says 'default: /persist/keys/age.txt'

    expect declared 255 --unknown
    says '^<3>monad-secrets-key: error: unknown argument: --unknown'
    touch "$out"
  ''
